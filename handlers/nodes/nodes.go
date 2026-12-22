package nodes

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NodeForm struct {
	NodeKey         string `json:"node_key"`
	Name            string `json:"name"`
	Protocol        string `json:"protocol"`
	RegionCode      string `json:"region_code"`
	Country         string `json:"country"`
	City            string `json:"city"`
	CityVerified    bool   `json:"city_verified"`
	Endpoint        string `json:"endpoint"`
	Status          string `json:"status"`
	MaintenanceNote string `json:"maintenance_note"`
	Capacity        int64  `json:"capacity"`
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
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageNodes()); err != nil {
		return web.Fail(err)
	}
	nodes, err := model.Query[models.VPNNode]().OrderBy("region_code").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/Nodes/Index", inertia.Props{"nodes": nodes, "user": models.CurrentUser(r)})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageNodes()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NodeForm]()
	if err != nil {
		return web.Fail(err)
	}
	node := nodeFromForm(form)
	if err := model.Create(r, &node); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "VPN node saved. Health and capacity are managed manually until node heartbeats are connected.")
	return web.RedirectRoute("admin.nodes.index")
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageNodes()); err != nil {
		return web.Fail(err)
	}
	node, err := model.FromRoute[models.VPNNode](r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NodeForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Capacity < node.Allocated {
		return web.Invalid("capacity", "Capacity cannot be lower than the number of allocated profiles.")
	}
	if node.Allocated > 0 && (form.NodeKey != node.NodeKey || form.Protocol != node.Protocol || form.RegionCode != node.RegionCode) {
		return web.Invalid("node_key", "Node key, protocol, and region cannot change while profiles are allocated.")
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
	node.MaintenanceNote = nil
	if value := strings.TrimSpace(form.MaintenanceNote); value != "" {
		node.MaintenanceNote = &value
	}
	if err := model.Save(r, &node); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "VPN node updated.")
	return web.RedirectRoute("admin.nodes.index")
}

func nodeFromForm(form NodeForm) models.VPNNode {
	return models.VPNNode{
		NodeKey: strings.TrimSpace(form.NodeKey), Name: strings.TrimSpace(form.Name),
		Protocol: form.Protocol, RegionCode: form.RegionCode, Country: strings.TrimSpace(form.Country),
		City: strings.TrimSpace(form.City), CityVerified: form.CityVerified, Endpoint: strings.TrimSpace(form.Endpoint),
		Status: form.Status, Capacity: form.Capacity,
		MaintenanceNote: optionalString(form.MaintenanceNote),
	}
}

func optionalString(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}
