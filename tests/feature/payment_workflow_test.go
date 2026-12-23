package feature_test

import (
	"context"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/events"
	"app/jobs"
	"app/mails"
	"app/models"
)

func TestProviderCheckoutAndSignedWebhookActivateSubscription(t *testing.T) {
	client := workflowClient(t)
	sent := mailtest.New(client)
	dispatched := eventtest.New(client)

	user, customer := createCustomerUser(t, client)
	plan := createPlan(t, client, models.BillingQuarterly, 13000, wireGuardEntitlements("SG", "JP"))

	checkout := providerCheckout(t, client, user, plan, "kpay", "checkout-idempotency-0001")
	if checkout.Amount != plan.Amount {
		t.Fatalf("checkout amount = %d, want server-calculated %d", checkout.Amount, plan.Amount)
	}
	if checkout.Currency != "MMK" || checkout.Provider != "kpay" || checkout.Status != models.PaymentPending {
		t.Fatalf("unexpected checkout response: %+v", checkout)
	}
	if len(checkout.MerchantReference) < 8 {
		t.Fatalf("merchant reference = %q, want a unique reference", checkout.MerchantReference)
	}

	repeated := providerCheckout(t, client, user, plan, "kpay", "checkout-idempotency-0001")
	if repeated.PaymentID != checkout.PaymentID || repeated.MerchantReference != checkout.MerchantReference {
		t.Fatalf("idempotent checkout returned %+v, want the original %+v", repeated, checkout)
	}

	otherUser, _ := createCustomerUser(t, client)
	client.ActingAs(&otherUser).PostJSON("/payments/provider", map[string]any{
		"plan_id":         plan.ID,
		"provider":        "kpay",
		"billing_period":  string(plan.BillingPeriod),
		"idempotency_key": "checkout-idempotency-0001",
	}).AssertNotFound()

	payment, err := model.Query[models.Payment]().WhereEq("id", checkout.PaymentID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if payment.Status != models.PaymentPending || payment.MerchantReference == nil || *payment.MerchantReference != checkout.MerchantReference {
		t.Fatalf("pending payment not persisted correctly: %+v", payment)
	}
	if payment.TransactionReference != checkout.MerchantReference {
		t.Fatalf("transaction reference = %q, want %q", payment.TransactionReference, checkout.MerchantReference)
	}

	// Changing the plan after checkout must not change the pending payment or
	// the entitlement snapshot activated by the callback.
	originalPlanName := plan.Name
	originalEntitlements := plan.Entitlements.V
	originalAmount := plan.Amount
	plan.Amount = plan.Amount + 2500
	plan.Name = "Changed after checkout"
	plan.Entitlements = db.JSON[models.PlanEntitlements]{V: wireGuardEntitlements("US")}
	if err := model.Save(client.Context(), &plan); err != nil {
		t.Fatal(err)
	}

	now := client.Now()
	payload := webhookPayload{
		EventID:           "provider-event-1",
		EventType:         "payment.paid",
		MerchantReference: checkout.MerchantReference,
		ProviderPaymentID: "provider-txn-1",
		Amount:            originalAmount,
		Currency:          "MMK",
		Status:            "paid",
	}
	body := signedWebhookBody(t, payload)
	postProviderWebhook(t, client, "kpay", testWebhookSecret, now, body).
		AssertOK().
		AssertJSONPath("status", "ok")

	payment, err = model.Query[models.Payment]().WhereEq("id", checkout.PaymentID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if payment.Status != models.PaymentPaid || payment.PaidAt == nil || payment.SubscriptionID == nil {
		t.Fatalf("payment was not marked paid with a subscription: %+v", payment)
	}
	if payment.ProviderPaymentID == nil || *payment.ProviderPaymentID != "provider-txn-1" {
		t.Fatalf("provider payment id = %v, want provider-txn-1", payment.ProviderPaymentID)
	}
	if countRows(t, client.Context(), "payments", "customer_id = ?", customer.ID) != 1 {
		t.Fatalf("checkout and duplicate webhook must not create extra payments")
	}

	subscription, err := model.Query[models.Subscription]().Find(client.Context(), *payment.SubscriptionID)
	if err != nil {
		t.Fatal(err)
	}
	if subscription.Status != models.SubscriptionActive || subscription.CustomerID != customer.ID {
		t.Fatalf("unexpected subscription: %+v", subscription)
	}
	if subscription.StartsAt.Unix() != now.Unix() {
		t.Fatalf("subscription starts at %v, want %v", subscription.StartsAt, now)
	}
	if subscription.EndsAt == nil || subscription.EndsAt.Unix() != now.AddDate(0, 3, 0).Unix() {
		t.Fatalf("subscription ends at %v, want %v", subscription.EndsAt, now.AddDate(0, 3, 0))
	}
	if subscription.Amount != checkout.Amount || subscription.Currency != "MMK" || subscription.MaxProfiles != plan.MaxProfiles {
		t.Fatalf("subscription did not copy payment pricing: %+v", subscription)
	}
	if subscription.Plan != originalPlanName {
		t.Fatalf("subscription plan = %q, want snapshot %q", subscription.Plan, originalPlanName)
	}
	if len(subscription.Entitlements.V.AllowedProtocols) != 2 || subscription.Entitlements.V.AllowedProtocols[1] != "wireguard" {
		t.Fatalf("subscription entitlements = %+v", subscription.Entitlements.V)
	}
	if len(subscription.Entitlements.V.AllowedRegions) != len(originalEntitlements.AllowedRegions) || subscription.Entitlements.V.AllowedRegions[0] != originalEntitlements.AllowedRegions[0] {
		t.Fatalf("subscription entitlements changed with plan: %+v", subscription.Entitlements.V)
	}
	if countRows(t, client.Context(), "subscription_admin_events", "subscription_id = ? and action = ?", subscription.ID, "payment_activated") != 1 {
		t.Fatalf("expected one payment activation transition record")
	}
	if actionsList := listAuditActions(t, client.Context()); !containsStringValue(actionsList, "payment.provider_paid") {
		t.Fatalf("audit actions %v missing payment.provider_paid", actionsList)
	}
	dispatched.AssertDispatchedTimes[events.PaymentPaid](1)
	sent.AssertSentTimes[mails.PaymentConfirmed](1)
	sent.AssertSent(func(m mails.PaymentConfirmed, email *mail.Email) bool {
		return m.Subscription == subscription.ID && m.Amount == originalAmount && m.PlanName == originalPlanName && email.HasTo(customer.Email)
	})

	// The same provider event is acknowledged idempotently.
	postProviderWebhook(t, client, "kpay", testWebhookSecret, now, body).
		AssertOK().
		AssertJSONPath("status", "duplicate")

	// A different paid event for the already-paid payment is also idempotent.
	secondEvent := payload
	secondEvent.EventID = "provider-event-2"
	postProviderWebhook(t, client, "kpay", testWebhookSecret, now, signedWebhookBody(t, secondEvent)).
		AssertOK().
		AssertJSONPath("status", "ok")

	if countRows(t, client.Context(), "subscriptions", "customer_id = ?", customer.ID) != 1 {
		t.Fatalf("duplicate callbacks created another subscription")
	}
	if countRows(t, client.Context(), "payment_provider_events", "provider = ?", "kpay") != 2 {
		t.Fatalf("expected one stored event per provider event id")
	}
	dispatched.AssertDispatchedTimes[events.PaymentPaid](1)
	sent.AssertSentTimes[mails.PaymentConfirmed](1)
}

func TestProviderWebhookRejectsInvalidSignatureAndStaleTimestamp(t *testing.T) {
	client := workflowClient(t)
	user, _ := createCustomerUser(t, client)
	plan := createPlan(t, client, models.BillingMonthly, 5000, wireGuardEntitlements("SG"))
	checkout := providerCheckout(t, client, user, plan, "kpay", "checkout-reject-signature-1")

	payload := webhookPayload{
		EventID: "evt-bad-signature", EventType: "payment.paid",
		MerchantReference: checkout.MerchantReference, Amount: plan.Amount, Currency: "MMK", Status: "paid",
	}
	body := signedWebhookBody(t, payload)
	postProviderWebhook(t, client, "kpay", "wrong-secret", client.Now(), body).
		AssertUnauthorized()

	if countRows(t, client.Context(), "payment_provider_events", "event_id = ?", payload.EventID) != 0 {
		t.Fatalf("rejected signature must not record a processed provider event")
	}
	payment, err := model.Query[models.Payment]().Find(client.Context(), checkout.PaymentID)
	if err != nil {
		t.Fatal(err)
	}
	if payment.Status != models.PaymentPending {
		t.Fatalf("payment status = %q, want pending", payment.Status)
	}
	if !containsStringValue(listAuditActions(t, client.Context()), "payment.webhook_signature_rejected") {
		t.Fatalf("expected signature rejection audit record")
	}

	postProviderWebhook(t, client, "kpay", testWebhookSecret, client.Now().Add(-10*time.Minute), body).
		AssertUnauthorized()

	if countRows(t, client.Context(), "subscriptions", "customer_id = ?", payment.CustomerID) != 0 {
		t.Fatalf("stale callback must not activate a subscription")
	}
}

func TestProviderWebhookRejectsMismatchedPaymentDetails(t *testing.T) {
	client := workflowClient(t)
	user, _ := createCustomerUser(t, client)
	plan := createPlan(t, client, models.BillingMonthly, 5000, wireGuardEntitlements("SG"))
	checkout := providerCheckout(t, client, user, plan, "kpay", "checkout-mismatch-details-1")

	base := webhookPayload{
		EventID: "evt-mismatch", EventType: "payment.paid",
		MerchantReference: checkout.MerchantReference, Amount: plan.Amount, Currency: "MMK", Status: "paid",
	}

	cases := []struct {
		name     string
		provider string
		payload  webhookPayload
		status   int
	}{
		{
			name: "amount", provider: "kpay",
			payload: func() webhookPayload { p := base; p.EventID = "evt-amount"; p.Amount = plan.Amount + 1; return p }(),
			status:  422,
		},
		{
			name: "currency", provider: "kpay",
			payload: func() webhookPayload { p := base; p.EventID = "evt-currency"; p.Currency = "USD"; return p }(),
			status:  422,
		},
		{
			name: "provider", provider: "wave",
			payload: func() webhookPayload { p := base; p.EventID = "evt-provider"; return p }(),
			status:  422,
		},
		{
			name: "reference", provider: "kpay",
			payload: func() webhookPayload {
				p := base
				p.EventID = "evt-reference"
				p.MerchantReference = "PAY-DOES-NOT-EXIST"
				return p
			}(),
			status: 404,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			postProviderWebhook(t, client, tc.provider, testWebhookSecret, client.Now(), signedWebhookBody(t, tc.payload)).
				AssertStatus(tc.status)
		})
	}

	payment, err := model.Query[models.Payment]().Find(client.Context(), checkout.PaymentID)
	if err != nil {
		t.Fatal(err)
	}
	if payment.Status != models.PaymentPending {
		t.Fatalf("mismatched callbacks must leave payment pending, got %q", payment.Status)
	}
	if countRows(t, client.Context(), "subscriptions", "customer_id = ?", payment.CustomerID) != 0 {
		t.Fatalf("mismatched callbacks must not activate a subscription")
	}
	if countRows(t, client.Context(), "payment_provider_events", "status = ?", models.ProviderEventRejected) != 3 {
		t.Fatalf("expected rejected provider events for amount, currency, and provider mismatches")
	}
	actionsList := listAuditActions(t, client.Context())
	if !containsStringValue(actionsList, "payment.webhook_rejected") {
		t.Fatalf("audit actions %v missing payment.webhook_rejected", actionsList)
	}
}

func TestProviderWebhookHandlesFailureAndNeverDowngradesPaidPayment(t *testing.T) {
	client := workflowClient(t)
	user, _ := createCustomerUser(t, client)
	plan := createPlan(t, client, models.BillingMonthly, 5000, wireGuardEntitlements("SG"))
	checkout := providerCheckout(t, client, user, plan, "kpay", "checkout-failure-flow-0001")

	failed := webhookPayload{
		EventID: "evt-failed", EventType: "payment.failed",
		MerchantReference: checkout.MerchantReference, Amount: plan.Amount, Currency: "MMK",
		Status: "failed", FailureReason: "Insufficient funds",
	}
	postProviderWebhook(t, client, "kpay", testWebhookSecret, client.Now(), signedWebhookBody(t, failed)).
		AssertOK()

	payment, err := model.Query[models.Payment]().Find(client.Context(), checkout.PaymentID)
	if err != nil {
		t.Fatal(err)
	}
	if payment.Status != models.PaymentFailed || payment.FailureReason == nil || *payment.FailureReason != "Insufficient funds" {
		t.Fatalf("failed callback did not update payment: %+v", payment)
	}

	// A failed payment cannot be activated later by a success callback.
	paidAfterFailure := webhookPayload{
		EventID: "evt-paid-after-failure", EventType: "payment.paid",
		MerchantReference: checkout.MerchantReference, Amount: plan.Amount, Currency: "MMK", Status: "paid",
	}
	postProviderWebhook(t, client, "kpay", testWebhookSecret, client.Now(), signedWebhookBody(t, paidAfterFailure)).
		AssertConflict()

	// A fresh payment succeeds and a late failure callback does not downgrade it.
	second := providerCheckout(t, client, user, plan, "kpay", "checkout-failure-flow-0002")
	paid := webhookPayload{
		EventID: "evt-paid", EventType: "payment.paid",
		MerchantReference: second.MerchantReference, Amount: plan.Amount, Currency: "MMK", Status: "paid",
	}
	postProviderWebhook(t, client, "kpay", testWebhookSecret, client.Now(), signedWebhookBody(t, paid)).
		AssertOK()
	lateFailure := webhookPayload{
		EventID: "evt-late-failure", EventType: "payment.failed",
		MerchantReference: second.MerchantReference, Amount: plan.Amount, Currency: "MMK",
		Status: "failed", FailureReason: "Late failure",
	}
	postProviderWebhook(t, client, "kpay", testWebhookSecret, client.Now(), signedWebhookBody(t, lateFailure)).
		AssertOK()

	payment, err = model.Query[models.Payment]().Find(client.Context(), second.PaymentID)
	if err != nil {
		t.Fatal(err)
	}
	if payment.Status != models.PaymentPaid || payment.SubscriptionID == nil {
		t.Fatalf("late failure callback changed a paid payment: %+v", payment)
	}
}

func TestProviderRequiresConfigurationAndRejectsManualProvider(t *testing.T) {
	client := workflowClientWith(t, map[string]string{
		"PAYMENT_WEBHOOK_SECRET":       "",
		"PAYMENT_PROVIDER_KPAY_SECRET": "",
	})
	user, _ := createCustomerUser(t, client)
	plan := createPlan(t, client, models.BillingMonthly, 5000, wireGuardEntitlements("SG"))

	client.ActingAs(&user).PostJSON("/payments/provider", map[string]any{
		"plan_id":         plan.ID,
		"provider":        "manual",
		"billing_period":  string(plan.BillingPeriod),
		"idempotency_key": "checkout-manual-rejected-1",
	}).AssertUnprocessable()

	client.ActingAs(&user).PostJSON("/payments/provider", map[string]any{
		"plan_id":         plan.ID,
		"provider":        "kpay",
		"billing_period":  string(models.BillingAnnual),
		"idempotency_key": "checkout-wrong-term-0001",
	}).AssertUnprocessable().AssertInvalid("billing_period")

	now := client.Now()
	body := signedWebhookBody(t, webhookPayload{
		EventID: "evt-unconfigured", EventType: "payment.paid",
		MerchantReference: "PAY-ANY", Amount: plan.Amount, Currency: "MMK", Status: "paid",
	})
	postProviderWebhook(t, client, "kpay", "unused", now, body).
		AssertStatus(503)
}

func TestManualPaymentReviewCompatibilityAndIdempotency(t *testing.T) {
	client := workflowClient(t)
	sent := mailtest.New(client)
	dispatched := eventtest.New(client)

	user, customer := createCustomerUser(t, client)
	plan := createPlan(t, client, models.BillingMonthly, 5000, wireGuardEntitlements("SG"))
	admin := createAdminUser(t, client, models.RoleFinanceAdmin)

	client.ActingAs(&user).WithoutRedirects().Post("/payments", url.Values{
		"plan_id":               {strconv.FormatInt(plan.ID, 10)},
		"method":                {"bank_transfer"},
		"transaction_reference": {"BANK-TXN-001"},
		"customer_note":         {"Paid by bank transfer"},
		"idempotency_key":       {"manual-payment-key-0001"},
	}).AssertRedirect("/dashboard")

	client.ActingAs(&user).WithoutRedirects().Post("/payments", url.Values{
		"plan_id":               {strconv.FormatInt(plan.ID, 10)},
		"method":                {"bank_transfer"},
		"transaction_reference": {"BANK-TXN-001"},
		"idempotency_key":       {"manual-payment-key-0001"},
	}).AssertRedirect("/dashboard")

	payments, err := model.Query[models.Payment]().WhereEq("customer_id", customer.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(payments) != 1 || payments[0].Provider != "manual" || payments[0].Status != models.PaymentPending {
		t.Fatalf("manual submissions = %+v, want one pending manual payment", payments)
	}
	payment := payments[0]

	otherUser, _ := createCustomerUser(t, client)
	client.ActingAs(&otherUser).WithoutRedirects().Post("/payments", url.Values{
		"plan_id":               {strconv.FormatInt(plan.ID, 10)},
		"method":                {"bank_transfer"},
		"transaction_reference": {"BANK-TXN-002"},
		"idempotency_key":       {"manual-payment-key-0001"},
	}).AssertNotFound()

	client.ActingAs(&admin).WithoutRedirects().PutJSON("/admin/payments/"+strconv.FormatInt(payment.ID, 10), map[string]any{
		"decision": "approve",
		"reason":   "Verified bank transfer",
	}).AssertRedirect("/admin/payments")

	payment, err = model.Query[models.Payment]().Find(client.Context(), payment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if payment.Status != models.PaymentPaid || payment.SubscriptionID == nil || payment.PaidAt == nil {
		t.Fatalf("manual approval did not activate payment: %+v", payment)
	}
	if payment.Provider != "manual" {
		t.Fatalf("manual payment provider = %q, want manual", payment.Provider)
	}
	if countRows(t, client.Context(), "subscriptions", "customer_id = ?", customer.ID) != 1 {
		t.Fatalf("manual approval created wrong subscription count")
	}
	sent.AssertSentTimes[mails.PaymentConfirmed](1)
	dispatched.AssertDispatchedTimes[events.PaymentPaid](1)

	// Re-approving a paid payment stays idempotent.
	client.ActingAs(&admin).WithoutRedirects().PutJSON("/admin/payments/"+strconv.FormatInt(payment.ID, 10), map[string]any{
		"decision": "approve",
		"reason":   "Duplicate approval click",
	}).AssertRedirect("/admin/payments")
	if countRows(t, client.Context(), "subscriptions", "customer_id = ?", customer.ID) != 1 {
		t.Fatalf("repeated manual approval created another subscription")
	}
	sent.AssertSentTimes[mails.PaymentConfirmed](1)

	// A rejected manual payment stays failed and cannot be activated.
	rejected := models.Payment{
		CustomerID: customer.ID, PlanID: plan.ID, PlanName: plan.Name,
		BillingPeriod: plan.BillingPeriod, DurationMonths: plan.DurationMonths,
		MaxProfiles: plan.MaxProfiles, Entitlements: plan.Entitlements,
		Amount: plan.Amount, Currency: "MMK", Method: "bank_transfer",
		TransactionReference: "BANK-TXN-REJECT", Status: models.PaymentPending,
		Provider: "manual", IdempotencyKey: "manual-rejected-key-0001",
	}
	if err := model.Create(client.Context(), &rejected); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).WithoutRedirects().PutJSON("/admin/payments/"+strconv.FormatInt(rejected.ID, 10), map[string]any{
		"decision": "reject",
		"reason":   "Transfer not received",
	}).AssertRedirect("/admin/payments")
	rejected, err = model.Query[models.Payment]().Find(client.Context(), rejected.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rejected.Status != models.PaymentFailed {
		t.Fatalf("rejected payment status = %q, want failed", rejected.Status)
	}
}

func TestRenewalStartsAfterExistingActiveTerm(t *testing.T) {
	client := workflowClient(t)
	sent := mailtest.New(client)
	_, customer := createCustomerUser(t, client)
	plan := createPlan(t, client, models.BillingMonthly, 5000, wireGuardEntitlements("SG"))
	existing := createActiveSubscription(t, client, customer.ID, plan.Entitlements.V, plan.MaxProfiles, 0)

	payment := models.Payment{
		CustomerID: customer.ID, PlanID: plan.ID, PlanName: plan.Name,
		BillingPeriod: plan.BillingPeriod, DurationMonths: plan.DurationMonths,
		MaxProfiles: plan.MaxProfiles, GracePeriodDays: plan.GracePeriodDays,
		Entitlements: plan.Entitlements, Amount: plan.Amount, Currency: "MMK",
		Method: "provider", TransactionReference: "PAY-RENEWAL-0001",
		Status: models.PaymentPending, Provider: "kpay",
		MerchantReference: ptrString("PAY-RENEWAL-0001"), IdempotencyKey: "renewal-payment-key-0001",
	}
	if err := model.Create(client.Context(), &payment); err != nil {
		t.Fatal(err)
	}
	activation, err := actions.ActivatePayment(client.Context(), payment.ID, nil, "Renewal callback", "payment.provider_paid")
	if err != nil {
		t.Fatal(err)
	}
	if !activation.Activated {
		t.Fatal("expected renewed payment to activate")
	}
	subscription := activation.Subscription
	if existing.EndsAt == nil || subscription.StartsAt.Unix() != existing.EndsAt.Unix() {
		t.Fatalf("renewal starts at %v, want existing term end %v", subscription.StartsAt, existing.EndsAt)
	}
	wantEnd := existing.EndsAt.AddDate(0, int(plan.DurationMonths), 0)
	if subscription.EndsAt == nil || subscription.EndsAt.Unix() != wantEnd.Unix() {
		t.Fatalf("renewal ends at %v, want %v", subscription.EndsAt, wantEnd)
	}
	if countRows(t, client.Context(), "subscriptions", "customer_id = ?", customer.ID) != 2 {
		t.Fatalf("expected a separate renewal term subscription row")
	}
	sent.AssertSentTimes[mails.PaymentConfirmed](1)
}

func TestConcurrentPaymentActivationCreatesOneSubscriptionAndNotification(t *testing.T) {
	client := workflowClient(t)
	sent := mailtest.New(client)
	dispatched := eventtest.New(client)
	user, customer := createCustomerUser(t, client)
	plan := createPlan(t, client, models.BillingMonthly, 5000, wireGuardEntitlements("SG"))

	payment := models.Payment{
		CustomerID: customer.ID, PlanID: plan.ID, PlanName: plan.Name,
		BillingPeriod: plan.BillingPeriod, DurationMonths: plan.DurationMonths,
		MaxProfiles: plan.MaxProfiles, Entitlements: plan.Entitlements,
		Amount: plan.Amount, Currency: "MMK", Method: "provider",
		TransactionReference: "PAY-CONCURRENT-0001", Status: models.PaymentPending,
		Provider: "kpay", MerchantReference: ptrString("PAY-CONCURRENT-0001"),
		IdempotencyKey: "concurrent-payment-key-0001",
	}
	if err := model.Create(client.Context(), &payment); err != nil {
		t.Fatal(err)
	}
	_ = user

	var activated atomic.Int64
	var wg sync.WaitGroup
	errs := make(chan error, 4)
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx := db.Concurrent(client.Context())
			activation, err := actions.ActivatePayment(ctx, payment.ID, nil, "Concurrent activation", "payment.provider_paid")
			if err != nil {
				errs <- err
				return
			}
			if activation.Activated {
				activated.Add(1)
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent activation failed: %v", err)
	}
	if got := activated.Load(); got != 1 {
		t.Fatalf("activated count = %d, want 1", got)
	}
	if countRows(t, client.Context(), "subscriptions", "customer_id = ?", customer.ID) != 1 {
		t.Fatalf("concurrent activation created wrong number of subscriptions")
	}
	if countRows(t, client.Context(), "subscription_admin_events", "action = ?", "payment_activated") != 1 {
		t.Fatalf("concurrent activation created wrong number of transition records")
	}
	dispatched.AssertDispatchedTimes[events.PaymentPaid](1)
	sent.AssertSentTimes[mails.PaymentConfirmed](1)
}

func TestConcurrentDuplicateProviderWebhooksActivateOnce(t *testing.T) {
	client := workflowClient(t)
	sent := mailtest.New(client)
	dispatched := eventtest.New(client)
	user, customer := createCustomerUser(t, client)
	plan := createPlan(t, client, models.BillingMonthly, 5000, wireGuardEntitlements("SG"))
	checkout := providerCheckout(t, client, user, plan, "kpay", "checkout-concurrent-webhook-0001")

	now := client.Now()
	payload := webhookPayload{
		EventID:           "evt-concurrent-webhook",
		EventType:         "payment.paid",
		MerchantReference: checkout.MerchantReference,
		ProviderPaymentID: "provider-concurrent-txn",
		Amount:            plan.Amount,
		Currency:          "MMK",
		Status:            "paid",
	}
	body := signedWebhookBody(t, payload)

	const attempts = 4
	type webhookResult struct {
		Status int
		Body   string
	}
	results := make(chan webhookResult, attempts)
	var wg sync.WaitGroup
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			browser := client.NewBrowser().WithContext(func(ctx context.Context) context.Context { return db.Concurrent(ctx) })
			response := postProviderWebhook(t, browser, "kpay", testWebhookSecret, now, body)
			results <- webhookResult{Status: response.Status, Body: response.Body}
		}()
	}
	wg.Wait()
	close(results)

	okCount, duplicateCount := 0, 0
	for result := range results {
		if result.Status != 200 {
			t.Fatalf("concurrent webhook status %d: %s", result.Status, result.Body)
		}
		switch {
		case strings.Contains(result.Body, `"status":"ok"`):
			okCount++
		case strings.Contains(result.Body, `"status":"duplicate"`):
			duplicateCount++
		default:
			t.Fatalf("unexpected concurrent webhook body: %s", result.Body)
		}
	}
	if okCount != 1 || duplicateCount != attempts-1 {
		t.Fatalf("concurrent webhook results ok=%d duplicate=%d, want 1/%d", okCount, duplicateCount, attempts-1)
	}
	if countRows(t, client.Context(), "subscriptions", "customer_id = ?", customer.ID) != 1 {
		t.Fatal("concurrent webhooks created wrong number of subscriptions")
	}
	if countRows(t, client.Context(), "payment_provider_events", "provider = ? and event_id = ?", "kpay", payload.EventID) != 1 {
		t.Fatal("concurrent webhooks stored wrong number of provider events")
	}
	dispatched.AssertDispatchedTimes[events.PaymentPaid](1)
	sent.AssertSentTimes[mails.PaymentConfirmed](1)
}

func TestExpiredSubscriptionBlocksConfigAndSchedulesRevocation(t *testing.T) {
	client := workflowClient(t)
	sent := mailtest.New(client)
	queued := queuetest.New(client)

	user, customer := createCustomerUser(t, client)
	entitlements := wireGuardEntitlements("SG")
	now := client.Now()
	ended := now.Add(-48 * time.Hour)
	subscription := createSubscriptionWithWindow(t, client, customer.ID, entitlements, 3, 0, now.AddDate(0, -1, 0), &ended)
	node := createWireGuardNode(t, client, "sg-expired-1", "SG", 5)
	clientKey := testClientPublicKey(0x31)
	tunnelIP := "10.80.10.2"
	key := "expired-profile-key-0001"
	profile := models.AccessKey{
		CustomerID: customer.ID, SubscriptionID: &subscription.ID, Name: "Expired WireGuard",
		Protocol: "wireguard", RegionCode: "SG", Status: models.ProfileActive,
		IdempotencyKey: &key, OutlineKeyID: "placeholder-expired-1", PublicKey: &clientKey,
		AssignedNodeID: &node.NodeKey,
	}
	if err := model.Create(client.Context(), &profile); err != nil {
		t.Fatal(err)
	}
	peer := models.VPNPeer{
		AccessKeyID: profile.ID, NodeID: node.ID, ClientPublicKey: &clientKey,
		AssignedTunnelIP: &tunnelIP, Status: models.PeerActive,
	}
	if err := model.Create(client.Context(), &peer); err != nil {
		t.Fatal(err)
	}
	node.Allocated = 1
	if err := model.Save(client.Context(), &node); err != nil {
		t.Fatal(err)
	}

	allowed, err := actions.HasActiveEntitlement(client.Context(), customer.ID, "wireguard", "SG", now)
	if err != nil {
		t.Fatal(err)
	}
	if allowed {
		t.Fatal("expired subscription must not provide an active entitlement")
	}
	client.ActingAs(&user).GetJSON("/dashboard/profiles/" + strconv.FormatInt(profile.ID, 10) + "/config").
		AssertNotFound()

	client.Command("subscriptions:expire").AssertSuccessful()

	subscription, err = model.Query[models.Subscription]().Find(client.Context(), subscription.ID)
	if err != nil {
		t.Fatal(err)
	}
	if subscription.Status != models.SubscriptionExpired {
		t.Fatalf("subscription status = %q, want expired", subscription.Status)
	}
	profile, err = model.Query[models.AccessKey]().Find(client.Context(), profile.ID)
	if err != nil {
		t.Fatal(err)
	}
	if profile.Status != models.ProfileRevoking {
		t.Fatalf("profile status = %q, want revoking", profile.Status)
	}
	peer, err = model.Query[models.VPNPeer]().Find(client.Context(), peer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if peer.Status != models.PeerRevoking {
		t.Fatalf("peer status = %q, want revoking", peer.Status)
	}
	commands, err := model.Query[models.ProvisioningCommand]().WhereEq("vpn_peer_id", peer.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(commands) != 1 || commands[0].Type != models.CommandPeerRemove {
		t.Fatalf("commands = %+v, want one peer.remove command", commands)
	}
	if len(queued.Pushed[jobs.DispatchProvisioningCommand]()) != 1 {
		t.Fatalf("expected one queued provisioning dispatch job")
	}
	if !containsStringValue(listAuditActions(t, client.Context()), "subscription.expired") {
		t.Fatalf("missing subscription.expired audit record")
	}
	sent.AssertSentTimes[mails.SubscriptionExpired](1)
}

func TestSubscriptionGracePeriodKeepsEntitlementUntilGraceEnds(t *testing.T) {
	client := workflowClient(t)
	user, customer := createCustomerUser(t, client)
	entitlements := wireGuardEntitlements("SG")
	now := client.Now()
	ended := now.Add(-24 * time.Hour)
	subscription := createSubscriptionWithWindow(t, client, customer.ID, entitlements, 3, 3, now.AddDate(0, -1, 0), &ended)

	allowed, err := actions.HasActiveEntitlement(client.Context(), customer.ID, "wireguard", "SG", now)
	if err != nil {
		t.Fatal(err)
	}
	if !allowed {
		t.Fatal("grace period should keep entitlement active")
	}
	queued := queuetest.New(client)
	client.Command("subscriptions:expire").AssertSuccessful()
	queued.AssertNothingPushed()
	subscription, err = model.Query[models.Subscription]().Find(client.Context(), subscription.ID)
	if err != nil {
		t.Fatal(err)
	}
	if subscription.Status != models.SubscriptionActive {
		t.Fatalf("subscription status = %q, want active during grace", subscription.Status)
	}
	_ = user
}

func TestNodeQueriesAreIndependentOfSessionAuth(t *testing.T) {
	client := workflowClient(t)
	// A signed machine callback must not require a browser session or CSRF token.
	postProviderWebhook(t, client, "kpay", testWebhookSecret, client.Now(), []byte(`{"event_id":"evt-machine","merchant_reference":"PAY-NONE","amount":1,"currency":"MMK","status":"paid"}`)).
		AssertNotFound()
}
