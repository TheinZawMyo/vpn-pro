package payments

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SubmitPayment struct {
	PlanID               int64  `json:"plan_id"`
	Method               string `json:"method"`
	TransactionReference string `json:"transaction_reference"`
	CustomerNote         string `json:"customer_note"`
	IdempotencyKey       string `json:"idempotency_key"`
}

func (f *SubmitPayment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PlanID, rule.Required, rule.Min(1)),
		rule.Field(&f.Method, rule.Required, rule.In("bank_transfer", "mobile_wallet", "cash")),
		rule.Field(&f.TransactionReference, rule.Required, rule.Min(4), rule.Max(120)),
		rule.Field(&f.CustomerNote, rule.Max(1000)),
		rule.Field(&f.IdempotencyKey, rule.Required, rule.Min(16), rule.Max(128)),
	)
}

type ReviewPayment struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

type RequestRefund struct {
	Reason string `json:"reason"`
}

func (f *RequestRefund) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Required, rule.Min(10), rule.Max(1000)))
}

type RefundReviewForm struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

func (f *RefundReviewForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Decision, rule.Required, rule.In("approve", "reject")),
		rule.Field(&f.Reason, rule.Required, rule.Min(5), rule.Max(500)),
	)
}

func (f *ReviewPayment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Decision, rule.Required, rule.In("approve", "reject")),
		rule.Field(&f.Reason, rule.Required, rule.Min(5), rule.Max(500)),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSubscriptions()); err != nil {
		return web.Fail(err)
	}
	payments, err := model.Query[models.Payment]().With("customer", "plan").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/Payments/Index", inertia.Props{"payments": payments, "user": models.CurrentUser(r)})
}

func Receipt(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.RoleCustomer {
		return web.Abort(404)
	}
	payment, err := model.FromRoute[models.Payment](r)
	if err != nil {
		return web.Fail(err)
	}
	customer, err := model.Query[models.Customer]().WhereEq("user_id", user.ID).First(r)
	if err != nil {
		return web.Fail(err)
	}
	if payment.CustomerID != customer.ID || payment.Status != models.PaymentPaid && payment.Status != models.PaymentRefunded && payment.Status != models.PaymentPartiallyRefunded {
		return web.Abort(404)
	}
	receipt := map[string]any{
		"id": payment.ID, "plan_name": payment.PlanName, "billing_period": payment.BillingPeriod,
		"duration_months": payment.DurationMonths, "amount": payment.Amount, "currency": payment.Currency,
		"method": payment.Method, "transaction_reference": payment.TransactionReference,
		"status": payment.Status, "reviewed_at": payment.ReviewedAt,
		"created_at": payment.CreatedAt, "subscription_id": payment.SubscriptionID,
	}
	return inertia.Render("Customer/Payments/Receipt", inertia.Props{"payment": receipt, "user": user})
}

func Submit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.RoleCustomer {
		return web.Abort(404)
	}
	form, err := r.Validate[SubmitPayment]()
	if err != nil {
		return web.Fail(err)
	}
	customer, err := model.Query[models.Customer]().WhereEq("user_id", user.ID).First(r)
	if err != nil {
		return web.Fail(err)
	}
	plan, err := model.Query[models.SubscriptionPlan]().WhereEq("id", form.PlanID).WhereEq("is_active", true).WhereEq("is_visible", true).First(r)
	if err != nil {
		return web.Fail(err)
	}
	if plan.Currency != "MMK" {
		return web.Invalid("plan_id", "Only MMK payments are accepted.")
	}
	priorPayments, err := model.Query[models.Payment]().WhereEq("idempotency_key", form.IdempotencyKey).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(priorPayments) > 0 {
		prior := priorPayments[0]
		if prior.CustomerID != customer.ID {
			return web.Abort(404)
		}
		inertia.Flash(r, "status", "This payment submission was already received.")
		return web.RedirectRoute("dashboard")
	}
	payment := models.Payment{
		CustomerID: customer.ID, PlanID: plan.ID, PlanName: plan.Name,
		BillingPeriod: plan.BillingPeriod, DurationMonths: plan.DurationMonths,
		MaxProfiles: plan.MaxProfiles, GracePeriodDays: plan.GracePeriodDays,
		Entitlements: plan.Entitlements, Amount: plan.Amount, Currency: "MMK",
		Method: form.Method, TransactionReference: strings.TrimSpace(form.TransactionReference),
		CustomerNote: optional(form.CustomerNote), Status: models.PaymentPending,
		IdempotencyKey: form.IdempotencyKey,
	}
	if err := model.Create(r, &payment); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Payment details submitted. Your subscription will start after an administrator verifies the transfer.")
	return web.RedirectRoute("dashboard")
}

func Review(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSubscriptions()); err != nil {
		return web.Fail(err)
	}
	payment, err := model.FromRoute[models.Payment](r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ReviewPayment]()
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		locked, err := model.Query[models.Payment]().WhereEq("id", payment.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if locked.Status != models.PaymentPending {
			return fmt.Errorf("payment has already been reviewed")
		}
		now := date.Now(ctx)
		adminID := models.CurrentUser(ctx).ID
		locked.ReviewedBy = &adminID
		locked.ReviewedAt = &now
		reason := strings.TrimSpace(form.Reason)
		locked.ReviewReason = &reason
		if form.Decision == "reject" {
			locked.Status = models.PaymentFailed
			return model.Save(ctx, &locked)
		}
		if locked.Currency != "MMK" {
			return fmt.Errorf("payment currency is not MMK")
		}
		customer, err := model.Query[models.Customer]().WhereEq("id", locked.CustomerID).First(ctx)
		if err != nil {
			return err
		}
		subscription, err := createSubscription(ctx, customer, locked)
		if err != nil {
			return err
		}
		locked.Status = models.PaymentPaid
		locked.SubscriptionID = &subscription.ID
		return model.Save(ctx, &locked)
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Payment review saved.")
	return web.RedirectRoute("admin.payments.index")
}

func RefundRequest(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.RoleCustomer {
		return web.Abort(404)
	}
	payment, err := model.FromRoute[models.Payment](r)
	if err != nil {
		return web.Fail(err)
	}
	customer, err := model.Query[models.Customer]().WhereEq("user_id", user.ID).First(r)
	if err != nil {
		return web.Fail(err)
	}
	if payment.CustomerID != customer.ID {
		return web.Abort(404)
	}
	form, err := r.Validate[RequestRefund]()
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		locked, err := model.Query[models.Payment]().WhereEq("id", payment.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if locked.CustomerID != customer.ID || locked.Status != models.PaymentPaid || locked.RefundStatus != nil {
			return fmt.Errorf("payment is not eligible for a refund request")
		}
		now := date.Now(ctx)
		status := "pending"
		reason := strings.TrimSpace(form.Reason)
		locked.RefundStatus = &status
		locked.RefundRequestReason = &reason
		locked.RefundRequestedAt = &now
		return model.Save(ctx, &locked)
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Your refund request was sent for review.")
	return web.RedirectRoute("dashboard")
}

func ReviewRefund(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSubscriptions()); err != nil {
		return web.Fail(err)
	}
	payment, err := model.FromRoute[models.Payment](r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[RefundReviewForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		locked, err := model.Query[models.Payment]().WhereEq("id", payment.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if locked.Status != models.PaymentPaid || locked.RefundStatus == nil || *locked.RefundStatus != "pending" {
			return fmt.Errorf("payment has no pending refund request")
		}
		adminID := models.CurrentUser(ctx).ID
		reason := strings.TrimSpace(form.Reason)
		status := "rejected"
		if form.Decision == "approve" {
			status = "approved"
			locked.Status = models.PaymentRefunded
			if locked.SubscriptionID != nil {
				subscription, err := model.Query[models.Subscription]().WhereEq("id", *locked.SubscriptionID).LockForUpdate().First(ctx)
				if err != nil {
					return err
				}
				subscription.Status = models.SubscriptionRefunded
				subscription.AutoRenew = false
				subscription.CancelAtPeriodEnd = false
				subscription.CancelledAt = timePointer(date.Now(ctx))
				if err := model.Save(ctx, &subscription); err != nil {
					return err
				}
				profiles, err := model.Query[models.AccessKey]().WhereEq("subscription_id", subscription.ID).Get(ctx)
				if err != nil {
					return err
				}
				for i := range profiles {
					profile := &profiles[i]
					if profile.Status != models.ProfileActive && profile.Status != models.ProfileSuspended && profile.Status != models.ProfilePending {
						continue
					}
					from := profile.Status
					profile.Status = models.ProfileRevoking
					now := date.Now(ctx)
					profile.RevocationRequestedAt = &now
					if err := model.Save(ctx, profile); err != nil {
						return err
					}
					event := models.ProfileEvent{AccessKeyID: profile.ID, ActorUserID: &adminID, Action: "profile.refund_revocation_requested", FromStatus: &from, ToStatus: &profile.Status, Reason: &reason, CreatedAt: now}
					if err := model.Create(ctx, &event); err != nil {
						return err
					}
				}
			}
		}
		now := date.Now(ctx)
		locked.RefundStatus = &status
		locked.RefundReviewReason = &reason
		locked.RefundReviewedBy = &adminID
		locked.RefundReviewedAt = &now
		return model.Save(ctx, &locked)
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Refund request decision saved. Record approval only after the manual refund transfer is complete.")
	return web.RedirectRoute("admin.payments.index")
}

func createSubscription(ctx context.Context, customer models.Customer, payment models.Payment) (models.Subscription, error) {
	lockedCustomer, err := model.Query[models.Customer]().WhereEq("id", customer.ID).LockForUpdate().First(ctx)
	if err != nil {
		return models.Subscription{}, err
	}
	customer = lockedCustomer
	now := date.Now(ctx)
	startsAt := now
	active, err := model.Query[models.Subscription]().WhereEq("customer_id", customer.ID).WhereEq("status", models.SubscriptionActive).WhereGt("ends_at", now).OrderByDesc("ends_at").Limit(1).Get(ctx)
	if err != nil {
		return models.Subscription{}, err
	}
	if len(active) > 0 && active[0].EndsAt != nil {
		startsAt = *active[0].EndsAt
	}
	subscription := models.Subscription{
		CustomerID: customer.ID, Plan: payment.PlanName, BillingPeriod: payment.BillingPeriod,
		DurationMonths: payment.DurationMonths, MaxProfiles: payment.MaxProfiles,
		GracePeriodDays: payment.GracePeriodDays, Entitlements: payment.Entitlements,
		Amount: payment.Amount, Currency: "MMK", Status: models.SubscriptionActive,
		StartsAt: startsAt, EndsAt: timePointer(startsAt.AddDate(0, int(payment.DurationMonths), 0)),
	}
	return subscription, model.Create(ctx, &subscription)
}

func Key() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", fmt.Errorf("generate payment submission key: %w", err)
	}
	return hex.EncodeToString(value[:]), nil
}

func optional(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}

func timePointer(value time.Time) *time.Time { return &value }
