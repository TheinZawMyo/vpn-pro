package provisioning

import (
	"context"

	"app/models"
	"go.laravel.com/model"
)

type DesiredPeer struct {
	PeerID           int64   `json:"peer_id"`
	ProfileID        int64   `json:"profile_id"`
	ClientPublicKey  *string `json:"client_public_key"`
	AssignedTunnelIP *string `json:"assigned_tunnel_ip"`
	AllowedIP        string  `json:"allowed_ip"`
	Status           string  `json:"status"`
}

// DesiredPeers returns the peers a node should currently have installed. It
// excludes failed and removed peers so a reconciling agent can prune stale
// local peers without learning key material.
func DesiredPeers(ctx context.Context, node *models.VPNNode) ([]DesiredPeer, error) {
	peers, err := model.Query[models.VPNPeer]().
		WhereEq("node_id", node.ID).
		WhereIn("status", []string{models.PeerReserved, models.PeerActive, models.PeerRevoking}).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]DesiredPeer, 0, len(peers))
	for _, peer := range peers {
		item := DesiredPeer{
			PeerID:           peer.ID,
			ProfileID:        peer.AccessKeyID,
			ClientPublicKey:  peer.ClientPublicKey,
			AssignedTunnelIP: peer.AssignedTunnelIP,
			Status:           peer.Status,
		}
		if peer.AssignedTunnelIP != nil {
			item.AllowedIP = TunnelAddress(*peer.AssignedTunnelIP)
		}
		out = append(out, item)
	}
	return out, nil
}
