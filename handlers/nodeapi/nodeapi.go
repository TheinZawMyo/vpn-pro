package nodeapi

import (
	"encoding/json/v2"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"app/models"
	"app/provisioning"
	"app/services"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

const maxNodeBody = 64 << 10

// Heartbeat accepts an authenticated node agent heartbeat. Machine routes are
// mounted on the API router without customer session or CSRF middleware.
func Heartbeat(r *web.Request) *web.Response {
	node, raw, failed := authenticate(r)
	if failed != nil {
		return failed
	}
	var input struct {
		NodeID           string `json:"node_id"`
		AgentVersion     string `json:"agent_version"`
		Status           string `json:"status"`
		InterfaceHealthy *bool  `json:"interface_healthy"`
		PeerCount        *int64 `json:"peer_count"`
		Capacity         *int64 `json:"capacity"`
		LatencyMS        *int64 `json:"latency_ms"`
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &input); err != nil {
			return jsonError(http.StatusBadRequest, "The heartbeat body must be valid JSON.")
		}
	}
	if input.NodeID != "" && input.NodeID != node.NodeKey {
		return jsonError(http.StatusForbidden, "Node identity does not match the signed request.")
	}
	now := date.Now(r)
	node.LastHeartbeatAt = &now
	if input.LatencyMS != nil && *input.LatencyMS >= 0 {
		node.LatencyMS = input.LatencyMS
		node.LatencyCheckedAt = &now
	}
	if node.Status != models.NodeDraining && node.Status != models.NodeMaintenance {
		switch strings.ToLower(strings.TrimSpace(input.Status)) {
		case models.NodeHealthy:
			node.Status = models.NodeHealthy
		case models.NodeDegraded:
			node.Status = models.NodeDegraded
		case models.NodeOffline:
			node.Status = models.NodeOffline
		default:
			if input.InterfaceHealthy != nil && !*input.InterfaceHealthy {
				node.Status = models.NodeDegraded
			}
		}
	}
	if err := model.Save(r, &node); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"status":  "ok",
		"node_id": node.NodeKey,
	}).WithHeader("Cache-Control", "no-store")
}

// CommandResult accepts the node agent's result for one signed command.
func CommandResult(r *web.Request) *web.Response {
	node, raw, failed := authenticate(r)
	if failed != nil {
		return failed
	}
	commandID := strings.TrimSpace(r.PathValue("command_id"))
	if commandID == "" {
		return jsonError(http.StatusBadRequest, "Command ID is required.")
	}
	var input provisioning.CommandResultInput
	if len(raw) == 0 {
		return jsonError(http.StatusBadRequest, "The result body is required.")
	}
	if err := json.Unmarshal(raw, &input); err != nil {
		return jsonError(http.StatusBadRequest, "The result body must be valid JSON.")
	}
	command, duplicate, err := provisioning.ApplyResult(r, &node, commandID, input)
	if err != nil {
		switch {
		case errors.Is(err, provisioning.ErrCommandNotFound):
			return jsonError(http.StatusNotFound, "Provisioning command not found.")
		case errors.Is(err, provisioning.ErrCommandScope):
			return jsonError(http.StatusForbidden, "Command is not scoped to this node.")
		case errors.Is(err, provisioning.ErrCommandExpired):
			return jsonError(http.StatusGone, "Provisioning command has expired.")
		case errors.Is(err, provisioning.ErrResultState):
			return jsonError(http.StatusConflict, "Command cannot accept this result.")
		default:
			return web.Fail(err)
		}
	}
	return web.JSON(map[string]any{
		"status":        "ok",
		"command_id":    command.CommandID,
		"command_state": command.State,
		"duplicate":     duplicate,
	}).WithHeader("Cache-Control", "no-store")
}

// DesiredState returns the peers the authenticated node should have installed.
func DesiredState(r *web.Request) *web.Response {
	node, _, failed := authenticate(r)
	if failed != nil {
		return failed
	}
	requested := strings.TrimSpace(r.PathValue("node_id"))
	if requested != node.NodeKey && requested != strconv.FormatInt(node.ID, 10) {
		return jsonError(http.StatusForbidden, "Desired state is scoped to the authenticated node.")
	}
	peers, err := provisioning.DesiredPeers(r, &node)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"node_id":           node.NodeKey,
		"interface_name":    node.InterfaceName,
		"listen_port":       node.ListenPort,
		"server_public_key": node.ServerPublicKey,
		"peers":             peers,
		"schema_version":    1,
	}).WithHeader("Cache-Control", "no-store")
}

func authenticate(r *web.Request) (models.VPNNode, []byte, *web.Response) {
	raw, err := r.PeekBody(maxNodeBody)
	if err != nil {
		return models.VPNNode{}, nil, jsonError(http.StatusBadRequest, "Could not read node request.")
	}
	nodeKey := strings.TrimSpace(firstNonEmpty(r.Header.Get("X-Node-Id"), r.Header.Get("X-Node-Key")))
	timestamp := strings.TrimSpace(r.Header.Get("X-Node-Timestamp"))
	signature := strings.TrimSpace(firstNonEmpty(r.Header.Get("X-Node-Signature"), r.Header.Get("X-Signature")))
	if nodeKey == "" || timestamp == "" || signature == "" {
		return models.VPNNode{}, nil, jsonError(http.StatusUnauthorized, "Signed node authentication is required.")
	}
	svc := services.From(r)
	if svc == nil || strings.TrimSpace(svc.NodeAgentSecret) == "" {
		return models.VPNNode{}, nil, jsonError(http.StatusServiceUnavailable, "Node authentication is not configured.")
	}
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return models.VPNNode{}, nil, jsonError(http.StatusUnauthorized, "Invalid node request timestamp.")
	}
	tolerance := svc.WebhookTolerance
	if tolerance <= 0 {
		tolerance = 5 * time.Minute
	}
	now := date.Now(r)
	skew := now.Sub(time.Unix(seconds, 0))
	if skew < 0 {
		skew = -skew
	}
	if skew > tolerance {
		return models.VPNNode{}, nil, jsonError(http.StatusUnauthorized, "Stale node request timestamp.")
	}
	nodes, err := model.Query[models.VPNNode]().WhereEq("node_key", nodeKey).Limit(1).Get(r)
	if err != nil {
		return models.VPNNode{}, nil, web.Fail(err)
	}
	if len(nodes) == 0 {
		return models.VPNNode{}, nil, jsonError(http.StatusUnauthorized, "Unknown node identity.")
	}
	if !services.VerifyNodeRequestSignature(svc.NodeAgentSecret, nodeKey, r.Method, r.URL.Path, timestamp, raw, signature) {
		return models.VPNNode{}, nil, jsonError(http.StatusUnauthorized, "Invalid node request signature.")
	}
	return nodes[0], raw, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func jsonError(status int, message string) *web.Response {
	return web.JSON(map[string]string{"message": message}).WithStatus(status).WithHeader("Cache-Control", "no-store")
}
