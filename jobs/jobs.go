package jobs

import (
	"context"
	"time"

	"app/provisioning"
	"go.laravel.com/queue"
)

// All lists every job type the application dispatches.
var All = []any{
	DispatchProvisioningCommand{},
}

// DispatchProvisioningCommand sends one persisted provisioning command to its
// node agent. The command row is the outbox entry; the job carries only its
// public command ID, never key material.
type DispatchProvisioningCommand struct {
	CommandID string `json:"command_id"`
}

func (j DispatchProvisioningCommand) Handle(ctx context.Context) error {
	return provisioning.DispatchCommand(ctx, j.CommandID)
}

func (j DispatchProvisioningCommand) JobOptions() queue.Options {
	return queue.Options{Tries: 1, Timeout: 30 * time.Second, UniqueFor: 30 * time.Second}
}

func (j DispatchProvisioningCommand) UniqueID() string {
	return j.CommandID
}
