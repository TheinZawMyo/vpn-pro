package feature_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/services"
	"app/tests"
)

const (
	testWebhookSecret = "test-payment-webhook-secret"
	testNodeSecret    = "test-node-agent-secret"
)

var fixtureCounter atomic.Int64

func workflowEnv(overrides map[string]string) map[string]string {
	env := map[string]string{
		"PAYMENT_WEBHOOK_SECRET":           testWebhookSecret,
		"NODE_AGENT_SECRET":                testNodeSecret,
		"PROVISIONING_COMMAND_TTL_SECONDS": "300",
		"PROVISIONING_MAX_ATTEMPTS":        "3",
		"WEBHOOK_TOLERANCE_SECONDS":        "300",
		"QUEUE_CONNECTION":                 "sync",
		"CACHE_STORE":                      "memory",
		"MAIL_MAILER":                      "log",
	}
	for key, value := range overrides {
		env[key] = value
	}
	return env
}

func workflowClient(t *testing.T) *laraveltest.Client {
	t.Helper()
	return tests.New(t, laraveltest.Env(workflowEnv(nil)))
}

func workflowClientWith(t *testing.T, overrides map[string]string) *laraveltest.Client {
	t.Helper()
	return tests.New(t, laraveltest.Env(workflowEnv(overrides)))
}

func ptrString(value string) *string {
	return &value
}

func uniqueEmail(prefix string) string {
	n := fixtureCounter.Add(1)
	return fmt.Sprintf("%s-%d@example.com", prefix, n)
}

func createCustomerUser(t *testing.T, client *laraveltest.Client) (models.User, models.Customer) {
	t.Helper()
	ctx := client.Context()
	user := models.User{
		Name:     "Test Customer",
		Email:    uniqueEmail("customer"),
		Role:     models.RoleCustomer,
		Password: "not-used-in-tests",
	}
	if err := model.Create(ctx, &user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	customer := models.Customer{UserID: &user.ID, Name: user.Name, Email: user.Email}
	if err := model.Create(ctx, &customer); err != nil {
		t.Fatalf("create customer: %v", err)
	}
	return user, customer
}

func createAdminUser(t *testing.T, client *laraveltest.Client, role models.Role) models.User {
	t.Helper()
	user := models.User{
		Name:     "Test Admin",
		Email:    uniqueEmail("admin"),
		Role:     role,
		Password: "not-used-in-tests",
	}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatalf("create admin: %v", err)
	}
	return user
}

func wireGuardEntitlements(regions ...string) models.PlanEntitlements {
	if len(regions) == 0 {
		regions = []string{"SG"}
	}
	return models.PlanEntitlements{
		AllowedProtocols:   []string{"outline", "wireguard"},
		AllowedRegions:     regions,
		TrafficResetPeriod: "monthly",
		SupportTier:        "standard",
		ConcurrencyLimit:   2,
	}
}

func createPlan(t *testing.T, client *laraveltest.Client, period models.BillingPeriod, amount int64, entitlements models.PlanEntitlements) models.SubscriptionPlan {
	t.Helper()
	months, ok := period.DurationMonths()
	if !ok {
		t.Fatalf("invalid billing period %q", period)
	}
	plan := models.SubscriptionPlan{
		Name:            fmt.Sprintf("Plan %d", fixtureCounter.Add(1)),
		Description:     "Test plan",
		BillingPeriod:   period,
		DurationMonths:  months,
		MaxProfiles:     3,
		GracePeriodDays: 0,
		Entitlements:    db.JSON[models.PlanEntitlements]{V: entitlements},
		Amount:          amount,
		Currency:        "MMK",
		IsActive:        true,
		IsVisible:       true,
	}
	if err := model.Create(client.Context(), &plan); err != nil {
		t.Fatalf("create plan: %v", err)
	}
	return plan
}

func createActiveSubscription(t *testing.T, client *laraveltest.Client, customerID int64, entitlements models.PlanEntitlements, maxProfiles, graceDays int64) models.Subscription {
	t.Helper()
	now := client.Now()
	endsAt := now.AddDate(0, 1, 0)
	return createSubscriptionWithWindow(t, client, customerID, entitlements, maxProfiles, graceDays, now.Add(-time.Hour), &endsAt)
}

func createSubscriptionWithWindow(t *testing.T, client *laraveltest.Client, customerID int64, entitlements models.PlanEntitlements, maxProfiles, graceDays int64, startsAt time.Time, endsAt *time.Time) models.Subscription {
	t.Helper()
	subscription := models.Subscription{
		CustomerID:      customerID,
		Plan:            "Test term",
		BillingPeriod:   models.BillingMonthly,
		DurationMonths:  1,
		MaxProfiles:     maxProfiles,
		GracePeriodDays: graceDays,
		Entitlements:    db.JSON[models.PlanEntitlements]{V: entitlements},
		Amount:          5000,
		Currency:        "MMK",
		Status:          models.SubscriptionActive,
		StartsAt:        startsAt,
		EndsAt:          endsAt,
	}
	if err := model.Create(client.Context(), &subscription); err != nil {
		t.Fatalf("create subscription: %v", err)
	}
	return subscription
}

func testWireGuardServerKey() string {
	return base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x42}, 32))
}

func testClientPublicKey(seed byte) string {
	return base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{seed}, 32))
}

func createWireGuardNode(t *testing.T, client *laraveltest.Client, key, region string, capacity int64) models.VPNNode {
	t.Helper()
	serverKey := testWireGuardServerKey()
	cidr := "10.80.10.0/24"
	endpoint := "sg1.example.com"
	agentURL := "https://agent.example.com"
	node := models.VPNNode{
		NodeKey:             key,
		Name:                "WireGuard " + key,
		Protocol:            "wireguard",
		RegionCode:          region,
		Country:             "Singapore",
		City:                "Singapore",
		Endpoint:            endpoint,
		Status:              models.NodeHealthy,
		Capacity:            capacity,
		ListenPort:          51820,
		ServerPublicKey:     &serverKey,
		InterfaceName:       "wg0",
		TunnelCIDR:          &cidr,
		DNSServers:          "1.1.1.1",
		AllowedRoutes:       "0.0.0.0/0",
		PersistentKeepalive: 25,
		AgentURL:            &agentURL,
	}
	if err := model.Create(client.Context(), &node); err != nil {
		t.Fatalf("create node: %v", err)
	}
	return node
}

func createOutlineNode(t *testing.T, client *laraveltest.Client, key, region string, capacity int64) models.VPNNode {
	t.Helper()
	node := models.VPNNode{
		NodeKey:    key,
		Name:       "Outline " + key,
		Protocol:   "outline",
		RegionCode: region,
		Country:    "Singapore",
		Endpoint:   "outline.example.com",
		Status:     models.NodeHealthy,
		Capacity:   capacity,
	}
	if err := model.Create(client.Context(), &node); err != nil {
		t.Fatalf("create outline node: %v", err)
	}
	return node
}

type checkoutResult struct {
	PaymentID         int64  `json:"payment_id"`
	MerchantReference string `json:"merchant_reference"`
	Provider          string `json:"provider"`
	Amount            int64  `json:"amount"`
	Currency          string `json:"currency"`
	BillingPeriod     string `json:"billing_period"`
	Status            string `json:"status"`
}

func providerCheckout(t *testing.T, client *laraveltest.Client, user models.User, plan models.SubscriptionPlan, provider, key string) checkoutResult {
	t.Helper()
	response := client.ActingAs(&user).PostJSON("/payments/provider", map[string]any{
		"plan_id":         plan.ID,
		"provider":        provider,
		"billing_period":  string(plan.BillingPeriod),
		"idempotency_key": key,
		"amount":          plan.Amount - 1,
	})
	response.AssertCreated()
	return response.JSON[checkoutResult]()
}

type webhookPayload struct {
	EventID           string `json:"event_id"`
	EventType         string `json:"event_type"`
	MerchantReference string `json:"merchant_reference"`
	ProviderPaymentID string `json:"provider_payment_id"`
	Amount            int64  `json:"amount"`
	Currency          string `json:"currency"`
	Status            string `json:"status"`
	FailureReason     string `json:"failure_reason,omitempty"`
}

func signedWebhookBody(t *testing.T, payload webhookPayload) []byte {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("encode webhook payload: %v", err)
	}
	return body
}

func postProviderWebhook(t *testing.T, client *laraveltest.Client, provider, secret string, timestamp time.Time, body []byte) *webtest.Response {
	t.Helper()
	ts := strconv.FormatInt(timestamp.Unix(), 10)
	signature := services.SignWebhook(secret, ts, body)
	return client.
		WithHeader("Accept", "application/json").
		WithHeader("Content-Type", "application/json").
		WithHeader("X-Webhook-Timestamp", ts).
		WithHeader("X-Webhook-Signature", signature).
		PostBody("/api/webhooks/payments/"+provider, "application/json", body)
}

func postNodeRequest(t *testing.T, client *laraveltest.Client, nodeKey, method, path string, timestamp time.Time, body []byte) *webtest.Response {
	t.Helper()
	ts := strconv.FormatInt(timestamp.Unix(), 10)
	signature := services.SignNodeRequest(testNodeSecret, nodeKey, method, path, ts, body)
	return client.
		WithHeader("Accept", "application/json").
		WithHeader("Content-Type", "application/json").
		WithHeader("X-Node-Id", nodeKey).
		WithHeader("X-Node-Timestamp", ts).
		WithHeader("X-Node-Signature", signature).
		PostBody(path, "application/json", body)
}

func signedNodeRequestWithHeaders(t *testing.T, client *laraveltest.Client, nodeKey, method, path string, timestamp time.Time, body []byte, headers map[string]string) *webtest.Response {
	t.Helper()
	return signedNodeRequestWithSecret(t, client, nodeKey, testNodeSecret, method, path, timestamp, body, headers)
}

func signedNodeRequestWithSecret(t *testing.T, client *laraveltest.Client, nodeKey, secret, method, path string, timestamp time.Time, body []byte, headers map[string]string) *webtest.Response {
	t.Helper()
	c := client.WithHeader("Accept", "application/json").WithHeader("Content-Type", "application/json")
	for key, value := range headers {
		c = c.WithHeader(key, value)
	}
	ts := strconv.FormatInt(timestamp.Unix(), 10)
	signature := services.SignNodeRequest(secret, nodeKey, method, path, ts, body)
	c = c.WithHeader("X-Node-Id", nodeKey).WithHeader("X-Node-Timestamp", ts).WithHeader("X-Node-Signature", signature)
	switch method {
	case http.MethodGet:
		return c.Get(path)
	case http.MethodPost:
		return c.PostBody(path, "application/json", body)
	default:
		return c.PutBody(path, "application/json", body)
	}
}

func postJSONBody(t *testing.T, body map[string]any) []byte {
	t.Helper()
	encoded, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("encode request body: %v", err)
	}
	return encoded
}

func countRows(t *testing.T, ctx context.Context, table string, where string, args ...any) int64 {
	t.Helper()
	query := "select count(*) from " + table
	if strings.TrimSpace(where) != "" {
		query += " where " + where
	}
	count, err := db.SelectOne[int64](ctx, query, args...)
	if err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return count
}

func listAuditActions(t *testing.T, ctx context.Context) []string {
	t.Helper()
	actions, err := db.Select[string](ctx, "select action from audit_logs order by id")
	if err != nil {
		t.Fatalf("select audit actions: %v", err)
	}
	return actions
}

func containsStringValue(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
