package models

import (
	"time"

	"go.laravel.com/model"
)

type VPNPeer struct {
	model.Model
	ID               int64      `json:"id"`
	AccessKeyID      int64      `json:"access_key_id"`
	NodeID           int64      `json:"node_id"`
	ClientPublicKey  *string    `json:"client_public_key"`
	AssignedTunnelIP *string    `json:"assigned_tunnel_ip"`
	Status           string     `json:"status"`
	ActivatedAt      *time.Time `json:"activated_at"`
	RemovedAt        *time.Time `json:"removed_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

const (
	PeerReserved = "reserved"
	PeerActive   = "active"
	PeerRevoking = "revoking"
	PeerRemoved  = "removed"
	PeerFailed   = "failed"
)

type ProvisioningCommand struct {
	model.Model
	ID             int64      `json:"id"`
	CommandID      string     `json:"command_id"`
	IdempotencyKey string     `json:"idempotency_key"`
	AccessKeyID    int64      `json:"access_key_id"`
	VPNPeerID      int64      `json:"vpn_peer_id"`
	NodeID         int64      `json:"node_id"`
	Type           string     `json:"type"`
	State          string     `json:"state"`
	AttemptCount   int64      `json:"attempt_count"`
	LastErrorCode  *string    `json:"last_error_code"`
	LastError      *string    `json:"last_error"`
	ExpiresAt      time.Time  `json:"expires_at"`
	DispatchedAt   *time.Time `json:"dispatched_at"`
	CompletedAt    *time.Time `json:"completed_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

const (
	CommandPeerAdd     = "peer.add"
	CommandPeerUpdate  = "peer.update"
	CommandPeerRemove  = "peer.remove"
	CommandPeerRevoke  = "peer.revoke"
	CommandPeerBlock   = "peer.block"
	CommandPeerInspect = "peer.inspect"

	CommandPending        = "pending"
	CommandAwaitingResult = "awaiting_result"
	CommandApplied        = "applied"
	CommandFailed         = "failed"
	CommandCancelled      = "cancelled"
)

type ProvisioningAttempt struct {
	model.Model
	ID                    int64     `json:"id"`
	ProvisioningCommandID int64     `json:"provisioning_command_id"`
	AttemptNumber         int64     `json:"attempt_number"`
	Outcome               string    `json:"outcome"`
	HTTPStatus            *int64    `json:"http_status"`
	ErrorCode             *string   `json:"error_code"`
	ErrorMessage          *string   `json:"error_message"`
	CreatedAt             time.Time `json:"created_at"`
}
