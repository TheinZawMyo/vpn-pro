package provisioning

import (
	"context"
	"time"

	"app/models"
	"app/services"
	"go.laravel.com/date"
	"go.laravel.com/model"
)

// ReconcileResult reports what the scheduled reconciliation pass did.
type ReconcileResult struct {
	Retried  int
	Replaced int
}

// Reconcile safely retries pending commands and replaces expired or failed
// commands for the same persisted VPN peer. It never creates a second peer or
// releases a reserved tunnel IP.
func Reconcile(ctx context.Context) (ReconcileResult, error) {
	var result ReconcileResult
	now := date.Now(ctx)
	maxCommands := 5
	if svc := services.From(ctx); svc != nil && svc.ProvisioningMaxAttempts > 0 {
		maxCommands = svc.ProvisioningMaxAttempts
	}
	interval := 2 * time.Minute
	commands, err := model.Query[models.ProvisioningCommand]().
		WhereIn("state", []string{models.CommandPending, models.CommandAwaitingResult, models.CommandFailed}).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return result, err
	}
	for i := range commands {
		command := &commands[i]
		active, err := model.Query[models.ProvisioningCommand]().
			WhereEq("vpn_peer_id", command.VPNPeerID).
			WhereEq("type", command.Type).
			WhereIn("state", []string{models.CommandPending, models.CommandAwaitingResult}).
			OrderByDesc("id").
			Limit(1).
			Get(ctx)
		if err != nil {
			return result, err
		}
		if len(active) > 0 && active[0].ID != command.ID {
			continue
		}
		expired := !now.Before(command.ExpiresAt)
		if command.State == models.CommandFailed || expired {
			if command.State != models.CommandFailed {
				recordAttempt(ctx, command, "expired", nil, "command_expired", "Provisioning command expired before confirmation")
				command.AttemptCount++
				command.State = models.CommandFailed
				command.CompletedAt = &now
				command.LastErrorCode = strPtr("command_expired")
				command.LastError = strPtr("Provisioning command expired before confirmation")
				if err := model.Save(ctx, command); err != nil {
					return result, err
				}
				if err := RecordProfileEvent(ctx, command.AccessKeyID, nil, "provisioning.command_expired", "", "", "Provisioning command expired before confirmation"); err != nil {
					return result, err
				}
			}
			total, err := model.Query[models.ProvisioningCommand]().
				WhereEq("vpn_peer_id", command.VPNPeerID).
				WhereEq("type", command.Type).
				Count(ctx)
			if err != nil {
				return result, err
			}
			if int(total) >= maxCommands {
				continue
			}
			replacement, err := replacementCommand(ctx, command)
			if err != nil {
				return result, err
			}
			if replacement == nil {
				continue
			}
			if err := DispatchCommand(ctx, replacement.CommandID); err != nil {
				return result, err
			}
			result.Replaced++
			continue
		}
		if !command.UpdatedAt.Add(interval).Before(now) {
			continue
		}
		if command.State == models.CommandAwaitingResult {
			// The agent may have applied the command and lost its response.
			// Re-send the same command ID and idempotency key; the agent's local
			// receipt returns the original result instead of adding a new peer.
			command.ExpiresAt = now.Add(CommandTTL(ctx))
			if err := model.Save(ctx, command); err != nil {
				return result, err
			}
		}
		if err := DispatchCommand(ctx, command.CommandID); err != nil {
			return result, err
		}
		result.Retried++
	}
	return result, nil
}

func replacementCommand(ctx context.Context, previous *models.ProvisioningCommand) (*models.ProvisioningCommand, error) {
	profile, err := model.Query[models.AccessKey]().Find(ctx, previous.AccessKeyID)
	if err != nil {
		return nil, err
	}
	peer, err := model.Query[models.VPNPeer]().Find(ctx, previous.VPNPeerID)
	if err != nil {
		return nil, err
	}
	node, err := model.Query[models.VPNNode]().Find(ctx, previous.NodeID)
	if err != nil {
		return nil, err
	}
	// A revocation that has already completed or a provisioning failure that
	// released the peer needs no replacement command.
	switch previous.Type {
	case models.CommandPeerAdd, models.CommandPeerUpdate:
		if profile.Status != models.ProfilePending || peer.Status != models.PeerReserved {
			return nil, nil
		}
	case models.CommandPeerRemove, models.CommandPeerRevoke, models.CommandPeerBlock:
		if profile.Status != models.ProfileRevoking || peer.Status != models.PeerRevoking {
			return nil, nil
		}
	default:
		return nil, nil
	}
	commandID, err := NewID()
	if err != nil {
		return nil, err
	}
	key := "reconcile:" + previous.CommandID + ":" + commandID
	now := date.Now(ctx)
	command := models.ProvisioningCommand{
		CommandID:      commandID,
		IdempotencyKey: key,
		AccessKeyID:    profile.ID,
		VPNPeerID:      peer.ID,
		NodeID:         node.ID,
		Type:           previous.Type,
		State:          models.CommandPending,
		ExpiresAt:      now.Add(CommandTTL(ctx)),
	}
	if err := model.Create(ctx, &command); err != nil {
		return nil, err
	}
	if err := RecordProfileEvent(ctx, profile.ID, nil, "provisioning.command_reissued", profile.Status, profile.Status, "Reissued command for the same peer after timeout or failure"); err != nil {
		return nil, err
	}
	return &command, nil
}
