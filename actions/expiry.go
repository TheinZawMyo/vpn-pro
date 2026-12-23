package actions

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"app/jobs"
	"app/mails"
	"app/models"
	"app/provisioning"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"
)

type ExpiryResult struct {
	ExpiredSubscriptions int
	QueuedCommands       int
}

type expiryNotification struct {
	Email        string
	CustomerName string
	PlanName     string
}

// ExpireSubscriptions derives expiry from subscription timestamps on every run
// and revokes profiles for subscriptions past their grace period. It queues
// idempotent node removal commands and sends one expiry notification.
func ExpireSubscriptions(ctx context.Context) (ExpiryResult, error) {
	var result ExpiryResult
	now := date.Now(ctx)
	subscriptions, err := model.Query[models.Subscription]().
		WhereIn("status", []string{string(models.SubscriptionActive), string(models.SubscriptionPastDue)}).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return result, err
	}
	for i := range subscriptions {
		subscription := &subscriptions[i]
		if subscription.EndsAt == nil {
			continue
		}
		expiresAt := subscription.EndsAt.AddDate(0, 0, int(subscription.GracePeriodDays))
		if now.Before(expiresAt) {
			continue
		}
		var commands []models.ProvisioningCommand
		var notice *expiryNotification
		expired := false
		err := db.Transaction(ctx, func(ctx context.Context) error {
			locked, err := model.Query[models.Subscription]().WhereEq("id", subscription.ID).LockForUpdate().First(ctx)
			if err != nil {
				return err
			}
			if locked.EndsAt == nil || now.Before(locked.EndsAt.AddDate(0, 0, int(locked.GracePeriodDays))) {
				return nil
			}
			if locked.Status != models.SubscriptionActive && locked.Status != models.SubscriptionPastDue {
				return nil
			}
			locked.Status = models.SubscriptionExpired
			if err := model.Save(ctx, &locked); err != nil {
				return err
			}
			expired = true
			event := models.SubscriptionAdminEvent{
				SubscriptionID: locked.ID,
				Action:         "subscription.expired",
				Reason:         "Subscription term ended",
				Details:        "ends_at=" + locked.EndsAt.UTC().Format(time.RFC3339) + "; grace_period_days=" + time.Duration(locked.GracePeriodDays).String(),
			}
			if err := model.Create(ctx, &event); err != nil {
				return err
			}
			if err := RecordAudit(ctx, nil, "subscription.expired", "subscription", locked.ID, "Subscription term ended", "ends_at="+locked.EndsAt.UTC().Format(time.RFC3339)); err != nil {
				return err
			}
			profiles, err := model.Query[models.AccessKey]().WhereEq("subscription_id", locked.ID).OrderBy("id").Get(ctx)
			if err != nil {
				return err
			}
			for j := range profiles {
				if profiles[j].Status == models.ProfileRevoked || profiles[j].Status == models.ProfileFailed {
					continue
				}
				covered, err := HasActiveEntitlement(ctx, locked.CustomerID, profiles[j].Protocol, profiles[j].RegionCode, now)
				if err != nil {
					return err
				}
				if covered {
					// A renewal term starts where the expired term ended; keep
					// the customer's profiles while the new term covers them.
					continue
				}
				command, err := provisioning.RequestRevocationTx(ctx, profiles[j].ID, nil, "Subscription expired", "profile.expiry_revocation_requested")
				if err != nil {
					return err
				}
				if command != nil {
					commands = append(commands, *command)
				}
			}
			customer, err := model.Query[models.Customer]().Find(ctx, locked.CustomerID)
			if err != nil {
				return err
			}
			notice = &expiryNotification{Email: customer.Email, CustomerName: strings.TrimSpace(customer.Name), PlanName: locked.Plan}
			return nil
		})
		if err != nil {
			return result, err
		}
		if !expired {
			continue
		}
		result.ExpiredSubscriptions++
		for _, command := range commands {
			result.QueuedCommands++
			if _, err := queue.Dispatch(ctx, jobs.DispatchProvisioningCommand{CommandID: command.CommandID}); err != nil {
				slog.WarnContext(ctx, "expiry provisioning dispatch failed", "command_id", command.CommandID, "error", err)
			}
		}
		if notice != nil && strings.TrimSpace(notice.Email) != "" {
			name := notice.CustomerName
			if name == "" {
				name = "Customer"
			}
			if err := mail.To(mail.Addr(notice.Email, name)).Send(ctx, mails.SubscriptionExpired{CustomerName: name, PlanName: notice.PlanName}); err != nil {
				slog.WarnContext(ctx, "subscription expiry email failed", "subscription_id", subscription.ID, "error", err)
			}
		}
	}
	return result, nil
}
