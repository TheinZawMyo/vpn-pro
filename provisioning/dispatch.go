package provisioning

import (
	"context"
	"encoding/json/v2"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"time"

	"app/models"
	"app/services"
	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"
)

type commandPayload struct {
	ProfileID           int64    `json:"profile_id"`
	PeerID              int64    `json:"peer_id"`
	ClientPublicKey     string   `json:"client_public_key,omitempty"`
	AssignedTunnelIP    string   `json:"assigned_tunnel_ip,omitempty"`
	AllowedRoutes       []string `json:"allowed_routes,omitempty"`
	InterfaceName       string   `json:"interface_name,omitempty"`
	PersistentKeepalive int64    `json:"persistent_keepalive,omitempty"`
}

type agentCommandEnvelope struct {
	CommandID      string         `json:"command_id"`
	NodeID         string         `json:"node_id"`
	CommandType    string         `json:"command_type"`
	SchemaVersion  int            `json:"schema_version"`
	IssuedAt       string         `json:"issued_at"`
	ExpiresAt      string         `json:"expires_at"`
	IdempotencyKey string         `json:"idempotency_key"`
	Payload        commandPayload `json:"payload"`
}

// DispatchCommand sends one pending provisioning command to the node agent.
// It never logs or stores key material or the raw signed request, and a
// failed delivery leaves the command pending for safe reconciliation.
func DispatchCommand(ctx context.Context, commandID string) error {
	lock := cache.Lock("provisioning:dispatch:"+commandID, 30*time.Second)
	acquired, err := lock.Acquire(ctx)
	if err != nil {
		return err
	}
	if !acquired {
		return nil
	}
	defer func() { _, _ = lock.Release(ctx) }()

	commands, err := model.Query[models.ProvisioningCommand]().WhereEq("command_id", commandID).Limit(1).Get(ctx)
	if err != nil {
		return err
	}
	if len(commands) == 0 {
		return ErrCommandNotFound
	}
	command := &commands[0]
	if command.State == models.CommandApplied || command.State == models.CommandCancelled || command.State == models.CommandFailed {
		return nil
	}
	now := date.Now(ctx)
	if !now.Before(command.ExpiresAt) {
		recordAttempt(ctx, command, "expired", nil, "command_expired", "Provisioning command expired before delivery")
		command.AttemptCount++
		command.State = models.CommandFailed
		command.LastErrorCode = strPtr("command_expired")
		command.LastError = strPtr("Provisioning command expired before delivery")
		command.CompletedAt = &now
		return model.Save(ctx, command)
	}
	svc := services.From(ctx)
	maxAttempts := 5
	if svc != nil && svc.ProvisioningMaxAttempts > 0 {
		maxAttempts = svc.ProvisioningMaxAttempts
	}
	if command.AttemptCount >= int64(maxAttempts) {
		recordAttempt(ctx, command, "attempt_limit", nil, "attempt_limit_reached", "Provisioning attempt limit reached")
		command.State = models.CommandFailed
		command.LastErrorCode = strPtr("attempt_limit_reached")
		command.LastError = strPtr("Provisioning attempt limit reached")
		command.CompletedAt = &now
		if err := model.Save(ctx, command); err != nil {
			return err
		}
		return nil
	}
	peer, err := model.Query[models.VPNPeer]().Find(ctx, command.VPNPeerID)
	if err != nil {
		return err
	}
	profile, err := model.Query[models.AccessKey]().Find(ctx, command.AccessKeyID)
	if err != nil {
		return err
	}
	node, err := model.Query[models.VPNNode]().Find(ctx, command.NodeID)
	if err != nil {
		return err
	}
	if command.Type == models.CommandPeerAdd || command.Type == models.CommandPeerUpdate {
		if peer.Status == models.PeerRemoved || peer.Status == models.PeerFailed || profile.Status == models.ProfileRevoked || profile.Status == models.ProfileFailed {
			return cancelCommand(ctx, command, now, "peer_no_longer_eligible", "Peer reservation was released before dispatch")
		}
	}
	if command.Type == models.CommandPeerRemove || command.Type == models.CommandPeerRevoke || command.Type == models.CommandPeerBlock {
		if peer.Status == models.PeerRemoved || profile.Status == models.ProfileRevoked {
			return cancelCommand(ctx, command, now, "already_removed", "Peer was already removed before dispatch")
		}
	}
	if node.AgentURL == nil || strings.TrimSpace(*node.AgentURL) == "" {
		recordAttempt(ctx, command, "error", nil, "agent_unconfigured", "Node agent URL is not configured")
		command.AttemptCount++
		command.LastErrorCode = strPtr("agent_unconfigured")
		command.LastError = strPtr("Node agent URL is not configured")
		return model.Save(ctx, command)
	}
	if svc == nil || strings.TrimSpace(svc.NodeAgentSecret) == "" {
		recordAttempt(ctx, command, "error", nil, "signing_secret_missing", "Node signing secret is not configured")
		command.AttemptCount++
		command.LastErrorCode = strPtr("signing_secret_missing")
		command.LastError = strPtr("Node signing secret is not configured")
		return model.Save(ctx, command)
	}

	payload := commandPayload{
		ProfileID:           profile.ID,
		PeerID:              peer.ID,
		AllowedRoutes:       splitList(node.AllowedRoutes),
		InterfaceName:       node.InterfaceName,
		PersistentKeepalive: node.PersistentKeepalive,
	}
	if peer.ClientPublicKey != nil {
		payload.ClientPublicKey = *peer.ClientPublicKey
	}
	if peer.AssignedTunnelIP != nil {
		payload.AssignedTunnelIP = *peer.AssignedTunnelIP
	}
	envelope := agentCommandEnvelope{
		CommandID:      command.CommandID,
		NodeID:         node.NodeKey,
		CommandType:    command.Type,
		SchemaVersion:  1,
		IssuedAt:       now.UTC().Format(time.RFC3339),
		ExpiresAt:      command.ExpiresAt.UTC().Format(time.RFC3339),
		IdempotencyKey: command.IdempotencyKey,
		Payload:        payload,
	}
	body, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	base, err := url.Parse(strings.TrimSpace(*node.AgentURL))
	if err != nil || base.Scheme == "" || base.Host == "" {
		recordAttempt(ctx, command, "error", nil, "agent_url_invalid", "Node agent URL is invalid")
		command.AttemptCount++
		command.LastErrorCode = strPtr("agent_url_invalid")
		command.LastError = strPtr("Node agent URL is invalid")
		return model.Save(ctx, command)
	}
	base.Path = strings.TrimRight(base.Path, "/") + "/commands"
	target := base.String()
	timestamp := strconv.FormatInt(now.Unix(), 10)
	signature := services.SignNodeRequest(svc.NodeAgentSecret, node.NodeKey, "POST", base.Path, timestamp, body)
	headers := map[string]string{
		"Accept":            "application/json",
		"Content-Type":      "application/json",
		"X-Node-Id":         node.NodeKey,
		"X-Node-Timestamp":  timestamp,
		"X-Node-Signature":  signature,
		"X-Command-Id":      command.CommandID,
		"Idempotency-Key":   command.IdempotencyKey,
		"X-Command-Type":    command.Type,
		"X-Command-Expires": command.ExpiresAt.UTC().Format(time.RFC3339),
		"X-Schema-Version":  "1",
	}
	res, err := httpclient.Timeout(10*time.Second).Headers(headers).Body(body, "application/json").Post(ctx, target)
	if err != nil {
		slog.WarnContext(ctx, "provisioning command delivery failed", "command_id", command.CommandID, "node_key", node.NodeKey, "error", err)
		recordAttempt(ctx, command, "error", nil, "delivery_failed", "Could not reach node agent")
		command.AttemptCount++
		command.DispatchedAt = &now
		command.LastErrorCode = strPtr("delivery_failed")
		command.LastError = strPtr("Could not reach node agent")
		return model.Save(ctx, command)
	}
	status := int64(res.Status)
	command.AttemptCount++
	command.DispatchedAt = &now
	if res.Successful() {
		command.State = models.CommandAwaitingResult
		command.LastErrorCode = nil
		command.LastError = nil
		if err := model.Save(ctx, command); err != nil {
			return err
		}
		recordAttempt(ctx, command, "sent", &status, "", "")
		_ = RecordProfileEvent(ctx, profile.ID, nil, "provisioning.command_sent", profile.Status, profile.Status, "Signed provisioning command delivered to node agent")
		return nil
	}
	recordAttempt(ctx, command, "http_error", &status, "agent_http_"+strconv.Itoa(res.Status), "Node agent rejected the command")
	command.LastErrorCode = strPtr("agent_http_" + strconv.Itoa(res.Status))
	command.LastError = strPtr("Node agent rejected the command")
	if err := model.Save(ctx, command); err != nil {
		return err
	}
	_ = RecordProfileEvent(ctx, profile.ID, nil, "provisioning.command_failed", profile.Status, profile.Status, "Node agent rejected provisioning command")
	return nil
}

func cancelCommand(ctx context.Context, command *models.ProvisioningCommand, now time.Time, code, message string) error {
	recordAttempt(ctx, command, "cancelled", nil, code, message)
	command.State = models.CommandCancelled
	command.LastErrorCode = strPtr(code)
	command.LastError = strPtr(message)
	command.CompletedAt = &now
	if err := model.Save(ctx, command); err != nil {
		return err
	}
	_ = RecordProfileEvent(ctx, command.AccessKeyID, nil, "provisioning.command_cancelled", "", "", message)
	return nil
}

func recordAttempt(ctx context.Context, command *models.ProvisioningCommand, outcome string, status *int64, code, message string) {
	attempt := models.ProvisioningAttempt{
		ProvisioningCommandID: command.ID,
		AttemptNumber:         command.AttemptCount + 1,
		Outcome:               outcome,
		HTTPStatus:            status,
		ErrorCode:             strPtr(code),
		ErrorMessage:          strPtr(message),
		CreatedAt:             date.Now(ctx),
	}
	_ = model.Create(ctx, &attempt)
}

func splitList(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if value := strings.TrimSpace(part); value != "" {
			out = append(out, value)
		}
	}
	if len(out) == 0 {
		return []string{"0.0.0.0/0"}
	}
	return out
}

func strPtr(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}
