package nodes

import (
	"encoding/base64"
	"net/netip"
	"strconv"
	"strings"

	"app/actions"
	"app/models"
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type NodeForm struct {
	NodeKey             string `json:"node_key"`
	Name                string `json:"name"`
	Protocol            string `json:"protocol"`
	RegionCode          string `json:"region_code"`
	Country             string `json:"country"`
	City                string `json:"city"`
	CityVerified        bool   `json:"city_verified"`
	Endpoint            string `json:"endpoint"`
	Status              string `json:"status"`
	MaintenanceNote     string `json:"maintenance_note"`
	Capacity            int64  `json:"capacity"`
	ListenPort          int64  `json:"listen_port"`
	ServerPublicKey     string `json:"server_public_key"`
	InterfaceName       string `json:"interface_name"`
	TunnelCIDR          string `json:"tunnel_cidr"`
	DNSServers          string `json:"dns_servers"`
	AllowedRoutes       string `json:"allowed_routes"`
	PersistentKeepalive int64  `json:"persistent_keepalive"`
	AgentURL            string `json:"agent_url"`
	CredentialRef       string `json:"credential_ref"`
}

func (f *NodeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.NodeKey, rule.Required, rule.Max(100)),
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Protocol, rule.Required, rule.In("outline", "wireguard", "openvpn")),
		rule.Field(&f.RegionCode, rule.Required, rule.In("SG", "JP", "TH", "US")),
		rule.Field(&f.Country, rule.Required, rule.Max(80)),
		rule.Field(&f.City, rule.Max(100)),
		rule.Field(&f.Endpoint, rule.Required, rule.Max(255)),
		rule.Field(&f.Status, rule.Required, rule.In(models.NodeHealthy, models.NodeDegraded, models.NodeOffline, models.NodeDraining, models.NodeMaintenance)),
		rule.Field(&f.MaintenanceNote, rule.Max(1000)),
		rule.Field(&f.Capacity, rule.Required, rule.Min(1), rule.Max(100000)),
		rule.Field(&f.ListenPort, rule.Max(65535)),
		rule.Field(&f.ServerPublicKey, rule.Max(64)),
		rule.Field(&f.InterfaceName, rule.Max(32)),
		rule.Field(&f.TunnelCIDR, rule.Max(64)),
		rule.Field(&f.DNSServers, rule.Max(500)),
		rule.Field(&f.AllowedRoutes, rule.Max(500)),
		rule.Field(&f.PersistentKeepalive, rule.Max(3600)),
		rule.Field(&f.AgentURL, rule.Max(500)),
		rule.Field(&f.CredentialRef, rule.Max(255)),
	)
}

type NodeFilters struct {
	Protocol string `json:"protocol"`
	Region   string `json:"region"`
	Status   string `json:"status"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageNodes()); err != nil {
		return web.Fail(err)
	}
	filters, err := r.Query[NodeFilters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.VPNNode]()
	if filters.Protocol == "outline" || filters.Protocol == "wireguard" || filters.Protocol == "openvpn" {
		query = query.WhereEq("protocol", filters.Protocol)
	}
	if filters.Region == "SG" || filters.Region == "JP" || filters.Region == "TH" || filters.Region == "US" {
		query = query.WhereEq("region_code", filters.Region)
	}
	if filters.Status == models.NodeHealthy || filters.Status == models.NodeDegraded || filters.Status == models.NodeOffline || filters.Status == models.NodeDraining || filters.Status == models.NodeMaintenance {
		query = query.WhereEq("status", filters.Status)
	}
	nodes, err := query.OrderBy("region_code").OrderBy("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/Nodes/Index", inertia.Props{"nodes": nodes.WithQueryString(), "filters": filters, "user": models.CurrentUser(r)})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageNodes()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NodeForm]()
	if err != nil {
		return web.Fail(err)
	}
	if invalid := validateWireGuardFields(&form); invalid != "" {
		return web.Invalid("protocol", invalid)
	}
	node := nodeFromForm(form)
	if err := model.Create(r, &node); err != nil {
		return web.Fail(err)
	}
	actor := models.CurrentUser(r).ID
	if err := actions.RecordAudit(r, &actor, "vpn_node.created", "vpn_node", node.ID, maintenanceNote(node.MaintenanceNote), "region="+node.RegionCode+"; protocol="+node.Protocol); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "VPN node saved.")
	return web.RedirectRoute("admin.nodes.index")
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageNodes()); err != nil {
		return web.Fail(err)
	}
	node, err := model.FromRoute[models.VPNNode](r, "node")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NodeForm]()
	if err != nil {
		return web.Fail(err)
	}
	if invalid := validateWireGuardFields(&form); invalid != "" {
		return web.Invalid("protocol", invalid)
	}
	if form.Capacity < node.Allocated {
		return web.Invalid("capacity", "Capacity cannot be lower than the number of allocated profiles.")
	}
	if node.Allocated > 0 && (form.NodeKey != node.NodeKey || form.Protocol != node.Protocol || form.RegionCode != node.RegionCode || strings.TrimSpace(form.TunnelCIDR) != deref(node.TunnelCIDR) || strings.TrimSpace(form.ServerPublicKey) != deref(node.ServerPublicKey)) {
		return web.Invalid("node_key", "Node key, protocol, region, tunnel CIDR, and server key cannot change while profiles are allocated.")
	}
	node.NodeKey = strings.TrimSpace(form.NodeKey)
	node.Name = strings.TrimSpace(form.Name)
	node.Protocol = form.Protocol
	node.RegionCode = form.RegionCode
	node.Country = strings.TrimSpace(form.Country)
	node.City = strings.TrimSpace(form.City)
	node.CityVerified = form.CityVerified
	node.Endpoint = strings.TrimSpace(form.Endpoint)
	node.Status = form.Status
	node.Capacity = form.Capacity
	node.MaintenanceNote = optionalString(form.MaintenanceNote)
	applyWireGuardFields(&node, form)
	if err := model.Save(r, &node); err != nil {
		return web.Fail(err)
	}
	actor := models.CurrentUser(r).ID
	if err := actions.RecordAudit(r, &actor, "vpn_node.updated", "vpn_node", node.ID, maintenanceNote(node.MaintenanceNote), "status="+node.Status+"; capacity="+strconv.FormatInt(node.Capacity, 10)); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "VPN node updated.")
	return web.RedirectRoute("admin.nodes.index")
}

func validateWireGuardFields(form *NodeForm) string {
	if form.Protocol != "wireguard" {
		if strings.TrimSpace(form.ServerPublicKey) != "" && !validWireGuardKey(form.ServerPublicKey) {
			return "Enter a valid 32-byte base64 WireGuard server public key."
		}
		if cidr := strings.TrimSpace(form.TunnelCIDR); cidr != "" {
			if prefix, err := netip.ParsePrefix(cidr); err != nil || !prefix.Addr().Is4() || prefix.Bits() > 30 {
				return "Enter a valid IPv4 tunnel CIDR such as 10.80.10.0/24."
			}
		}
		return ""
	}
	if !validWireGuardKey(form.ServerPublicKey) {
		return "Enter a valid 32-byte base64 WireGuard server public key."
	}
	cidr := strings.TrimSpace(form.TunnelCIDR)
	prefix, err := netip.ParsePrefix(cidr)
	if err != nil || !prefix.Addr().Is4() || prefix.Bits() > 30 {
		return "Enter a valid IPv4 tunnel CIDR such as 10.80.10.0/24."
	}
	if form.ListenPort < 0 || form.ListenPort > 65535 {
		return "Listen port must be between 1 and 65535."
	}
	if name := strings.TrimSpace(form.InterfaceName); name != "" && len(name) > 15 || strings.ContainsAny(name, " \t\r\n") {
		return "Enter a valid WireGuard interface name."
	}
	if form.PersistentKeepalive < 0 || form.PersistentKeepalive > 3600 {
		return "Persistent keepalive must be between 0 and 3600 seconds."
	}
	if agentURL := strings.TrimSpace(form.AgentURL); agentURL != "" && !strings.HasPrefix(agentURL, "https://") && !strings.HasPrefix(agentURL, "http://") {
		return "Agent URL must use http or https."
	}
	return ""
}

func validWireGuardKey(value string) bool {
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(value))
	return err == nil && len(decoded) == 32
}

func applyWireGuardFields(node *models.VPNNode, form NodeForm) {
	listenPort := form.ListenPort
	if listenPort <= 0 {
		listenPort = 51820
	}
	interfaceName := strings.TrimSpace(form.InterfaceName)
	if interfaceName == "" {
		interfaceName = "wg0"
	}
	dns := strings.TrimSpace(form.DNSServers)
	if dns == "" {
		dns = "1.1.1.1"
	}
	routes := strings.TrimSpace(form.AllowedRoutes)
	if routes == "" {
		routes = "0.0.0.0/0"
	}
	keepalive := form.PersistentKeepalive
	if keepalive == 0 {
		keepalive = 25
	}
	node.ListenPort = listenPort
	node.ServerPublicKey = optionalString(form.ServerPublicKey)
	node.InterfaceName = interfaceName
	node.TunnelCIDR = optionalString(form.TunnelCIDR)
	node.DNSServers = dns
	node.AllowedRoutes = routes
	node.PersistentKeepalive = keepalive
	node.AgentURL = optionalString(form.AgentURL)
	node.CredentialRef = optionalString(form.CredentialRef)
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}

func maintenanceNote(note *string) string {
	if note == nil {
		return ""
	}
	return *note
}

func nodeFromForm(form NodeForm) models.VPNNode {
	node := models.VPNNode{
		NodeKey: strings.TrimSpace(form.NodeKey), Name: strings.TrimSpace(form.Name),
		Protocol: form.Protocol, RegionCode: form.RegionCode, Country: strings.TrimSpace(form.Country),
		City: strings.TrimSpace(form.City), CityVerified: form.CityVerified, Endpoint: strings.TrimSpace(form.Endpoint),
		Status: form.Status, Capacity: form.Capacity,
		MaintenanceNote: optionalString(form.MaintenanceNote),
	}
	applyWireGuardFields(&node, form)
	return node
}

func optionalString(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}
