package services

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

// Services holds application configuration read from the environment at boot.
// Secrets stay in the environment or a secret manager rather than in database
// rows or serialized responses.
type Services struct {
	env *config.Env

	PaymentWebhookSecret    string
	NodeAgentSecret         string
	ProvisioningCommandTTL  time.Duration
	ProvisioningMaxAttempts int
	WebhookTolerance        time.Duration
}

func New(env *config.Env, _ *laravel.App) Services {
	return Services{
		env:                     env,
		PaymentWebhookSecret:    firstEnv(env, "PAYMENT_WEBHOOK_SECRET", "PAYMENT_PROVIDER_SECRET", "PAYMENT_SECRET"),
		NodeAgentSecret:         firstEnv(env, "NODE_AGENT_SECRET", "WIREGUARD_NODE_SECRET", "NODE_SHARED_SECRET"),
		ProvisioningCommandTTL:  time.Duration(env.Int("PROVISIONING_COMMAND_TTL_SECONDS", 300)) * time.Second,
		ProvisioningMaxAttempts: env.Int("PROVISIONING_MAX_ATTEMPTS", 5),
		WebhookTolerance:        time.Duration(env.Int("WEBHOOK_TOLERANCE_SECONDS", 300)) * time.Second,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

func firstEnv(env *config.Env, names ...string) string {
	if env == nil {
		return ""
	}
	for _, name := range names {
		if value := strings.TrimSpace(env.String(name)); value != "" {
			return value
		}
	}
	return ""
}

// PaymentSecret returns the secret configured for a payment provider. A
// provider-specific variable takes precedence over the shared webhook secret.
func (s *Services) PaymentSecret(provider string) string {
	if s == nil {
		return ""
	}
	slug := strings.ToUpper(strings.NewReplacer("-", "_", ".", "_", " ", "_").Replace(strings.TrimSpace(provider)))
	if s.env != nil && slug != "" {
		if value := strings.TrimSpace(s.env.String("PAYMENT_PROVIDER_" + slug + "_SECRET")); value != "" {
			return value
		}
	}
	return s.PaymentWebhookSecret
}

// SignWebhook signs a webhook payload with the provider secret. The timestamp
// is part of the signed value so stale deliveries can be rejected.
func SignWebhook(secret, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyWebhookSignature checks a provider signature. It accepts the canonical
// timestamp.body signature and the raw-body form used by providers whose
// signature covers only the payload.
func VerifyWebhookSignature(secret, timestamp string, body []byte, signature string) bool {
	signature = normalizeSignature(signature)
	if secret == "" || signature == "" {
		return false
	}
	candidates := []string{}
	if timestamp != "" {
		candidates = append(candidates, SignWebhook(secret, timestamp, body))
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	candidates = append(candidates, hex.EncodeToString(mac.Sum(nil)))
	for _, expected := range candidates {
		if hmac.Equal([]byte(strings.ToLower(signature)), []byte(expected)) {
			return true
		}
	}
	return false
}

func normalizeSignature(value string) string {
	value = strings.TrimSpace(value)
	if comma := strings.IndexByte(value, ','); comma >= 0 {
		// Some providers send a list of signatures; use the first.
		value = strings.TrimSpace(value[:comma])
	}
	if prefix, rest, ok := strings.Cut(value, "="); ok {
		switch strings.ToLower(strings.TrimSpace(prefix)) {
		case "sha256", "hmac-sha256", "v1":
			value = strings.TrimSpace(rest)
		}
	}
	if decoded, err := base64.StdEncoding.DecodeString(value); err == nil && len(decoded) == sha256.Size {
		return hex.EncodeToString(decoded)
	}
	return strings.TrimPrefix(strings.ToLower(value), "0x")
}

// SignNodeRequest signs a node agent request over the node identity, method,
// path, timestamp, and body. Including the node identity ties a signature to
// one node so it cannot be replayed as another node.
func SignNodeRequest(secret, nodeKey, method, path, timestamp string, body []byte) string {
	sum := sha256.Sum256(body)
	canonical := strings.Join([]string{
		strings.TrimSpace(nodeKey),
		strings.ToUpper(strings.TrimSpace(method)),
		path,
		strings.TrimSpace(timestamp),
		hex.EncodeToString(sum[:]),
	}, "\n")
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(canonical))
	return hex.EncodeToString(mac.Sum(nil))
}

func VerifyNodeRequestSignature(secret, nodeKey, method, path, timestamp string, body []byte, signature string) bool {
	if secret == "" {
		return false
	}
	expected := SignNodeRequest(secret, nodeKey, method, path, timestamp, body)
	signature = normalizeSignature(signature)
	if signature == "" {
		return false
	}
	return hmac.Equal([]byte(signature), []byte(expected))
}
