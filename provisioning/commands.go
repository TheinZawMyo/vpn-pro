package provisioning

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"app/models"
	"app/services"
	"go.laravel.com/date"
	"go.laravel.com/model"
)

var (
	ErrCommandNotFound = errors.New("provisioning command not found")
	ErrCommandScope    = errors.New("provisioning command belongs to another node")
	ErrCommandExpired  = errors.New("provisioning command has expired")
	ErrCommandState    = errors.New("provisioning command is not in a runnable state")
)

func NewID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", fmt.Errorf("generate provisioning id: %w", err)
	}
	return hex.EncodeToString(value[:]), nil
}

func CommandTTL(ctx context.Context) time.Duration {
	if s := services.From(ctx); s != nil && s.ProvisioningCommandTTL > 0 {
		return s.ProvisioningCommandTTL
	}
	return 5 * time.Minute
}

// NewCommand creates a pending provisioning command. Callers invoke it inside
// the transaction that reserves or revokes the peer so the operation and its
// outbox row commit together.
func NewCommand(ctx context.Context, profile *models.AccessKey, peer *models.VPNPeer, node *models.VPNNode, commandType, idempotencyKey string) (models.ProvisioningCommand, error) {
	commandID, err := NewID()
	if err != nil {
		return models.ProvisioningCommand{}, err
	}
	if strings.TrimSpace(idempotencyKey) == "" {
		idempotencyKey = commandType + ":" + commandID
	}
	now := date.Now(ctx)
	command := models.ProvisioningCommand{
		CommandID:      commandID,
		IdempotencyKey: idempotencyKey,
		AccessKeyID:    profile.ID,
		VPNPeerID:      peer.ID,
		NodeID:         node.ID,
		Type:           commandType,
		State:          models.CommandPending,
		ExpiresAt:      now.Add(CommandTTL(ctx)),
	}
	if err := model.Create(ctx, &command); err != nil {
		return models.ProvisioningCommand{}, err
	}
	return command, nil
}

func RecordProfileEvent(ctx context.Context, profileID int64, actorID *int64, action, from, to, reason string) error {
	event := models.ProfileEvent{
		AccessKeyID: profileID,
		ActorUserID: actorID,
		Action:      action,
		FromStatus:  ptr(from),
		ToStatus:    ptr(to),
		Reason:      ptr(reason),
		CreatedAt:   date.Now(ctx),
	}
	return model.Create(ctx, &event)
}

func ptr(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
