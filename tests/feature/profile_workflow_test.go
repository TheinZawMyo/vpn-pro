package feature_test

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/schema"
	"go.laravel.com/webtest"

	"app/jobs"
	"app/mails"
	"app/models"
	"app/services"
)

type profileCreateResult struct {
	ProfileID int64
	Status    int
	Body      string
}

func postProfile(t *testing.T, client *laraveltest.Client, user models.User, name, region, publicKey, idempotencyKey string, extra map[string]any) *webtest.Response {
	t.Helper()
	body := map[string]any{
		"name":            name,
		"protocol":        "wireguard",
		"region_code":     region,
		"public_key":      publicKey,
		"idempotency_key": idempotencyKey,
	}
	for key, value := range extra {
		body[key] = value
	}
	return client.ActingAs(&user).WithoutRedirects().PostJSON("/dashboard/profiles", body)
}

func findProfile(t *testing.T, ctx context.Context, customerID int64) models.AccessKey {
	t.Helper()
	profiles, err := model.Query[models.AccessKey]().WhereEq("customer_id", customerID).OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(profiles) == 0 {
		t.Fatal("profile not found")
	}
	return profiles[len(profiles)-1]
}

func profilesForCustomer(t *testing.T, ctx context.Context, customerID int64) []models.AccessKey {
	t.Helper()
	profiles, err := model.Query[models.AccessKey]().WhereEq("customer_id", customerID).OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return profiles
}

func peerForProfile(t *testing.T, ctx context.Context, profileID int64) models.VPNPeer {
	t.Helper()
	peers, err := model.Query[models.VPNPeer]().WhereEq("access_key_id", profileID).OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(peers) == 0 {
		t.Fatalf("peer for profile %d not found", profileID)
	}
	return peers[len(peers)-1]
}

func commandsForPeer(t *testing.T, ctx context.Context, peerID int64) []models.ProvisioningCommand {
	t.Helper()
	commands, err := model.Query[models.ProvisioningCommand]().WhereEq("vpn_peer_id", peerID).OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return commands
}

func commandResultBody(commandID, nodeKey, status, message string) []byte {
	payload := map[string]any{
		"command_id": commandID,
		"node_id":    nodeKey,
		"status":     status,
		"message":    message,
	}
	encoded, _ := json.Marshal(payload)
	return encoded
}

func sendCommandResult(t *testing.T, client *laraveltest.Client, nodeKey, commandID, status, message string, timestamp time.Time) *webtest.Response {
	t.Helper()
	body := commandResultBody(commandID, nodeKey, status, message)
	path := "/api/node/v1/commands/" + commandID + "/result"
	return signedNodeRequestWithHeaders(t, client, nodeKey, http.MethodPost, path, timestamp, body, nil)
}

type dispatchedCommandEnvelope struct {
	CommandID      string `json:"command_id"`
	NodeID         string `json:"node_id"`
	CommandType    string `json:"command_type"`
	SchemaVersion  int    `json:"schema_version"`
	IdempotencyKey string `json:"idempotency_key"`
	Payload        struct {
		ProfileID           int64    `json:"profile_id"`
		PeerID              int64    `json:"peer_id"`
		ClientPublicKey     string   `json:"client_public_key"`
		AssignedTunnelIP    string   `json:"assigned_tunnel_ip"`
		AllowedRoutes       []string `json:"allowed_routes"`
		InterfaceName       string   `json:"interface_name"`
		PersistentKeepalive int64    `json:"persistent_keepalive"`
	} `json:"payload"`
}

func TestWireGuardProfileProvisioningEndToEnd(t *testing.T) {
	client := workflowClient(t)
	sent := mailtest.New(client)
	agent := httpclienttest.New(client).Respond("agent.example.com/commands", httpclienttest.JSON(map[string]any{"status": "accepted"}))

	user, customer := createCustomerUser(t, client)
	plan := createPlan(t, client, models.BillingMonthly, 5000, wireGuardEntitlements("SG"))
	_ = plan
	createActiveSubscription(t, client, customer.ID, wireGuardEntitlements("SG"), 3, 0)
	node := createWireGuardNode(t, client, "sg-wg-1", "SG", 5)

	clientKey := testClientPublicKey(0x51)
	privateKey := "SUPER-SECRET-CLIENT-PRIVATE-KEY-DO-NOT-PERSIST"
	response := postProfile(t, client, user, "Work Laptop", "SG", clientKey, "profile-create-key-0001", map[string]any{"private_key": privateKey})
	response.AssertRedirect("/dashboard")

	profile := findProfile(t, client.Context(), customer.ID)
	if profile.Status != models.ProfilePending || profile.Protocol != "wireguard" || profile.RegionCode != "SG" {
		t.Fatalf("profile after creation = %+v", profile)
	}
	if profile.PublicKey == nil || *profile.PublicKey != clientKey {
		t.Fatalf("stored public key = %v, want %q", profile.PublicKey, clientKey)
	}
	if profile.AssignedNodeID == nil || *profile.AssignedNodeID != node.NodeKey {
		t.Fatalf("assigned node = %v, want %q", profile.AssignedNodeID, node.NodeKey)
	}
	peer := peerForProfile(t, client.Context(), profile.ID)
	if peer.Status != models.PeerReserved || peer.AssignedTunnelIP == nil || *peer.AssignedTunnelIP != "10.80.10.2" {
		t.Fatalf("reserved peer = %+v", peer)
	}
	node, err := model.Query[models.VPNNode]().Find(client.Context(), node.ID)
	if err != nil {
		t.Fatal(err)
	}
	if node.Allocated != 1 {
		t.Fatalf("node allocated = %d, want 1", node.Allocated)
	}
	commands := commandsForPeer(t, client.Context(), peer.ID)
	if len(commands) != 1 {
		t.Fatalf("commands = %+v, want one", commands)
	}
	command := commands[0]
	if command.Type != models.CommandPeerAdd || command.State != models.CommandAwaitingResult || command.AttemptCount != 1 {
		t.Fatalf("command after signed dispatch = %+v", command)
	}
	if command.IdempotencyKey != fmt.Sprintf("peer.add:profile:%d", profile.ID) {
		t.Fatalf("idempotency key = %q", command.IdempotencyKey)
	}

	if len(agent.Sent()) != 1 {
		t.Fatalf("agent requests = %d, want 1", len(agent.Sent()))
	}
	req := agent.Sent()[0]
	if req.Method != http.MethodPost || req.URL != "https://agent.example.com/commands" {
		t.Fatalf("agent request = %s %s", req.Method, req.URL)
	}
	if !req.HasHeader("X-Command-Id", command.CommandID) || !req.HasHeader("Idempotency-Key", command.IdempotencyKey) {
		t.Fatalf("agent request missing command headers: %v", req.Header)
	}
	if !req.HasHeader("X-Node-Id", node.NodeKey) {
		t.Fatalf("agent request node id header = %v", req.Header.Get("X-Node-Id"))
	}
	timestamp := req.Header.Get("X-Node-Timestamp")
	signature := req.Header.Get("X-Node-Signature")
	if !services.VerifyNodeRequestSignature(testNodeSecret, node.NodeKey, "POST", "/commands", timestamp, req.Body, signature) {
		t.Fatalf("outbound command signature did not verify; timestamp=%q signature=%q", timestamp, signature)
	}
	var envelope dispatchedCommandEnvelope
	if err := json.Unmarshal(req.Body, &envelope); err != nil {
		t.Fatalf("decode dispatched command: %v", err)
	}
	if envelope.CommandID != command.CommandID || envelope.IdempotencyKey != command.IdempotencyKey || envelope.CommandType != models.CommandPeerAdd {
		t.Fatalf("dispatched envelope = %+v", envelope)
	}
	if envelope.Payload.ClientPublicKey != clientKey || envelope.Payload.AssignedTunnelIP != "10.80.10.2" || envelope.Payload.InterfaceName != "wg0" || envelope.Payload.PersistentKeepalive != 25 {
		t.Fatalf("dispatched payload = %+v", envelope.Payload)
	}
	if strings.Contains(string(req.Body), privateKey) || strings.Contains(string(req.Body), testNodeSecret) {
		t.Fatalf("outbound command leaked secret material: %s", req.Body)
	}

	// The profile is not configurable until the node agent confirms the peer.
	client.ActingAs(&user).WithoutRedirects().GetJSON("/dashboard/profiles/" + strconv.FormatInt(profile.ID, 10) + "/config").AssertNotFound()

	// Replaying the same job/command ID is idempotent: the same command is
	// re-sent with the same idempotency key and no new peer or command appears.
	if err := (jobs.DispatchProvisioningCommand{CommandID: command.CommandID}).Handle(client.Context()); err != nil {
		t.Fatalf("repeat dispatch: %v", err)
	}
	if len(agent.Sent()) != 2 {
		t.Fatalf("expected a replayed delivery, got %d requests", len(agent.Sent()))
	}
	replayed := agent.Sent()[1]
	if !replayed.HasHeader("X-Command-Id", command.CommandID) || !replayed.HasHeader("Idempotency-Key", command.IdempotencyKey) {
		t.Fatalf("replayed dispatch changed command identity: %v", replayed.Header)
	}
	if countRows(t, client.Context(), "provisioning_commands", "vpn_peer_id = ?", peer.ID) != 1 {
		t.Fatal("replaying dispatch created another command")
	}
	if countRows(t, client.Context(), "vpn_peers", "access_key_id = ?", profile.ID) != 1 {
		t.Fatal("replaying dispatch created another peer")
	}

	// The node agent confirms the peer with a signed, scoped result.
	applied := sendCommandResult(t, client, node.NodeKey, command.CommandID, "applied", "wireguard peer installed", client.Now())
	applied.AssertOK().
		AssertHeader("Cache-Control", "no-store").
		AssertJSONPath("duplicate", false).
		AssertJSONPath("command_state", models.CommandApplied)

	profile, err = model.Query[models.AccessKey]().Find(client.Context(), profile.ID)
	if err != nil {
		t.Fatal(err)
	}
	if profile.Status != models.ProfileActive || profile.ProvisionedAt == nil {
		t.Fatalf("profile after applied result = %+v", profile)
	}
	peer, err = model.Query[models.VPNPeer]().Find(client.Context(), peer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if peer.Status != models.PeerActive || peer.ActivatedAt == nil || peer.AssignedTunnelIP == nil || *peer.AssignedTunnelIP != "10.80.10.2" {
		t.Fatalf("peer after applied result = %+v", peer)
	}
	command, err = model.Query[models.ProvisioningCommand]().Find(client.Context(), command.ID)
	if err != nil {
		t.Fatal(err)
	}
	if command.State != models.CommandApplied || command.CompletedAt == nil {
		t.Fatalf("command after applied result = %+v", command)
	}
	sent.AssertSentTimes[mails.ProfileProvisioned](1)
	sent.AssertSent(func(m mails.ProfileProvisioned, email *mail.Email) bool {
		return m.ProfileName == "Work Laptop" && m.RegionCode == "SG" && email.HasTo(customer.Email)
	})
	eventCount := countRows(t, client.Context(), "profile_events", "access_key_id = ?", profile.ID)
	auditActions := listAuditActions(t, client.Context())
	if !containsStringValue(auditActions, "profile.provisioned") {
		t.Fatalf("audit actions %v missing profile.provisioned", auditActions)
	}
	var eventActions []string
	events, err := model.Query[models.ProfileEvent]().WhereEq("access_key_id", profile.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range events {
		eventActions = append(eventActions, event.Action)
	}
	for _, want := range []string{"profile.requested", "profile.provisioning_queued", "provisioning.command_sent", "profile.provisioned", "provisioning.command_applied"} {
		if !containsStringValue(eventActions, want) {
			t.Fatalf("profile events %v missing %s", eventActions, want)
		}
	}

	// Duplicate result is acknowledged idempotently without duplicate transitions.
	sendCommandResult(t, client, node.NodeKey, command.CommandID, "applied", "wireguard peer installed", client.Now()).
		AssertOK().
		AssertJSONPath("duplicate", true)
	if got := countRows(t, client.Context(), "profile_events", "access_key_id = ?", profile.ID); got != eventCount {
		t.Fatalf("duplicate result added profile events: %d -> %d", eventCount, got)
	}
	sent.AssertSentTimes[mails.ProfileProvisioned](1)

	// Config payload is available only after provisioning and is never cached.
	config := client.ActingAs(&user).GetJSON("/dashboard/profiles/" + strconv.FormatInt(profile.ID, 10) + "/config")
	config.AssertOK().
		AssertHeader("Cache-Control", "no-store, private").
		AssertHeader("Pragma", "no-cache").
		AssertHeader("Referrer-Policy", "no-referrer").
		AssertHeader("X-Content-Type-Options", "nosniff").
		AssertJSONPath("protocol", "wireguard").
		AssertJSONPath("profile_id", profile.ID).
		AssertJSONPath("profile_name", "Work Laptop").
		AssertJSONPath("interface_name", "wg0").
		AssertJSONPath("address", "10.80.10.2/32").
		AssertJSONPath("client_public_key", clientKey).
		AssertJSONPath("peer.public_key", testWireGuardServerKey()).
		AssertJSONPath("peer.endpoint", "sg1.example.com:51820").
		AssertJSONPath("peer.persistent_keepalive", 25)
	if strings.Contains(config.Body, privateKey) {
		t.Fatalf("config response leaked client private key: %s", config.Body)
	}
	profiles, err := model.Query[models.AccessKey]().WhereEq("id", profile.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if profiles[0].LastConfigRetrievedAt == nil {
		t.Fatal("expected config access timestamp to be recorded")
	}
}

func TestProfileCreationEnforcesEntitlementsRegionsAndOwnership(t *testing.T) {
	client := workflowClient(t)
	httpclienttest.New(client).Respond("agent.example.com/commands", httpclienttest.JSON(map[string]any{"status": "accepted"}))

	user, customer := createCustomerUser(t, client)
	clientKey := testClientPublicKey(0x61)

	// No active subscription.
	postProfile(t, client, user, "No plan", "SG", clientKey, "profile-no-plan-0001", nil).
		AssertUnprocessable().
		AssertInvalid("subscription")

	// Expired subscription only.
	now := client.Now()
	ended := now.Add(-time.Hour)
	createSubscriptionWithWindow(t, client, customer.ID, wireGuardEntitlements("SG"), 3, 0, now.AddDate(0, -1, 0), &ended)
	postProfile(t, client, user, "Expired plan", "SG", clientKey, "profile-expired-plan-0001", nil).
		AssertUnprocessable().
		AssertInvalid("subscription")

	// Active subscription without WireGuard or the requested region.
	createActiveSubscription(t, client, customer.ID, models.PlanEntitlements{
		AllowedProtocols: []string{"outline"},
		AllowedRegions:   []string{"JP"},
	}, 3, 0)
	postProfile(t, client, user, "Wrong protocol", "JP", clientKey, "profile-wrong-proto-0001", nil).
		AssertUnprocessable().
		AssertInvalid("protocol")

	// Active subscription with WireGuard in JP only.
	createActiveSubscription(t, client, customer.ID, wireGuardEntitlements("JP"), 3, 0)
	postProfile(t, client, user, "Wrong region", "SG", clientKey, "profile-wrong-region-0001", nil).
		AssertUnprocessable().
		AssertInvalid("region_code")

	// Invalid and unsupported inputs.
	postProfile(t, client, user, "Bad key", "JP", "not-a-valid-key", "profile-bad-key-0001", nil).
		AssertUnprocessable().
		AssertInvalid("public_key")
	client.ActingAs(&user).WithoutRedirects().PostJSON("/dashboard/profiles", map[string]any{
		"name": "OpenVPN", "protocol": "openvpn", "region_code": "JP", "idempotency_key": "profile-openvpn-0001",
	}).AssertUnprocessable().AssertInvalid("protocol")

	// A healthy node is required in the allowed region; unhealthy/full nodes
	// do not satisfy capacity.
	createWireGuardNode(t, client, "jp-full", "JP", 1)
	fullNode, err := model.Query[models.VPNNode]().WhereEq("node_key", "jp-full").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	fullNode.Allocated = 1
	if err := model.Save(client.Context(), &fullNode); err != nil {
		t.Fatal(err)
	}
	offline := createWireGuardNode(t, client, "jp-offline", "JP", 5)
	offline.Status = models.NodeOffline
	if err := model.Save(client.Context(), &offline); err != nil {
		t.Fatal(err)
	}
	postProfile(t, client, user, "No capacity", "JP", clientKey, "profile-no-capacity-0001", nil).
		AssertUnprocessable().
		AssertInvalid("region_code")

	createWireGuardNode(t, client, "jp-wg-1", "JP", 5)
	postProfile(t, client, user, "First profile", "JP", clientKey, "profile-first-main-0001", nil).
		AssertRedirect("/dashboard")

	// Another customer cannot reuse the same public key or idempotency key.
	otherUser, otherCustomer := createCustomerUser(t, client)
	createActiveSubscription(t, client, otherCustomer.ID, wireGuardEntitlements("JP"), 3, 0)
	postProfile(t, client, otherUser, "Duplicate key", "JP", clientKey, "profile-other-key-0001", nil).
		AssertUnprocessable().
		AssertInvalid("public_key")
	postProfile(t, client, otherUser, "Hijack key", "JP", testClientPublicKey(0x62), "profile-first-main-0001", nil).
		AssertNotFound()

	if countRows(t, client.Context(), "access_keys", "customer_id = ?", otherCustomer.ID) != 0 {
		t.Fatal("other customer should not have any profile")
	}
}

func TestProfileCreationSelectsHealthyLeastLoadedWireGuardNode(t *testing.T) {
	client := workflowClient(t)
	httpclienttest.New(client).Respond("agent.example.com/commands", httpclienttest.JSON(map[string]any{"status": "accepted"}))
	user, customer := createCustomerUser(t, client)
	createActiveSubscription(t, client, customer.ID, wireGuardEntitlements("SG"), 5, 0)

	full := createWireGuardNode(t, client, "sg-full", "SG", 1)
	full.Allocated = 1
	if err := model.Save(client.Context(), &full); err != nil {
		t.Fatal(err)
	}
	degraded := createWireGuardNode(t, client, "sg-degraded", "SG", 10)
	degraded.Status = models.NodeDegraded
	if err := model.Save(client.Context(), &degraded); err != nil {
		t.Fatal(err)
	}
	incomplete := createWireGuardNode(t, client, "sg-incomplete", "SG", 10)
	incomplete.TunnelCIDR = nil
	if err := model.Save(client.Context(), &incomplete); err != nil {
		t.Fatal(err)
	}
	busy := createWireGuardNode(t, client, "sg-busy", "SG", 4)
	busy.Allocated = 3
	if err := model.Save(client.Context(), &busy); err != nil {
		t.Fatal(err)
	}
	least := createWireGuardNode(t, client, "sg-least", "SG", 4)
	other := createWireGuardNode(t, client, "jp-node", "JP", 10)
	_ = other

	postProfile(t, client, user, "Selected node", "SG", testClientPublicKey(0x71), "profile-node-select-0001", nil).
		AssertRedirect("/dashboard")

	profile := findProfile(t, client.Context(), customer.ID)
	if profile.AssignedNodeID == nil || *profile.AssignedNodeID != least.NodeKey {
		t.Fatalf("assigned node = %v, want least-loaded healthy node %q", profile.AssignedNodeID, least.NodeKey)
	}
	least, err := model.Query[models.VPNNode]().Find(client.Context(), least.ID)
	if err != nil {
		t.Fatal(err)
	}
	if least.Allocated != 1 {
		t.Fatalf("selected node allocated = %d, want 1", least.Allocated)
	}
	for _, id := range []string{full.NodeKey, degraded.NodeKey, incomplete.NodeKey, busy.NodeKey, other.NodeKey} {
		if countRows(t, client.Context(), "access_keys", "assigned_node_id = ? and customer_id = ?", id, customer.ID) != 0 {
			t.Fatalf("profile was assigned to unavailable node %s", id)
		}
	}
}

func TestProfileReservationAllocatesUniqueTunnelIPsAndIsIdempotent(t *testing.T) {
	client := workflowClient(t)
	httpclienttest.New(client).Respond("agent.example.com/commands", httpclienttest.JSON(map[string]any{"status": "accepted"}))
	user, customer := createCustomerUser(t, client)
	createActiveSubscription(t, client, customer.ID, wireGuardEntitlements("SG"), 3, 0)
	node := createWireGuardNode(t, client, "sg-alloc-1", "SG", 5)

	keys := []string{testClientPublicKey(0x81), testClientPublicKey(0x82), testClientPublicKey(0x83)}
	for i, key := range keys {
		postProfile(t, client, user, "Profile "+strconv.Itoa(i+1), "SG", key, fmt.Sprintf("profile-alloc-key-%04d", i+1), nil).
			AssertRedirect("/dashboard")
	}
	profiles := profilesForCustomer(t, client.Context(), customer.ID)
	if len(profiles) != 3 {
		t.Fatalf("profiles = %d, want 3", len(profiles))
	}
	seenIPs := map[string]bool{}
	for _, profile := range profiles {
		peer := peerForProfile(t, client.Context(), profile.ID)
		if peer.AssignedTunnelIP == nil {
			t.Fatalf("peer %d has no tunnel IP", peer.ID)
		}
		ip := *peer.AssignedTunnelIP
		if seenIPs[ip] {
			t.Fatalf("duplicate tunnel IP %s", ip)
		}
		seenIPs[ip] = true
	}
	for _, ip := range []string{"10.80.10.2", "10.80.10.3", "10.80.10.4"} {
		if !seenIPs[ip] {
			t.Fatalf("tunnel IPs %v missing %s", seenIPs, ip)
		}
	}
	node, err := model.Query[models.VPNNode]().Find(client.Context(), node.ID)
	if err != nil {
		t.Fatal(err)
	}
	if node.Allocated != 3 {
		t.Fatalf("node allocated = %d, want 3", node.Allocated)
	}

	// Repeating a request returns the existing profile without consuming a slot,
	// tunnel IP, command, or outbound delivery.
	beforeCommands := countRows(t, client.Context(), "provisioning_commands", "node_id = ?", node.ID)
	postProfile(t, client, user, "Profile 1 retry", "SG", keys[0], "profile-alloc-key-0001", nil).
		AssertRedirect("/dashboard")
	if got := len(profilesForCustomer(t, client.Context(), customer.ID)); got != 3 {
		t.Fatalf("idempotent retry created profile, count = %d", got)
	}
	if got := countRows(t, client.Context(), "provisioning_commands", "node_id = ?", node.ID); got != beforeCommands {
		t.Fatalf("idempotent retry created command: %d -> %d", beforeCommands, got)
	}
	node, err = model.Query[models.VPNNode]().Find(client.Context(), node.ID)
	if err != nil {
		t.Fatal(err)
	}
	if node.Allocated != 3 {
		t.Fatalf("idempotent retry changed allocated count to %d", node.Allocated)
	}

	// Profile limit blocks a fourth profile.
	postProfile(t, client, user, "Profile 4", "SG", testClientPublicKey(0x84), "profile-alloc-key-0004", nil).
		AssertUnprocessable().
		AssertInvalid("profile")
	if got := len(profilesForCustomer(t, client.Context(), customer.ID)); got != 3 {
		t.Fatalf("profile limit allowed count = %d", got)
	}
}

func TestProfilePrivateKeyIsNeverPersistedAndNoPrivateKeyColumnExists(t *testing.T) {
	client := workflowClient(t)
	httpclienttest.New(client).Respond("agent.example.com/commands", httpclienttest.JSON(map[string]any{"status": "accepted"}))
	user, customer := createCustomerUser(t, client)
	createActiveSubscription(t, client, customer.ID, wireGuardEntitlements("SG"), 3, 0)
	createWireGuardNode(t, client, "sg-key-1", "SG", 5)

	privateKey := "ANOTHER-PRIVATE-KEY-MUST-NOT-BE-STORED"
	postProfile(t, client, user, "Private key check", "SG", testClientPublicKey(0x91), "profile-key-check-0001", map[string]any{
		"private_key":    privateKey,
		"client_private": privateKey,
		"pre_shared_key": privateKey,
	}).AssertRedirect("/dashboard")

	for _, table := range []string{"access_keys", "vpn_peers"} {
		columns, err := schema.Columns(client.Context(), table)
		if err != nil {
			t.Fatalf("schema columns %s: %v", table, err)
		}
		for _, column := range columns {
			name := strings.ToLower(column.Name)
			if strings.Contains(name, "private") || strings.Contains(name, "psk") || strings.Contains(name, "preshared") {
				t.Fatalf("table %s persisted secret column %q", table, column.Name)
			}
		}
	}

	profile := findProfile(t, client.Context(), customer.ID)
	peer := peerForProfile(t, client.Context(), profile.ID)
	commands := commandsForPeer(t, client.Context(), peer.ID)
	attempts, err := model.Query[models.ProvisioningAttempt]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	events, err := model.Query[models.ProfileEvent]().WhereEq("access_key_id", profile.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	auditLogs, err := model.Query[models.AuditLog]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	snapshot := fmt.Sprintf("%+v %+v %+v %+v %+v %+v", profile, peer, commands, attempts, events, auditLogs)
	if strings.Contains(snapshot, privateKey) || strings.Contains(snapshot, testNodeSecret) {
		t.Fatalf("persisted rows contain secret material: %s", snapshot)
	}
}

func TestNodeAgentSignedHeartbeatAndDesiredState(t *testing.T) {
	client := workflowClient(t)
	node := createWireGuardNode(t, client, "sg-agent-1", "SG", 5)
	other := createWireGuardNode(t, client, "sg-agent-2", "SG", 5)

	// Unsigned machine requests are rejected.
	client.PostJSON("/api/node/v1/heartbeat", map[string]any{"node_id": node.NodeKey}).AssertUnauthorized()

	now := client.Now()
	heartbeatBody := postJSONBody(t, map[string]any{
		"node_id":           node.NodeKey,
		"agent_version":     "1.2.3",
		"status":            "degraded",
		"interface_healthy": true,
		"latency_ms":        37,
	})
	// Wrong signature.
	signedNodeRequestWithSecret(t, client, node.NodeKey, "wrong-node-secret", http.MethodPost, "/api/node/v1/heartbeat", now, heartbeatBody, nil).
		AssertUnauthorized()
	// Unknown node identity.
	signedNodeRequestWithHeaders(t, client, "unknown-node", http.MethodPost, "/api/node/v1/heartbeat", now, heartbeatBody, nil).
		AssertUnauthorized()
	// Stale timestamp.
	signedNodeRequestWithHeaders(t, client, node.NodeKey, http.MethodPost, "/api/node/v1/heartbeat", now.Add(-10*time.Minute), heartbeatBody, nil).
		AssertUnauthorized()
	// Mismatched node ID in body.
	wrongBody := postJSONBody(t, map[string]any{"node_id": other.NodeKey, "status": "healthy"})
	signedNodeRequestWithHeaders(t, client, node.NodeKey, http.MethodPost, "/api/node/v1/heartbeat", now, wrongBody, nil).
		AssertForbidden()

	signedNodeRequestWithHeaders(t, client, node.NodeKey, http.MethodPost, "/api/node/v1/heartbeat", now, heartbeatBody, nil).
		AssertOK().
		AssertHeader("Cache-Control", "no-store").
		AssertJSONPath("node_id", node.NodeKey)

	node, err := model.Query[models.VPNNode]().Find(client.Context(), node.ID)
	if err != nil {
		t.Fatal(err)
	}
	if node.Status != models.NodeDegraded || node.LastHeartbeatAt == nil || node.LatencyMS == nil || *node.LatencyMS != 37 {
		t.Fatalf("node after heartbeat = %+v", node)
	}
	if node.LatencyCheckedAt == nil {
		t.Fatal("heartbeat did not record latency check time")
	}

	// Draining nodes keep their operational status even if the agent reports healthy.
	node.Status = models.NodeDraining
	if err := model.Save(client.Context(), &node); err != nil {
		t.Fatal(err)
	}
	signedNodeRequestWithHeaders(t, client, node.NodeKey, http.MethodPost, "/api/node/v1/heartbeat", now, postJSONBody(t, map[string]any{"status": "healthy"}), nil).
		AssertOK()
	node, err = model.Query[models.VPNNode]().Find(client.Context(), node.ID)
	if err != nil {
		t.Fatal(err)
	}
	if node.Status != models.NodeDraining {
		t.Fatalf("draining node status overwritten to %q", node.Status)
	}

	// Desired state is scoped to the authenticated node and never cached.
	profile := models.AccessKey{
		CustomerID: 1, Name: "Desired", Protocol: "wireguard", RegionCode: "SG", Status: models.ProfileActive,
		OutlineKeyID: "placeholder-desired", AssignedNodeID: &node.NodeKey,
	}
	// Customer 1 may not exist in a clean database; create a real customer.
	user, customer := createCustomerUser(t, client)
	_ = user
	profile.CustomerID = customer.ID
	clientKey := testClientPublicKey(0x99)
	tunnelIP := "10.80.10.5"
	profile.PublicKey = &clientKey
	if err := model.Create(client.Context(), &profile); err != nil {
		t.Fatal(err)
	}
	peer := models.VPNPeer{AccessKeyID: profile.ID, NodeID: node.ID, ClientPublicKey: &clientKey, AssignedTunnelIP: &tunnelIP, Status: models.PeerActive}
	if err := model.Create(client.Context(), &peer); err != nil {
		t.Fatal(err)
	}

	desiredPath := "/api/node/v1/nodes/" + node.NodeKey + "/desired-state"
	signedNodeRequestWithHeaders(t, client, node.NodeKey, http.MethodGet, desiredPath, now, nil, nil).
		AssertOK().
		AssertHeader("Cache-Control", "no-store").
		AssertJSONPath("node_id", node.NodeKey).
		AssertJSONPath("interface_name", "wg0").
		AssertJSONPath("listen_port", 51820).
		AssertJSONPath("schema_version", 1).
		AssertJSONPath("peers.0.client_public_key", clientKey).
		AssertJSONPath("peers.0.assigned_tunnel_ip", tunnelIP).
		AssertJSONPath("peers.0.allowed_ip", tunnelIP+"/32")
	desiredByID := "/api/node/v1/nodes/" + strconv.FormatInt(node.ID, 10) + "/desired-state"
	signedNodeRequestWithHeaders(t, client, node.NodeKey, http.MethodGet, desiredByID, now, nil, nil).AssertOK()
	signedNodeRequestWithHeaders(t, client, node.NodeKey, http.MethodGet, "/api/node/v1/nodes/"+other.NodeKey+"/desired-state", now, nil, nil).
		AssertForbidden()
	signedNodeRequestWithHeaders(t, client, node.NodeKey, http.MethodGet, desiredPath, now.Add(-10*time.Minute), nil, nil).
		AssertUnauthorized()
}

func TestNodeCommandResultsAreScopedIdempotentAndFailureSafe(t *testing.T) {
	client := workflowClient(t)
	sent := mailtest.New(client)
	httpclienttest.New(client).Respond("agent.example.com/commands", httpclienttest.JSON(map[string]any{"status": "accepted"}))
	user, customer := createCustomerUser(t, client)
	createActiveSubscription(t, client, customer.ID, wireGuardEntitlements("SG"), 3, 0)
	node := createWireGuardNode(t, client, "sg-result-1", "SG", 5)
	otherNode := createWireGuardNode(t, client, "sg-result-2", "SG", 5)
	otherNode.Status = models.NodeOffline
	if err := model.Save(client.Context(), &otherNode); err != nil {
		t.Fatal(err)
	}

	postProfile(t, client, user, "Result profile", "SG", testClientPublicKey(0xa1), "profile-result-key-0001", nil).AssertRedirect("/dashboard")
	profile := findProfile(t, client.Context(), customer.ID)
	peer := peerForProfile(t, client.Context(), profile.ID)
	command := commandsForPeer(t, client.Context(), peer.ID)[0]

	// Wrong signer, wrong path node, unknown command, and mismatched body IDs.
	signedNodeRequestWithSecret(t, client, node.NodeKey, "wrong-secret", http.MethodPost, "/api/node/v1/commands/"+command.CommandID+"/result", client.Now(), commandResultBody(command.CommandID, node.NodeKey, "applied", ""), nil).
		AssertUnauthorized()
	sendCommandResult(t, client, otherNode.NodeKey, command.CommandID, "applied", "from wrong node", client.Now()).
		AssertForbidden()
	sendCommandResult(t, client, node.NodeKey, "missing-command-id", "applied", "", client.Now()).
		AssertNotFound()
	signedNodeRequestWithHeaders(t, client, node.NodeKey, http.MethodPost, "/api/node/v1/commands/"+command.CommandID+"/result", client.Now(), commandResultBody("different-command-id", node.NodeKey, "applied", ""), nil).
		AssertForbidden()
	sendCommandResult(t, client, node.NodeKey, command.CommandID, "unknown-status", "", client.Now()).
		AssertConflict()

	// Still pending after rejected attempts.
	profile, _ = model.Query[models.AccessKey]().Find(client.Context(), profile.ID)
	if profile.Status != models.ProfilePending {
		t.Fatalf("rejected results changed profile status to %q", profile.Status)
	}

	sendCommandResult(t, client, node.NodeKey, command.CommandID, "applied", "installed", client.Now()).
		AssertOK().
		AssertJSONPath("duplicate", false)
	profile, _ = model.Query[models.AccessKey]().Find(client.Context(), profile.ID)
	if profile.Status != models.ProfileActive {
		t.Fatalf("profile status = %q, want active", profile.Status)
	}
	sent.AssertSentTimes[mails.ProfileProvisioned](1)

	// Repeated applied result is idempotent; a conflicting failure result is refused.
	sendCommandResult(t, client, node.NodeKey, command.CommandID, "applied", "installed", client.Now()).
		AssertOK().
		AssertJSONPath("duplicate", true)
	sendCommandResult(t, client, node.NodeKey, command.CommandID, "failed", "late failure", client.Now()).
		AssertConflict()
	sent.AssertSentTimes[mails.ProfileProvisioned](1)

	// A second profile whose agent command fails releases its slot and tunnel IP.
	postProfile(t, client, user, "Failed profile", "SG", testClientPublicKey(0xa2), "profile-result-key-0002", nil).AssertRedirect("/dashboard")
	second := findProfile(t, client.Context(), customer.ID)
	secondPeer := peerForProfile(t, client.Context(), second.ID)
	secondCommand := commandsForPeer(t, client.Context(), secondPeer.ID)[0]
	node, _ = model.Query[models.VPNNode]().Find(client.Context(), node.ID)
	if node.Allocated != 2 {
		t.Fatalf("allocated before failure = %d, want 2", node.Allocated)
	}
	sendCommandResult(t, client, node.NodeKey, secondCommand.CommandID, "failed", "wg interface rejected peer", client.Now()).
		AssertOK().
		AssertJSONPath("duplicate", false)
	second, _ = model.Query[models.AccessKey]().Find(client.Context(), second.ID)
	if second.Status != models.ProfileFailed {
		t.Fatalf("failed profile status = %q, want failed", second.Status)
	}
	secondPeer, _ = model.Query[models.VPNPeer]().Find(client.Context(), secondPeer.ID)
	if secondPeer.Status != models.PeerFailed || secondPeer.AssignedTunnelIP != nil || secondPeer.ClientPublicKey != nil {
		t.Fatalf("failed peer did not release key/ip: %+v", secondPeer)
	}
	node, _ = model.Query[models.VPNNode]().Find(client.Context(), node.ID)
	if node.Allocated != 1 {
		t.Fatalf("allocated after failure = %d, want 1", node.Allocated)
	}
	if countRows(t, client.Context(), "access_keys", "id = ? and status = ?", second.ID, models.ProfileFailed) != 1 {
		t.Fatal("failed profile not persisted")
	}
	// Repeating the failure is idempotent and does not release the slot twice.
	sendCommandResult(t, client, node.NodeKey, secondCommand.CommandID, "failed", "wg interface rejected peer", client.Now()).
		AssertOK().
		AssertJSONPath("duplicate", true)
	node, _ = model.Query[models.VPNNode]().Find(client.Context(), node.ID)
	if node.Allocated != 1 {
		t.Fatalf("duplicate failure released slot again: allocated=%d", node.Allocated)
	}
}

func TestProvisioningTimeoutReconciliationAndLateResult(t *testing.T) {
	client := workflowClientWith(t, map[string]string{
		"PROVISIONING_COMMAND_TTL_SECONDS": "60",
		"PROVISIONING_MAX_ATTEMPTS":        "2",
	})
	agent := httpclienttest.New(client).Respond("agent.example.com/commands", httpclienttest.NewSequence(
		httpclienttest.Status(503),
		httpclienttest.JSON(map[string]any{"status": "accepted"}),
	))
	user, customer := createCustomerUser(t, client)
	createActiveSubscription(t, client, customer.ID, wireGuardEntitlements("SG"), 3, 0)
	node := createWireGuardNode(t, client, "sg-timeout-1", "SG", 5)

	postProfile(t, client, user, "Timeout profile", "SG", testClientPublicKey(0xb1), "profile-timeout-key-0001", nil).AssertRedirect("/dashboard")
	profile := findProfile(t, client.Context(), customer.ID)
	peer := peerForProfile(t, client.Context(), profile.ID)
	first := commandsForPeer(t, client.Context(), peer.ID)[0]
	if first.State != models.CommandPending || first.AttemptCount != 1 {
		t.Fatalf("first command after 503 = %+v", first)
	}
	if len(agent.Sent()) != 1 {
		t.Fatalf("expected one failed agent delivery, got %d", len(agent.Sent()))
	}
	attempts, err := model.Query[models.ProvisioningAttempt]().WhereEq("provisioning_command_id", first.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(attempts) != 1 || attempts[0].Outcome != "http_error" || attempts[0].HTTPStatus == nil || *attempts[0].HTTPStatus != 503 {
		t.Fatalf("provisioning attempts after 503 = %+v", attempts)
	}

	client.Travel(61 * time.Second)
	client.Command("provisioning:reconcile").AssertSuccessful()

	commands := commandsForPeer(t, client.Context(), peer.ID)
	if len(commands) != 2 {
		t.Fatalf("commands after timeout reconciliation = %d, want 2", len(commands))
	}
	first, _ = model.Query[models.ProvisioningCommand]().Find(client.Context(), first.ID)
	if first.State != models.CommandFailed || first.LastErrorCode == nil || *first.LastErrorCode != "command_expired" || first.CompletedAt == nil {
		t.Fatalf("expired command = %+v", first)
	}
	replacement := commands[1]
	if replacement.CommandID == first.CommandID || replacement.IdempotencyKey == first.IdempotencyKey {
		t.Fatalf("replacement reused command identity: first=%+v replacement=%+v", first, replacement)
	}
	if replacement.State != models.CommandAwaitingResult || replacement.AttemptCount != 1 {
		t.Fatalf("replacement command = %+v, want awaiting_result after signed dispatch", replacement)
	}
	if replacement.VPNPeerID != peer.ID || replacement.AccessKeyID != profile.ID || replacement.NodeID != node.ID {
		t.Fatalf("replacement command did not keep peer scope: %+v", replacement)
	}
	if len(agent.Sent()) != 2 {
		t.Fatalf("expected replacement delivery, got %d requests", len(agent.Sent()))
	}
	replacementRequest := agent.Sent()[1]
	if !replacementRequest.HasHeader("X-Command-Id", replacement.CommandID) || !replacementRequest.HasHeader("Idempotency-Key", replacement.IdempotencyKey) {
		t.Fatal("replacement delivery did not use the replacement command headers")
	}
	peer, _ = model.Query[models.VPNPeer]().Find(client.Context(), peer.ID)
	if peer.Status != models.PeerReserved || peer.AssignedTunnelIP == nil || *peer.AssignedTunnelIP != "10.80.10.2" {
		t.Fatalf("reconciliation replaced the peer/IP: %+v", peer)
	}
	if countRows(t, client.Context(), "vpn_peers", "access_key_id = ?", profile.ID) != 1 {
		t.Fatal("reconciliation created another peer")
	}
	if !containsStringValue(listAuditActions(t, client.Context()), "profile.provisioning_failed") && countRows(t, client.Context(), "profile_events", "access_key_id = ? and action = ?", profile.ID, "provisioning.command_expired") != 1 {
		t.Fatal("expected timeout transition event")
	}

	// A late result for the expired command is rejected and cannot activate.
	sendCommandResult(t, client, node.NodeKey, first.CommandID, "applied", "late", client.Now()).
		AssertGone()
	profile, _ = model.Query[models.AccessKey]().Find(client.Context(), profile.ID)
	if profile.Status != models.ProfilePending {
		t.Fatalf("late result changed profile status to %q", profile.Status)
	}

	// After the retry limit, reconciliation marks the replacement expired but
	// does not create more commands.
	client.Travel(61 * time.Second)
	client.Command("provisioning:reconcile").AssertSuccessful()
	commands = commandsForPeer(t, client.Context(), peer.ID)
	if len(commands) != 2 {
		t.Fatalf("retry limit exceeded: got %d commands", len(commands))
	}
	replacement, _ = model.Query[models.ProvisioningCommand]().Find(client.Context(), replacement.ID)
	if replacement.State != models.CommandFailed {
		t.Fatalf("replacement after second timeout = %+v", replacement)
	}
}

func TestProvisioningReconciliationReplaysAwaitingCommandWithSameIdentity(t *testing.T) {
	client := workflowClient(t)
	agent := httpclienttest.New(client).Respond("agent.example.com/commands", httpclienttest.JSON(map[string]any{"status": "accepted"}))
	user, customer := createCustomerUser(t, client)
	createActiveSubscription(t, client, customer.ID, wireGuardEntitlements("SG"), 3, 0)
	createWireGuardNode(t, client, "sg-replay-1", "SG", 5)

	postProfile(t, client, user, "Replay profile", "SG", testClientPublicKey(0xc1), "profile-replay-key-0001", nil).AssertRedirect("/dashboard")
	profile := findProfile(t, client.Context(), customer.ID)
	peer := peerForProfile(t, client.Context(), profile.ID)
	command := commandsForPeer(t, client.Context(), peer.ID)[0]
	if command.State != models.CommandAwaitingResult {
		t.Fatalf("command = %+v, want awaiting_result", command)
	}
	originalExpiry := command.ExpiresAt

	client.Travel(3 * time.Minute)
	client.Command("provisioning:reconcile").AssertSuccessful()
	if len(agent.Sent()) != 2 {
		t.Fatalf("expected replay delivery, got %d requests", len(agent.Sent()))
	}
	second := agent.Sent()[1]
	if !second.HasHeader("X-Command-Id", command.CommandID) || !second.HasHeader("Idempotency-Key", command.IdempotencyKey) {
		t.Fatal("reconcile replay changed command id or idempotency key")
	}
	command, _ = model.Query[models.ProvisioningCommand]().Find(client.Context(), command.ID)
	if command.State != models.CommandAwaitingResult || command.AttemptCount != 2 {
		t.Fatalf("command after replay = %+v", command)
	}
	if !command.ExpiresAt.After(originalExpiry) {
		t.Fatalf("reconcile replay did not extend expiry: %v <= %v", command.ExpiresAt, originalExpiry)
	}
	if len(commandsForPeer(t, client.Context(), peer.ID)) != 1 {
		t.Fatal("reconcile replay created another command")
	}

	sendCommandResult(t, client, "sg-replay-1", command.CommandID, "applied", "installed", client.Now()).AssertOK()
	profile, _ = model.Query[models.AccessKey]().Find(client.Context(), profile.ID)
	if profile.Status != models.ProfileActive {
		t.Fatalf("profile after replay result = %q, want active", profile.Status)
	}
}

func TestProfileRevocationOwnershipAndAdminSafeguards(t *testing.T) {
	client := workflowClient(t)
	sent := mailtest.New(client)
	httpclienttest.New(client).Respond("agent.example.com/commands", httpclienttest.JSON(map[string]any{"status": "accepted"}))
	user, customer := createCustomerUser(t, client)
	createActiveSubscription(t, client, customer.ID, wireGuardEntitlements("SG"), 3, 0)
	node := createWireGuardNode(t, client, "sg-revoke-1", "SG", 5)

	postProfile(t, client, user, "Revocable", "SG", testClientPublicKey(0xd1), "profile-revoke-key-0001", nil).AssertRedirect("/dashboard")
	profile := findProfile(t, client.Context(), customer.ID)
	peer := peerForProfile(t, client.Context(), profile.ID)
	addCommand := commandsForPeer(t, client.Context(), peer.ID)[0]
	sendCommandResult(t, client, node.NodeKey, addCommand.CommandID, "applied", "installed", client.Now()).AssertOK()
	profile, _ = model.Query[models.AccessKey]().Find(client.Context(), profile.ID)
	if profile.Status != models.ProfileActive {
		t.Fatalf("profile not active before revoke: %q", profile.Status)
	}

	// Another customer cannot read, revoke, or rename this profile.
	otherUser, otherCustomer := createCustomerUser(t, client)
	createActiveSubscription(t, client, otherCustomer.ID, wireGuardEntitlements("SG"), 3, 0)
	client.ActingAs(&otherUser).WithoutRedirects().GetJSON("/dashboard/profiles/" + strconv.FormatInt(profile.ID, 10) + "/config").AssertNotFound()
	client.ActingAs(&otherUser).WithoutRedirects().Delete("/dashboard/profiles/" + strconv.FormatInt(profile.ID, 10)).AssertNotFound()
	client.ActingAs(&otherUser).WithoutRedirects().PatchJSON("/dashboard/profiles/"+strconv.FormatInt(profile.ID, 10), map[string]any{"name": "Hijack"}).AssertNotFound()
	profile, _ = model.Query[models.AccessKey]().Find(client.Context(), profile.ID)
	if profile.Name != "Revocable" || profile.Status != models.ProfileActive {
		t.Fatalf("foreign customer modified profile: %+v", profile)
	}

	// Admin cannot force WireGuard status transitions that must come from the node agent.
	admin := createAdminUser(t, client, models.RoleOperationsAdmin)
	pendingPeerUser, pendingCustomer := createCustomerUser(t, client)
	createActiveSubscription(t, client, pendingCustomer.ID, wireGuardEntitlements("SG"), 3, 0)
	postProfile(t, client, pendingPeerUser, "Pending admin guard", "SG", testClientPublicKey(0xd2), "profile-admin-guard-0001", nil).AssertRedirect("/dashboard")
	pendingProfile := findProfile(t, client.Context(), pendingCustomer.ID)
	client.ActingAs(&admin).WithoutRedirects().PutJSON("/admin/profiles/"+strconv.FormatInt(pendingProfile.ID, 10), map[string]any{
		"name": "Pending admin guard", "status": models.ProfileActive, "reason": "Force active",
	}).AssertUnprocessable().AssertInvalid("status")
	client.ActingAs(&admin).WithoutRedirects().PutJSON("/admin/profiles/"+strconv.FormatInt(pendingProfile.ID, 10), map[string]any{
		"name": "Pending admin guard", "status": models.ProfileRevoked, "reason": "Force revoked",
	}).AssertUnprocessable().AssertInvalid("status")

	// Owner requests revocation; the profile stays revoking until node confirmation.
	client.ActingAs(&user).WithoutRedirects().Delete("/dashboard/profiles/" + strconv.FormatInt(profile.ID, 10)).AssertRedirect("/dashboard")
	profile, _ = model.Query[models.AccessKey]().Find(client.Context(), profile.ID)
	peer, _ = model.Query[models.VPNPeer]().Find(client.Context(), peer.ID)
	if profile.Status != models.ProfileRevoking || peer.Status != models.PeerRevoking {
		t.Fatalf("profile/peer after revoke request = %q/%q", profile.Status, peer.Status)
	}
	client.ActingAs(&user).WithoutRedirects().GetJSON("/dashboard/profiles/" + strconv.FormatInt(profile.ID, 10) + "/config").AssertNotFound()

	commands := commandsForPeer(t, client.Context(), peer.ID)
	if len(commands) != 2 {
		t.Fatalf("commands after revoke = %d, want add + remove", len(commands))
	}
	removeCommand := commands[1]
	if removeCommand.Type != models.CommandPeerRemove || removeCommand.State != models.CommandAwaitingResult {
		t.Fatalf("remove command = %+v", removeCommand)
	}
	// Repeating revocation does not queue another remove command.
	client.ActingAs(&user).WithoutRedirects().Delete("/dashboard/profiles/" + strconv.FormatInt(profile.ID, 10)).AssertRedirect("/dashboard")
	if got := len(commandsForPeer(t, client.Context(), peer.ID)); got != 2 {
		t.Fatalf("duplicate revoke request created command: %d", got)
	}

	node, _ = model.Query[models.VPNNode]().Find(client.Context(), node.ID)
	if node.Allocated != 2 {
		t.Fatalf("allocated before removal confirmation = %d, want 2", node.Allocated)
	}
	sendCommandResult(t, client, node.NodeKey, removeCommand.CommandID, "applied", "peer removed", client.Now()).
		AssertOK().
		AssertJSONPath("duplicate", false)

	profile, _ = model.Query[models.AccessKey]().Find(client.Context(), profile.ID)
	peer, _ = model.Query[models.VPNPeer]().Find(client.Context(), peer.ID)
	node, _ = model.Query[models.VPNNode]().Find(client.Context(), node.ID)
	if profile.Status != models.ProfileRevoked || profile.RevokedAt == nil {
		t.Fatalf("profile after removal = %+v", profile)
	}
	if peer.Status != models.PeerRemoved || peer.RemovedAt == nil || peer.AssignedTunnelIP != nil || peer.ClientPublicKey != nil {
		t.Fatalf("peer after removal = %+v", peer)
	}
	if node.Allocated != 1 {
		t.Fatalf("allocated after removal = %d, want 1", node.Allocated)
	}
	sent.AssertSentTimes[mails.ProfileRevoked](1)
	client.ActingAs(&user).WithoutRedirects().GetJSON("/dashboard/profiles/" + strconv.FormatInt(profile.ID, 10) + "/config").AssertNotFound()

	// Duplicate removal result is idempotent and never double-releases the slot.
	sendCommandResult(t, client, node.NodeKey, removeCommand.CommandID, "applied", "peer removed", client.Now()).
		AssertOK().
		AssertJSONPath("duplicate", true)
	node, _ = model.Query[models.VPNNode]().Find(client.Context(), node.ID)
	if node.Allocated != 1 {
		t.Fatalf("duplicate removal released slot twice: allocated=%d", node.Allocated)
	}
	sent.AssertSentTimes[mails.ProfileRevoked](1)

	// Removing the peer frees the public key for a new profile request.
	postProfile(t, client, user, "Replacement", "SG", testClientPublicKey(0xd1), "profile-revoke-key-0002", nil).
		AssertRedirect("/dashboard")
}

func TestConcurrentProfileReservationsRespectLimitAndUniqueTunnelIPs(t *testing.T) {
	client := workflowClient(t)
	httpclienttest.New(client).Respond("agent.example.com/commands", httpclienttest.JSON(map[string]any{"status": "accepted"}))
	user, customer := createCustomerUser(t, client)
	createActiveSubscription(t, client, customer.ID, wireGuardEntitlements("SG"), 2, 0)
	node := createWireGuardNode(t, client, "sg-concurrent-1", "SG", 10)

	// Give each goroutine its own browser + db.Concurrent context so it can run
	// inside the RefreshDatabase transaction without racing request state.
	const attempts = 5
	results := make(chan profileCreateResult, attempts)
	var wg sync.WaitGroup
	for i := 0; i < attempts; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			browser := client.NewBrowser().
				ActingAs(&user).
				WithContext(func(ctx context.Context) context.Context { return db.Concurrent(ctx) })
			response := browser.WithoutRedirects().PostJSON("/dashboard/profiles", map[string]any{
				"name":            fmt.Sprintf("Concurrent %d", i+1),
				"protocol":        "wireguard",
				"region_code":     "SG",
				"public_key":      testClientPublicKey(byte(0xe0 + i)),
				"idempotency_key": fmt.Sprintf("profile-concurrent-key-%04d", i+1),
			})
			results <- profileCreateResult{Status: response.Status, Body: response.Body}
		}()
	}
	wg.Wait()
	close(results)

	created, rejected := 0, 0
	for result := range results {
		switch result.Status {
		case http.StatusFound, http.StatusOK, http.StatusCreated:
			created++
		case http.StatusUnprocessableEntity:
			rejected++
		default:
			t.Fatalf("unexpected concurrent create status %d: %s", result.Status, result.Body)
		}
	}
	if created != 2 || rejected != 3 {
		t.Fatalf("concurrent results created=%d rejected=%d, want 2/3", created, rejected)
	}
	profiles := profilesForCustomer(t, client.Context(), customer.ID)
	if len(profiles) != 2 {
		t.Fatalf("profiles = %d, want 2", len(profiles))
	}
	ips := map[string]bool{}
	for _, profile := range profiles {
		peer := peerForProfile(t, client.Context(), profile.ID)
		if peer.AssignedTunnelIP == nil {
			t.Fatalf("peer %d has no tunnel IP", peer.ID)
		}
		ip := *peer.AssignedTunnelIP
		if ips[ip] {
			t.Fatalf("concurrent reservation reused tunnel IP %s", ip)
		}
		ips[ip] = true
	}
	node, err := model.Query[models.VPNNode]().Find(client.Context(), node.ID)
	if err != nil {
		t.Fatal(err)
	}
	if node.Allocated != 2 {
		t.Fatalf("node allocated = %d, want 2", node.Allocated)
	}
}

func TestConcurrentDuplicatePublicKeyReservationCreatesOnePeer(t *testing.T) {
	client := workflowClientWith(t, map[string]string{"QUEUE_CONNECTION": "database"})
	queued := queuetest.New(client)
	user, customer := createCustomerUser(t, client)
	createActiveSubscription(t, client, customer.ID, wireGuardEntitlements("SG"), 5, 0)
	node := createWireGuardNode(t, client, "sg-concurrent-key-1", "SG", 10)

	const attempts = 4
	results := make(chan profileCreateResult, attempts)
	var wg sync.WaitGroup
	publicKey := testClientPublicKey(0xf1)
	for i := 0; i < attempts; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			browser := client.NewBrowser().
				ActingAs(&user).
				WithContext(func(ctx context.Context) context.Context { return db.Concurrent(ctx) })
			response := browser.WithoutRedirects().PostJSON("/dashboard/profiles", map[string]any{
				"name":            fmt.Sprintf("Duplicate %d", i+1),
				"protocol":        "wireguard",
				"region_code":     "SG",
				"public_key":      publicKey,
				"idempotency_key": fmt.Sprintf("profile-dup-key-%04d", i+1),
			})
			results <- profileCreateResult{Status: response.Status, Body: response.Body}
		}()
	}
	wg.Wait()
	close(results)
	created, rejected := 0, 0
	for result := range results {
		switch result.Status {
		case http.StatusFound, http.StatusOK, http.StatusCreated:
			created++
		case http.StatusUnprocessableEntity:
			rejected++
		default:
			t.Fatalf("unexpected duplicate-key create status %d: %s", result.Status, result.Body)
		}
	}
	if created != 1 || rejected != 3 {
		t.Fatalf("duplicate key results created=%d rejected=%d, want 1/3", created, rejected)
	}
	if got := countRows(t, client.Context(), "vpn_peers", "client_public_key = ?", publicKey); got != 1 {
		t.Fatalf("peers for duplicate key = %d, want 1", got)
	}
	node, err := model.Query[models.VPNNode]().Find(client.Context(), node.ID)
	if err != nil {
		t.Fatal(err)
	}
	if node.Allocated != 1 {
		t.Fatalf("node allocated = %d, want 1", node.Allocated)
	}
	if len(queued.Pushed[jobs.DispatchProvisioningCommand]()) != 1 {
		t.Fatalf("queued provisioning jobs = %d, want 1", len(queued.Pushed[jobs.DispatchProvisioningCommand]()))
	}
}

func TestConcurrentDuplicateCommandResultsApplyOnce(t *testing.T) {
	client := workflowClient(t)
	sent := mailtest.New(client)
	httpclienttest.New(client).Respond("agent.example.com/commands", httpclienttest.JSON(map[string]any{"status": "accepted"}))
	user, customer := createCustomerUser(t, client)
	createActiveSubscription(t, client, customer.ID, wireGuardEntitlements("SG"), 3, 0)
	node := createWireGuardNode(t, client, "sg-concurrent-result-1", "SG", 5)

	postProfile(t, client, user, "Concurrent result", "SG", testClientPublicKey(0xf2), "profile-concurrent-result-0001", nil).AssertRedirect("/dashboard")
	profile := findProfile(t, client.Context(), customer.ID)
	peer := peerForProfile(t, client.Context(), profile.ID)
	command := commandsForPeer(t, client.Context(), peer.ID)[0]

	const attempts = 4
	results := make(chan profileCreateResult, attempts)
	var wg sync.WaitGroup
	client.TravelTo(client.Now().Truncate(time.Second))
	now := client.Now()
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			browser := client.NewBrowser().WithContext(func(ctx context.Context) context.Context { return db.Concurrent(ctx) })
			response := sendCommandResult(t, browser, node.NodeKey, command.CommandID, "applied", "installed", now)
			results <- profileCreateResult{Status: response.Status, Body: response.Body}
		}()
	}
	wg.Wait()
	close(results)
	duplicates := 0
	for result := range results {
		if result.Status != http.StatusOK {
			t.Fatalf("concurrent result status %d: %s", result.Status, result.Body)
		}
		var decoded struct {
			Duplicate bool `json:"duplicate"`
		}
		if err := json.Unmarshal([]byte(result.Body), &decoded); err != nil {
			t.Fatal(err)
		}
		if decoded.Duplicate {
			duplicates++
		}
	}
	if duplicates != attempts-1 {
		t.Fatalf("duplicate results = %d, want %d", duplicates, attempts-1)
	}
	profile, _ = model.Query[models.AccessKey]().Find(client.Context(), profile.ID)
	if profile.Status != models.ProfileActive {
		t.Fatalf("profile status = %q, want active", profile.Status)
	}
	if got := countRows(t, client.Context(), "profile_events", "access_key_id = ? and action = ?", profile.ID, "profile.provisioned"); got != 1 {
		t.Fatalf("provisioned events = %d, want 1", got)
	}
	sent.AssertSentTimes[mails.ProfileProvisioned](1)
}
