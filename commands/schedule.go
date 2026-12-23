package commands

import (
	"context"

	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	s.Command("subscriptions:expire").EveryFiveMinutes()
	s.Command("provisioning:reconcile").EveryFiveMinutes()
}
