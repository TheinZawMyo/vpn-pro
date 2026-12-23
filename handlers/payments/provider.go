package payments

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"app/actions"
	"app/models"
	"app/services"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// ProviderCheckout selects a plan and billing term. The client never supplies
// the amount; the server snapshots the plan price when creating the pending
// payment.
type ProviderCheckout struct {
	PlanID         int64  `json:"plan_id"`
	Provider       string `json:"provider"`
	BillingPeriod  string `json:"billing_period"`
	IdempotencyKey string `json:"idempotency_key"`
}

func (f *ProviderCheckout) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PlanID, rule.Required, rule.Min(1)),
		rule.Field(&f.Provider, rule.Required, rule.Min(2), rule.Max(40)),
		rule.Field(&f.BillingPeriod, rule.Max(20)),
		rule.Field(&f.IdempotencyKey, rule.Max(128)),
	)
}

// Checkout creates a pending provider payment with a server-calculated amount
// and a unique merchant reference. Reusing an idempotency key returns the
// earlier payment for the same customer.
func Checkout(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.RoleCustomer {
		return web.Abort(404)
	}
	form, err := r.Validate[ProviderCheckout]()
	if err != nil {
		return web.Fail(err)
	}
	provider := normalizeProvider(form.Provider)
	if !validProvider(provider) || provider == "manual" {
		return web.Invalid("provider", "Choose a supported payment provider.")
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
	billingPeriod := models.BillingPeriod(strings.ToLower(strings.TrimSpace(form.BillingPeriod)))
	if billingPeriod == "" {
		billingPeriod = plan.BillingPeriod
	}
	if billingPeriod != plan.BillingPeriod {
		return web.Invalid("billing_period", "The selected billing term is not available for this plan.")
	}
	key := strings.TrimSpace(form.IdempotencyKey)
	if key == "" {
		key, err = Key()
		if err != nil {
			return web.Fail(err)
		}
	}
	var payment models.Payment
	err = db.TransactionWithAttempts(r, 3, func(ctx context.Context) error {
		prior, err := model.Query[models.Payment]().WhereEq("idempotency_key", key).Limit(1).Get(ctx)
		if err != nil {
			return err
		}
		if len(prior) > 0 {
			if prior[0].CustomerID != customer.ID {
				return errCheckoutOwnership
			}
			payment = prior[0]
			return nil
		}
		merchantReference, err := newMerchantReference()
		if err != nil {
			return err
		}
		payment = models.Payment{
			CustomerID:           customer.ID,
			PlanID:               plan.ID,
			PlanName:             plan.Name,
			BillingPeriod:        plan.BillingPeriod,
			DurationMonths:       plan.DurationMonths,
			MaxProfiles:          plan.MaxProfiles,
			GracePeriodDays:      plan.GracePeriodDays,
			Entitlements:         plan.Entitlements,
			Amount:               plan.Amount,
			Currency:             plan.Currency,
			Method:               "provider",
			TransactionReference: merchantReference,
			Status:               models.PaymentPending,
			Provider:             provider,
			MerchantReference:    &merchantReference,
			IdempotencyKey:       key,
		}
		return model.Create(ctx, &payment)
	})
	if err != nil {
		if err == errCheckoutOwnership {
			return web.Abort(404)
		}
		if db.IsUniqueViolation(err) {
			prior, findErr := model.Query[models.Payment]().WhereEq("idempotency_key", key).Limit(1).Get(r)
			if findErr == nil && len(prior) > 0 {
				if prior[0].CustomerID != customer.ID {
					return web.Abort(404)
				}
				payment = prior[0]
			} else {
				return web.Fail(err)
			}
		} else {
			return web.Fail(err)
		}
	}
	payload := map[string]any{
		"payment_id":         payment.ID,
		"merchant_reference": payment.MerchantReference,
		"provider":           payment.Provider,
		"amount":             payment.Amount,
		"currency":           payment.Currency,
		"billing_period":     payment.BillingPeriod,
		"status":             payment.Status,
	}
	if r.ExpectsJSON() {
		return web.JSON(payload).WithStatus(http.StatusCreated)
	}
	inertia.Flash(r, "status", "Checkout created. Complete payment with the selected provider using merchant reference "+value(payment.MerchantReference)+".")
	return web.RedirectRoute("dashboard")
}

var errCheckoutOwnership = fmt.Errorf("checkout idempotency key belongs to another customer")

func normalizeProvider(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var b strings.Builder
	for _, ch := range value {
		if ch >= 'a' && ch <= 'z' || ch >= '0' && ch <= '9' || ch == '_' || ch == '-' {
			b.WriteRune(ch)
		}
	}
	return b.String()
}

func validProvider(value string) bool {
	return value != "" && len(value) >= 2 && len(value) <= 40
}

func newMerchantReference() (string, error) {
	var value [12]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", fmt.Errorf("generate merchant reference: %w", err)
	}
	return "PAY-" + strings.ToUpper(hex.EncodeToString(value[:])), nil
}

type providerWebhook struct {
	EventID           string           `json:"event_id"`
	ID                string           `json:"id"`
	EventType         string           `json:"event_type"`
	Type              string           `json:"type"`
	MerchantReference string           `json:"merchant_reference"`
	Reference         string           `json:"reference"`
	ProviderPaymentID string           `json:"provider_payment_id"`
	TransactionID     string           `json:"transaction_id"`
	Amount            int64            `json:"amount"`
	Currency          string           `json:"currency"`
	Status            string           `json:"status"`
	FailureReason     string           `json:"failure_reason"`
	Data              *providerWebhook `json:"data"`
}

func (p providerWebhook) resolved() providerWebhook {
	if p.Data != nil {
		child := p.Data.resolved()
		if child.EventID == "" {
			child.EventID = p.EventID
		}
		if child.ID == "" {
			child.ID = p.ID
		}
		if child.EventType == "" {
			child.EventType = p.EventType
		}
		if child.Type == "" {
			child.Type = p.Type
		}
		if child.MerchantReference == "" {
			child.MerchantReference = p.MerchantReference
		}
		if child.Reference == "" {
			child.Reference = p.Reference
		}
		if child.ProviderPaymentID == "" {
			child.ProviderPaymentID = p.ProviderPaymentID
		}
		if child.TransactionID == "" {
			child.TransactionID = p.TransactionID
		}
		if child.Amount == 0 {
			child.Amount = p.Amount
		}
		if child.Currency == "" {
			child.Currency = p.Currency
		}
		if child.Status == "" {
			child.Status = p.Status
		}
		if child.FailureReason == "" {
			child.FailureReason = p.FailureReason
		}
		p = child
	}
	if p.EventID == "" {
		p.EventID = p.ID
	}
	if p.EventType == "" {
		p.EventType = p.Type
	}
	if p.MerchantReference == "" {
		p.MerchantReference = p.Reference
	}
	if p.ProviderPaymentID == "" {
		p.ProviderPaymentID = p.TransactionID
	}
	p.Currency = strings.ToUpper(strings.TrimSpace(p.Currency))
	p.Status = strings.ToLower(strings.TrimSpace(p.Status))
	p.EventType = strings.ToLower(strings.TrimSpace(p.EventType))
	p.MerchantReference = strings.TrimSpace(p.MerchantReference)
	p.ProviderPaymentID = strings.TrimSpace(p.ProviderPaymentID)
	p.EventID = strings.TrimSpace(p.EventID)
	return p
}

// ProviderWebhook verifies and processes a signed payment provider callback.
// It is mounted on the API router so it never uses customer session auth.
func ProviderWebhook(r *web.Request) *web.Response {
	provider := normalizeProvider(r.PathValue("provider"))
	if !validProvider(provider) {
		return web.JSON(map[string]string{"message": "Unknown payment provider."}).WithStatus(http.StatusNotFound)
	}
	raw, err := r.PeekBody(64 << 10)
	if err != nil {
		return web.JSON(map[string]string{"message": "Could not read callback body."}).WithStatus(http.StatusBadRequest)
	}
	svc := services.From(r)
	secret := ""
	var tolerance time.Duration
	if svc != nil {
		secret = svc.PaymentSecret(provider)
		tolerance = svc.WebhookTolerance
	}
	if tolerance <= 0 {
		tolerance = 5 * time.Minute
	}
	if strings.TrimSpace(secret) == "" {
		return web.JSON(map[string]string{"message": "Payment provider is not configured."}).WithStatus(http.StatusServiceUnavailable)
	}
	timestamp := firstHeader(r, "X-Webhook-Timestamp", "X-Timestamp")
	signature := firstHeader(r, "X-Webhook-Signature", "X-Signature", "X-Provider-Signature")
	if timestamp != "" {
		seconds, parseErr := strconv.ParseInt(timestamp, 10, 64)
		if parseErr != nil {
			return web.JSON(map[string]string{"message": "Invalid callback timestamp."}).WithStatus(http.StatusUnauthorized)
		}
		now := date.Now(r)
		skew := now.Sub(time.Unix(seconds, 0))
		if skew < 0 {
			skew = -skew
		}
		if skew > tolerance {
			return web.JSON(map[string]string{"message": "Stale callback timestamp."}).WithStatus(http.StatusUnauthorized)
		}
	}
	if !services.VerifyWebhookSignature(secret, timestamp, raw, signature) {
		if err := actions.RecordAudit(r, nil, "payment.webhook_signature_rejected", "payment_provider", 0, "Invalid callback signature", "provider="+provider); err != nil {
			return web.Fail(err)
		}
		return web.JSON(map[string]string{"message": "Invalid callback signature."}).WithStatus(http.StatusUnauthorized)
	}
	var payload providerWebhook
	if err := json.Unmarshal(raw, &payload); err != nil {
		return web.JSON(map[string]string{"message": "The callback body must be valid JSON."}).WithStatus(http.StatusBadRequest)
	}
	payload = payload.resolved()
	eventID := payload.EventID
	if eventID == "" {
		eventID = firstHeader(r, "X-Event-Id", "X-Provider-Event-Id")
	}
	if eventID == "" || len(eventID) > 200 {
		return web.JSON(map[string]string{"message": "Callback event ID is required."}).WithStatus(http.StatusBadRequest)
	}
	if payload.MerchantReference == "" {
		return web.JSON(map[string]string{"message": "Merchant reference is required."}).WithStatus(http.StatusBadRequest)
	}
	payloadHash := sha256.Sum256(raw)
	hash := hex.EncodeToString(payloadHash[:])

	var activation actions.PaymentActivation
	duplicate := false
	var rejectStatus int
	var rejectMessage string
	err = db.Transaction(r, func(ctx context.Context) error {
		existing, err := model.Query[models.PaymentProviderEvent]().
			WhereEq("provider", provider).
			WhereEq("event_id", eventID).
			Limit(1).
			Get(ctx)
		if err != nil {
			return err
		}
		if len(existing) > 0 {
			duplicate = true
			return nil
		}
		payments, err := model.Query[models.Payment]().WhereEq("merchant_reference", payload.MerchantReference).LockForUpdate().Limit(1).Get(ctx)
		if err != nil {
			return err
		}
		if len(payments) == 0 {
			rejectStatus = http.StatusNotFound
			rejectMessage = "Unknown merchant reference."
			return nil
		}
		payment := &payments[0]
		now := date.Now(ctx)
		event := models.PaymentProviderEvent{
			Provider:    provider,
			EventID:     eventID,
			EventType:   firstNonEmpty(payload.EventType, payload.Status, "unknown"),
			PaymentID:   &payment.ID,
			Status:      models.ProviderEventProcessed,
			PayloadHash: hash,
			ReceivedAt:  now,
		}
		if payment.Provider != provider || payment.Currency != payload.Currency || payment.Amount != payload.Amount {
			event.Status = models.ProviderEventRejected
			event.ProcessedAt = &now
			if err := model.Create(ctx, &event); err != nil {
				return err
			}
			if err := actions.RecordAudit(ctx, nil, "payment.webhook_rejected", "payment", payment.ID, "Callback amount, currency, or provider mismatch", "provider="+provider+"; event_id="+eventID); err != nil {
				return err
			}
			rejectStatus = http.StatusUnprocessableEntity
			rejectMessage = "Callback amount, currency, or provider does not match the payment."
			return nil
		}
		if isFailedProviderStatus(payload.Status, payload.EventType) {
			if terminalPaymentStatus(payment.Status) {
				event.ProcessedAt = &now
				if err := model.Create(ctx, &event); err != nil {
					return err
				}
				return actions.RecordAudit(ctx, nil, "payment.provider_failed_ignored", "payment", payment.ID, "Ignored failure callback for an already finalised payment", "provider="+provider+"; event_id="+eventID)
			}
			payment.Status = models.PaymentFailed
			reason := strings.TrimSpace(payload.FailureReason)
			if reason == "" {
				reason = "Payment provider reported failure"
			}
			payment.FailureReason = &reason
			if payload.ProviderPaymentID != "" {
				payment.ProviderPaymentID = &payload.ProviderPaymentID
			}
			if err := model.Save(ctx, payment); err != nil {
				return err
			}
			event.ProcessedAt = &now
			if err := model.Create(ctx, &event); err != nil {
				return err
			}
			return actions.RecordAudit(ctx, nil, "payment.provider_failed", "payment", payment.ID, reason, "provider="+provider+"; event_id="+eventID)
		}
		if !isSuccessfulProviderStatus(payload.Status, payload.EventType) {
			event.ProcessedAt = &now
			if err := model.Create(ctx, &event); err != nil {
				return err
			}
			return nil
		}
		if payload.ProviderPaymentID != "" {
			payment.ProviderPaymentID = &payload.ProviderPaymentID
			if err := model.Save(ctx, payment); err != nil {
				return err
			}
		}
		event.ProcessedAt = &now
		if err := model.Create(ctx, &event); err != nil {
			return err
		}
		activated, err := actions.ActivatePaymentTx(ctx, payment.ID, nil, "Provider callback confirmed payment", "payment.provider_paid")
		if err != nil {
			return err
		}
		activation = activated
		return nil
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			duplicate = true
		} else if actions.IsPaymentActivatableError(err) {
			return web.JSON(map[string]string{"message": "Payment cannot be activated."}).WithStatus(http.StatusConflict)
		} else {
			return web.Fail(err)
		}
	}
	if duplicate {
		return web.JSON(map[string]string{"status": "duplicate"}).WithStatus(http.StatusOK)
	}
	if rejectStatus != 0 {
		return web.JSON(map[string]string{"message": rejectMessage}).WithStatus(rejectStatus)
	}
	if activation.Activated {
		actions.NotifyPaymentActivation(r, activation)
	}
	return web.JSON(map[string]string{"status": "ok"}).WithStatus(http.StatusOK)
}

func firstHeader(r *web.Request, names ...string) string {
	for _, name := range names {
		if value := strings.TrimSpace(r.Header.Get(name)); value != "" {
			return value
		}
	}
	return ""
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func terminalPaymentStatus(status string) bool {
	switch status {
	case models.PaymentPaid, models.PaymentRefunded, models.PaymentPartiallyRefunded, models.PaymentDisputed:
		return true
	}
	return false
}

func isSuccessfulProviderStatus(status, eventType string) bool {
	for _, value := range []string{status, eventType} {
		value = strings.ToLower(strings.TrimSpace(value))
		for _, suffix := range []string{"paid", "succeeded", "success", "completed", "captured", "settled", "payment_success"} {
			if value == suffix || strings.HasSuffix(value, "."+suffix) || strings.HasSuffix(value, "_"+suffix) {
				return true
			}
		}
	}
	return false
}

func isFailedProviderStatus(status, eventType string) bool {
	for _, value := range []string{status, eventType} {
		value = strings.ToLower(strings.TrimSpace(value))
		for _, suffix := range []string{"failed", "failure", "cancelled", "canceled", "expired", "declined", "payment_failed"} {
			if value == suffix || strings.HasSuffix(value, "."+suffix) || strings.HasSuffix(value, "_"+suffix) {
				return true
			}
		}
	}
	return false
}

func value(ptr *string) string {
	if ptr == nil {
		return ""
	}
	return *ptr
}
