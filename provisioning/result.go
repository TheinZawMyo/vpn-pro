package provisioning

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"strings"

	"app/mails"
	"app/models"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
)

var (
	ErrResultState = errors.New("provisioning command cannot accept this result")
)

type CommandResultInput struct {
	CommandID    string `json:"command_id"`
	NodeID       string `json:"node_id"`
	Status       string `json:"status"`
	Result       string `json:"result"`
	State        string `json:"state"`
	ResultCode   string `json:"result_code"`
	ErrorCode    string `json:"error_code"`
	Message      string `json:"message"`
	ObservedPeer *struct {
		ClientPublicKey  string `json:"client_public_key"`
		AssignedTunnelIP string `json:"assigned_tunnel_ip"`
		Present          *bool  `json:"present"`
	} `json:"observed_peer"`
}

type resultNotice struct {
	kind       string
	email      string
	name       string
	profile    string
	protocol   string
	regionCode string
}

// ApplyResult records an authenticated node agent result scoped to its node.
// It is idempotent for repeated results and only marks a profile active or
// revoked after the agent confirms the applied state.
func ApplyResult(ctx context.Context, node *models.VPNNode, pathCommandID string, input CommandResultInput) (*models.ProvisioningCommand, bool, error) {
	commandID := strings.TrimSpace(pathCommandID)
	if input.CommandID != "" && strings.TrimSpace(input.CommandID) != commandID {
		return nil, false, ErrCommandScope
	}
	if commandID == "" {
		return nil, false, ErrCommandNotFound
	}
	status := strings.ToLower(strings.TrimSpace(firstValue(input.Status, input.Result, input.State)))
	success := status == "applied" || status == "already_applied" || status == "succeeded" || status == "success"
	failure := status == "failed" || status == "rejected" || status == "error"
	if !success && !failure {
		return nil, false, ErrResultState
	}
	var command models.ProvisioningCommand
	duplicate := false
	var notice *resultNotice
	err := db.Transaction(ctx, func(ctx context.Context) error {
		commands, err := model.Query[models.ProvisioningCommand]().WhereEq("command_id", commandID).LockForUpdate().Limit(1).Get(ctx)
		if err != nil {
			return err
		}
		if len(commands) == 0 {
			return ErrCommandNotFound
		}
		command = commands[0]
		if command.NodeID != node.ID {
			return ErrCommandScope
		}
		if input.NodeID != "" && input.NodeID != node.NodeKey {
			return ErrCommandScope
		}
		now := date.Now(ctx)
		if command.State == models.CommandApplied {
			if success {
				duplicate = true
				return nil
			}
			return ErrResultState
		}
		if command.State == models.CommandCancelled {
			return ErrResultState
		}
		if command.State == models.CommandFailed && failure {
			duplicate = true
			return nil
		}
		if !now.Before(command.ExpiresAt) {
			return ErrCommandExpired
		}
		peer, err := model.Query[models.VPNPeer]().WhereEq("id", command.VPNPeerID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		profile, err := model.Query[models.AccessKey]().WhereEq("id", command.AccessKeyID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		code := strings.TrimSpace(firstValue(input.ResultCode, input.ErrorCode))
		message := strings.TrimSpace(input.Message)
		if success {
			if command.State == models.CommandFailed && (peer.Status == models.PeerFailed || peer.Status == models.PeerRemoved || profile.Status == models.ProfileFailed || profile.Status == models.ProfileRevoked) {
				return ErrResultState
			}
			command.State = models.CommandApplied
			command.CompletedAt = &now
			command.LastErrorCode = nil
			command.LastError = nil
			if err := model.Save(ctx, &command); err != nil {
				return err
			}
			switch command.Type {
			case models.CommandPeerAdd, models.CommandPeerUpdate:
				if peer.Status != models.PeerFailed && peer.Status != models.PeerRemoved {
					fromPeer := peer.Status
					if peer.Status != models.PeerActive {
						peer.Status = models.PeerActive
						peer.ActivatedAt = &now
						if err := model.Save(ctx, &peer); err != nil {
							return err
						}
					}
					if profile.Status == models.ProfilePending {
						from := profile.Status
						profile.Status = models.ProfileActive
						profile.ProvisionedAt = &now
						profile.RevokedAt = nil
						profile.RevocationRequestedAt = nil
						if err := model.Save(ctx, &profile); err != nil {
							return err
						}
						if err := RecordProfileEvent(ctx, profile.ID, nil, "profile.provisioned", from, profile.Status, "Node agent confirmed peer applied"); err != nil {
							return err
						}
						if err := recordAudit(ctx, "profile.provisioned", "access_key", profile.ID, "Node agent confirmed peer applied", "peer_id="+itoa(peer.ID)); err != nil {
							return err
						}
						notice = profileNotice(ctx, "provisioned", profile)
					} else if profile.Status == models.ProfileRevoking || profile.Status == models.ProfileRevoked {
						if fromPeer != models.PeerRevoking {
							peer.Status = models.PeerRevoking
							if err := model.Save(ctx, &peer); err != nil {
								return err
							}
						}
						if err := RecordProfileEvent(ctx, profile.ID, nil, "provisioning.add_applied_during_revocation", profile.Status, profile.Status, "Peer added while revocation is pending"); err != nil {
							return err
						}
					}
				}
			case models.CommandPeerRemove, models.CommandPeerRevoke, models.CommandPeerBlock:
				removed := false
				if peer.Status != models.PeerRemoved {
					peer.Status = models.PeerRemoved
					peer.RemovedAt = &now
					peer.AssignedTunnelIP = nil
					peer.ClientPublicKey = nil
					if err := model.Save(ctx, &peer); err != nil {
						return err
					}
					removed = true
					if err := releaseNodeSlot(ctx, peer.NodeID); err != nil {
						return err
					}
				}
				if profile.Status != models.ProfileRevoked {
					from := profile.Status
					profile.Status = models.ProfileRevoked
					profile.RevokedAt = &now
					profile.AccessURL = ""
					if err := model.Save(ctx, &profile); err != nil {
						return err
					}
					if err := RecordProfileEvent(ctx, profile.ID, nil, "profile.revoked", from, profile.Status, "Node agent confirmed peer removed"); err != nil {
						return err
					}
					if err := recordAudit(ctx, "profile.revoked", "access_key", profile.ID, "Node agent confirmed peer removed", "peer_id="+itoa(peer.ID)); err != nil {
						return err
					}
					if removed {
						notice = profileNotice(ctx, "revoked", profile)
					}
				}
			}
			if err := RecordProfileEvent(ctx, profile.ID, nil, "provisioning.command_applied", profile.Status, profile.Status, "Command "+command.Type+" confirmed by node"); err != nil {
				return err
			}
			return nil
		}

		command.State = models.CommandFailed
		command.CompletedAt = &now
		if code != "" {
			command.LastErrorCode = &code
		} else {
			fallback := "agent_failed"
			command.LastErrorCode = &fallback
		}
		if message == "" {
			message = "Node agent reported failure"
		}
		command.LastError = &message
		if err := model.Save(ctx, &command); err != nil {
			return err
		}
		if command.Type == models.CommandPeerAdd || command.Type == models.CommandPeerUpdate {
			if peer.Status == models.PeerReserved || peer.Status == models.PeerRevoking {
				peer.Status = models.PeerFailed
				peer.AssignedTunnelIP = nil
				peer.ClientPublicKey = nil
				if err := model.Save(ctx, &peer); err != nil {
					return err
				}
				if err := releaseNodeSlot(ctx, peer.NodeID); err != nil {
					return err
				}
				if profile.Status == models.ProfilePending || profile.Status == models.ProfileRevoking {
					from := profile.Status
					if profile.Status == models.ProfileRevoking {
						profile.Status = models.ProfileRevoked
						profile.RevokedAt = &now
					} else {
						profile.Status = models.ProfileFailed
					}
					profile.AccessURL = ""
					if err := model.Save(ctx, &profile); err != nil {
						return err
					}
					if err := RecordProfileEvent(ctx, profile.ID, nil, "profile.provisioning_failed", from, profile.Status, message); err != nil {
						return err
					}
				}
			}
		} else {
			// A remove failure keeps the profile revoking and the peer's tunnel
			// IP reserved until the node confirms removal or policy decides.
			if err := RecordProfileEvent(ctx, profile.ID, nil, "provisioning.remove_failed", profile.Status, profile.Status, message); err != nil {
				return err
			}
		}
		if err := recordAudit(ctx, "provisioning.command_failed", "provisioning_command", command.ID, message, "command_id="+command.CommandID+"; type="+command.Type); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	if notice != nil {
		notifyProfileNotice(ctx, notice)
	}
	return &command, duplicate, nil
}

func releaseNodeSlot(ctx context.Context, nodeID int64) error {
	nodes, err := model.Query[models.VPNNode]().WhereEq("id", nodeID).LockForUpdate().Get(ctx)
	if err != nil {
		return err
	}
	if len(nodes) == 0 {
		return nil
	}
	if nodes[0].Allocated > 0 {
		nodes[0].Allocated--
		return model.Save(ctx, &nodes[0])
	}
	return nil
}

func profileNotice(ctx context.Context, kind string, profile models.AccessKey) *resultNotice {
	customer, err := model.Query[models.Customer]().Find(ctx, profile.CustomerID)
	if err != nil || strings.TrimSpace(customer.Email) == "" {
		return nil
	}
	name := strings.TrimSpace(customer.Name)
	if name == "" {
		name = "Customer"
	}
	return &resultNotice{
		kind:       kind,
		email:      customer.Email,
		name:       name,
		profile:    profile.Name,
		protocol:   profile.Protocol,
		regionCode: profile.RegionCode,
	}
}

func notifyProfileNotice(ctx context.Context, notice *resultNotice) {
	var mailable any
	switch notice.kind {
	case "provisioned":
		mailable = mails.ProfileProvisioned{CustomerName: notice.name, ProfileName: notice.profile, Protocol: notice.protocol, RegionCode: notice.regionCode}
	case "revoked":
		mailable = mails.ProfileRevoked{CustomerName: notice.name, ProfileName: notice.profile}
	default:
		return
	}
	var err error
	switch value := mailable.(type) {
	case mails.ProfileProvisioned:
		err = mail.To(mail.Addr(notice.email, notice.name)).Send(ctx, value)
	case mails.ProfileRevoked:
		err = mail.To(mail.Addr(notice.email, notice.name)).Send(ctx, value)
	}
	if err != nil {
		slog.WarnContext(ctx, "profile notification email failed", "kind", notice.kind, "error", err)
	}
}

func recordAudit(ctx context.Context, action, resourceType string, resourceID int64, reason, details string) error {
	entry := models.AuditLog{
		Action: action, ResourceType: resourceType, ResourceID: resourceID,
		Reason: reason, Details: details, CreatedAt: date.Now(ctx),
	}
	return model.Create(ctx, &entry)
}

func firstValue(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func itoa(value int64) string {
	return strconv.FormatInt(value, 10)
}
