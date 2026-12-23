package actions

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"app/events"
	"app/mails"
	"app/models"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/mail"
	"go.laravel.com/model"
)

var (
	ErrPaymentNotActivatable = errors.New("payment cannot be activated")
	ErrPaymentInconsistent   = errors.New("paid payment has no subscription")
)

type PaymentActivation struct {
	Payment      models.Payment
	Subscription models.Subscription
	Customer     models.Customer
	Activated    bool
}

// ActivatePayment marks a pending payment paid and activates the matching
// subscription with the entitlement snapshot stored on the payment. It is
// idempotent: a payment that is already paid returns its existing
// subscription without creating a second subscription, audit entry, or
// confirmation email.
func ActivatePayment(ctx context.Context, paymentID int64, actorID *int64, reason, auditAction string) (PaymentActivation, error) {
	var result PaymentActivation
	err := db.Transaction(ctx, func(ctx context.Context) error {
		activation, err := ActivatePaymentTx(ctx, paymentID, actorID, reason, auditAction)
		if err != nil {
			return err
		}
		result = activation
		return nil
	})
	if err != nil {
		return PaymentActivation{}, err
	}
	if result.Activated {
		NotifyPaymentActivation(ctx, result)
	}
	return result, nil
}

// ActivatePaymentTx performs payment activation inside the caller's
// transaction. Callers dispatch notifications with NotifyPaymentActivation
// after the outermost transaction commits.
func ActivatePaymentTx(ctx context.Context, paymentID int64, actorID *int64, reason, auditAction string) (PaymentActivation, error) {
	var result PaymentActivation
	payment, err := model.Query[models.Payment]().WhereEq("id", paymentID).LockForUpdate().First(ctx)
	if err != nil {
		return PaymentActivation{}, err
	}
	if payment.Status == models.PaymentPaid {
		if payment.SubscriptionID == nil {
			return PaymentActivation{}, ErrPaymentInconsistent
		}
		subscription, err := model.Query[models.Subscription]().Find(ctx, *payment.SubscriptionID)
		if err != nil {
			return PaymentActivation{}, err
		}
		customer, err := model.Query[models.Customer]().Find(ctx, payment.CustomerID)
		if err != nil {
			return PaymentActivation{}, err
		}
		return PaymentActivation{Payment: payment, Subscription: subscription, Customer: customer}, nil
	}
	if payment.Status != models.PaymentPending && payment.Status != models.PaymentInitiated {
		return PaymentActivation{}, ErrPaymentNotActivatable
	}
	if payment.Currency != "MMK" {
		return PaymentActivation{}, fmt.Errorf("%w: unsupported currency", ErrPaymentNotActivatable)
	}
	if payment.Amount <= 0 {
		return PaymentActivation{}, fmt.Errorf("%w: invalid amount", ErrPaymentNotActivatable)
	}
	if payment.DurationMonths <= 0 {
		return PaymentActivation{}, fmt.Errorf("%w: invalid duration", ErrPaymentNotActivatable)
	}
	customer, err := model.Query[models.Customer]().WhereEq("id", payment.CustomerID).LockForUpdate().First(ctx)
	if err != nil {
		return PaymentActivation{}, err
	}
	now := date.Now(ctx)
	startsAt := now
	active, err := model.Query[models.Subscription]().
		WhereEq("customer_id", customer.ID).
		WhereEq("status", string(models.SubscriptionActive)).
		WhereGt("ends_at", now).
		OrderByDesc("ends_at").
		Limit(1).
		Get(ctx)
	if err != nil {
		return PaymentActivation{}, err
	}
	if len(active) > 0 && active[0].EndsAt != nil {
		startsAt = *active[0].EndsAt
	}
	endsAt := startsAt.AddDate(0, int(payment.DurationMonths), 0)
	subscription := models.Subscription{
		CustomerID:      customer.ID,
		Plan:            payment.PlanName,
		BillingPeriod:   payment.BillingPeriod,
		DurationMonths:  payment.DurationMonths,
		MaxProfiles:     payment.MaxProfiles,
		GracePeriodDays: payment.GracePeriodDays,
		Entitlements:    payment.Entitlements,
		Amount:          payment.Amount,
		Currency:        payment.Currency,
		Status:          models.SubscriptionActive,
		StartsAt:        startsAt,
		EndsAt:          &endsAt,
	}
	if err := model.Create(ctx, &subscription); err != nil {
		return PaymentActivation{}, err
	}
	payment.Status = models.PaymentPaid
	payment.SubscriptionID = &subscription.ID
	payment.PaidAt = &now
	if actorID != nil {
		payment.ReviewedBy = actorID
		payment.ReviewedAt = &now
	}
	if trimmed := strings.TrimSpace(reason); trimmed != "" {
		payment.ReviewReason = &trimmed
	}
	if err := model.Save(ctx, &payment); err != nil {
		return PaymentActivation{}, err
	}
	action := auditAction
	if action == "" {
		action = "payment.approved"
	}
	if err := RecordAudit(ctx, actorID, action, "payment", payment.ID, strings.TrimSpace(reason), "subscription_id="+fmt.Sprint(subscription.ID)); err != nil {
		return PaymentActivation{}, err
	}
	event := models.SubscriptionAdminEvent{
		SubscriptionID: subscription.ID,
		ActorUserID:    actorID,
		Action:         "payment_activated",
		Reason:         strings.TrimSpace(reason),
		Details:        fmt.Sprintf("payment_id=%d; starts=%s; ends=%s", payment.ID, startsAt.UTC().Format(time.RFC3339), endsAt.UTC().Format(time.RFC3339)),
	}
	if err := model.Create(ctx, &event); err != nil {
		return PaymentActivation{}, err
	}
	result = PaymentActivation{Payment: payment, Subscription: subscription, Customer: customer, Activated: true}
	return result, nil
}

// NotifyPaymentActivation dispatches the paid event and sends the customer
// confirmation after activation has committed.
func NotifyPaymentActivation(ctx context.Context, activation PaymentActivation) {
	if !activation.Activated {
		return
	}
	if err := event.Dispatch(ctx, events.PaymentPaid{PaymentID: activation.Payment.ID, CustomerID: activation.Customer.ID, SubscriptionID: activation.Subscription.ID}); err != nil {
		slog.WarnContext(ctx, "payment paid event dispatch failed", "payment_id", activation.Payment.ID, "error", err)
	}
	confirmPayment(ctx, activation)
}

func confirmPayment(ctx context.Context, activation PaymentActivation) {
	endsAt := time.Time{}
	if activation.Subscription.EndsAt != nil {
		endsAt = *activation.Subscription.EndsAt
	}
	name := activation.Customer.Name
	if strings.TrimSpace(name) == "" {
		name = "Customer"
	}
	err := mail.To(mail.Addr(activation.Customer.Email, name)).Send(ctx, mails.PaymentConfirmed{
		CustomerName: name,
		PlanName:     activation.Subscription.Plan,
		Amount:       activation.Payment.Amount,
		Currency:     activation.Payment.Currency,
		EndsAt:       endsAt,
		Subscription: activation.Subscription.ID,
	})
	if err != nil {
		slog.WarnContext(ctx, "payment confirmation email failed", "payment_id", activation.Payment.ID, "error", err)
	}
}

func IsPaymentActivatableError(err error) bool {
	return errors.Is(err, ErrPaymentNotActivatable) || errors.Is(err, ErrPaymentInconsistent)
}
