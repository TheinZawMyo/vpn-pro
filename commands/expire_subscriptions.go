package commands

import (
	"context"

	"app/actions"
	"go.laravel.com/console"
)

// ExpireSubscriptions derives subscription expiry from stored timestamps and
// queues profile revocations for expired subscriptions.
type ExpireSubscriptions struct{}

func (*ExpireSubscriptions) Name() string { return "subscriptions:expire" }
func (*ExpireSubscriptions) Description() string {
	return "Expire subscriptions past their grace period and revoke assigned profiles"
}

func (*ExpireSubscriptions) Run(ctx context.Context, c *console.Console) error {
	result, err := actions.ExpireSubscriptions(ctx)
	if err != nil {
		return err
	}
	c.Successf("Expired %d subscriptions and queued %d provisioning commands.", result.ExpiredSubscriptions, result.QueuedCommands)
	return nil
}
