package models

import (
	"time"

	"go.laravel.com/model"
)

type VPNNode struct {
	model.Model
	ID               int64      `json:"id"`
	NodeKey          string     `json:"node_key"`
	Name             string     `json:"name"`
	Protocol         string     `json:"protocol"`
	RegionCode       string     `json:"region_code"`
	Country          string     `json:"country"`
	City             string     `json:"city"`
	CityVerified     bool       `json:"city_verified" db:",default"`
	Endpoint         string     `json:"endpoint"`
	Status           string     `json:"status"`
	MaintenanceNote  *string    `json:"maintenance_note"`
	Capacity         int64      `json:"capacity"`
	Allocated        int64      `json:"allocated" db:",default"`
	LatencyMS        *int64     `json:"latency_ms"`
	LatencyCheckedAt *time.Time `json:"latency_checked_at"`
	LastHeartbeatAt  *time.Time `json:"last_heartbeat_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

const (
	NodeHealthy     = "healthy"
	NodeDegraded    = "degraded"
	NodeOffline     = "offline"
	NodeDraining    = "draining"
	NodeMaintenance = "maintenance"
)
