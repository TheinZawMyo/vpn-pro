package commands

import (
	"context"

	"app/provisioning"
	"go.laravel.com/console"
)

// ReconcileProvisioning retries stale commands and safely reissues expired
// commands for the same peer.
type ReconcileProvisioning struct{}

func (*ReconcileProvisioning) Name() string { return "provisioning:reconcile" }
func (*ReconcileProvisioning) Description() string {
	return "Reconcile pending provisioning commands and node agent timeouts"
}

func (*ReconcileProvisioning) Run(ctx context.Context, c *console.Console) error {
	result, err := provisioning.Reconcile(ctx)
	if err != nil {
		return err
	}
	c.Successf("Retried %d commands and reissued %d commands.", result.Retried, result.Replaced)
	return nil
}
