package provisioning

import (
	"context"
	"fmt"
	"strings"

	"app/models"
	"go.laravel.com/date"
	"go.laravel.com/model"
)

// RequestRevocationTx moves an owned profile into revoking and, for WireGuard,
// creates an idempotent peer.remove command. The caller must run it inside a
// database transaction and dispatch the returned command after the transaction
// commits. It returns nil when the profile is already revoked or has no
// WireGuard peer to remove.
func RequestRevocationTx(ctx context.Context, profileID int64, actorID *int64, reason, eventAction string) (*models.ProvisioningCommand, error) {
	profile, err := model.Query[models.AccessKey]().WhereEq("id", profileID).LockForUpdate().First(ctx)
	if err != nil {
		return nil, err
	}
	if profile.Status == models.ProfileRevoked {
		return nil, nil
	}
	from := profile.Status
	if profile.Status != models.ProfileRevoking {
		profile.Status = models.ProfileRevoking
		now := date.Now(ctx)
		profile.RevocationRequestedAt = &now
		if err := model.Save(ctx, &profile); err != nil {
			return nil, err
		}
		if eventAction == "" {
			eventAction = "profile.revocation_requested"
		}
		if err := RecordProfileEvent(ctx, profile.ID, actorID, eventAction, from, profile.Status, strings.TrimSpace(reason)); err != nil {
			return nil, err
		}
	}
	if profile.Protocol != "wireguard" {
		return nil, nil
	}
	peers, err := model.Query[models.VPNPeer]().WhereEq("access_key_id", profile.ID).LockForUpdate().Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(peers) == 0 {
		profile.Status = models.ProfileRevoked
		now := date.Now(ctx)
		profile.RevokedAt = &now
		profile.AccessURL = ""
		if err := model.Save(ctx, &profile); err != nil {
			return nil, err
		}
		_ = RecordProfileEvent(ctx, profile.ID, actorID, "profile.revoked", models.ProfileRevoking, models.ProfileRevoked, "No node peer remained to remove")
		return nil, nil
	}
	peer := &peers[0]
	if peer.Status == models.PeerRemoved || peer.Status == models.PeerFailed {
		if peer.Status == models.PeerFailed && peer.AssignedTunnelIP != nil {
			if err := releaseFailedPeer(ctx, &profile, peer, actorID); err != nil {
				return nil, err
			}
		}
		profile.Status = models.ProfileRevoked
		now := date.Now(ctx)
		profile.RevokedAt = &now
		profile.AccessURL = ""
		if err := model.Save(ctx, &profile); err != nil {
			return nil, err
		}
		_ = RecordProfileEvent(ctx, profile.ID, actorID, "profile.revoked", models.ProfileRevoking, models.ProfileRevoked, "Peer was not active on a node")
		return nil, nil
	}
	if peer.Status != models.PeerRevoking {
		peer.Status = models.PeerRevoking
		if err := model.Save(ctx, peer); err != nil {
			return nil, err
		}
	}
	existing, err := model.Query[models.ProvisioningCommand]().
		WhereEq("access_key_id", profile.ID).
		WhereEq("type", models.CommandPeerRemove).
		WhereIn("state", []string{models.CommandPending, models.CommandAwaitingResult}).
		OrderByDesc("id").
		Limit(1).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(existing) > 0 {
		return &existing[0], nil
	}
	nodes, err := model.Query[models.VPNNode]().WhereEq("id", peer.NodeID).LockForUpdate().Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(nodes) == 0 {
		return nil, fmt.Errorf("vpn node %d for peer not found", peer.NodeID)
	}
	command, err := NewCommand(ctx, &profile, peer, &nodes[0], models.CommandPeerRemove, "")
	if err != nil {
		return nil, err
	}
	if err := RecordProfileEvent(ctx, profile.ID, actorID, "provisioning.remove_queued", profile.Status, profile.Status, "Queued idempotent peer remove command"); err != nil {
		return nil, err
	}
	return &command, nil
}

func releaseFailedPeer(ctx context.Context, profile *models.AccessKey, peer *models.VPNPeer, actorID *int64) error {
	from := profile.Status
	peer.Status = models.PeerFailed
	peer.AssignedTunnelIP = nil
	peer.ClientPublicKey = nil
	if err := model.Save(ctx, peer); err != nil {
		return err
	}
	if profile.Status == models.ProfilePending || profile.Status == models.ProfileActive || profile.Status == models.ProfileSuspended || profile.Status == models.ProfileRevoking {
		if profile.Status == models.ProfileRevoking {
			profile.Status = models.ProfileRevoked
			now := date.Now(ctx)
			profile.RevokedAt = &now
		} else {
			profile.Status = models.ProfileFailed
		}
		profile.AccessURL = ""
		if err := model.Save(ctx, profile); err != nil {
			return err
		}
	}
	nodes, err := model.Query[models.VPNNode]().WhereEq("id", peer.NodeID).LockForUpdate().Get(ctx)
	if err != nil {
		return err
	}
	if len(nodes) > 0 && nodes[0].Allocated > 0 {
		nodes[0].Allocated--
		if err := model.Save(ctx, &nodes[0]); err != nil {
			return err
		}
	}
	return RecordProfileEvent(ctx, profile.ID, actorID, "profile.provisioning_failed", from, profile.Status, "Released failed peer reservation")
}
