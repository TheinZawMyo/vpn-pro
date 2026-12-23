package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type SupportTicket struct {
	model.Model
	ID         int64            `json:"id"`
	CustomerID int64            `json:"customer_id"`
	Subject    string           `json:"subject"`
	Status     string           `json:"status"`
	Priority   string           `json:"priority"`
	AssignedTo *int64           `json:"assigned_to"`
	CreatedAt  time.Time        `json:"created_at"`
	UpdatedAt  time.Time        `json:"updated_at"`
	Customer   *Customer        `json:"customer,omitzero" model:"belongs_to"`
	Messages   []SupportMessage `json:"messages,omitzero" model:"has_many"`
}

type SupportMessage struct {
	model.Model
	ID           int64     `json:"id"`
	TicketID     int64     `json:"ticket_id"`
	AuthorUserID int64     `json:"author_user_id"`
	Body         string    `json:"body"`
	IsInternal   bool      `json:"is_internal" db:",default"`
	CreatedAt    time.Time `json:"created_at"`
}

type Announcement struct {
	model.Model
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Body        string     `json:"body"`
	Severity    string     `json:"severity"`
	Status      string     `json:"status"`
	StartsAt    *time.Time `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at"`
	PublishedBy *int64     `json:"published_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type AuditLog struct {
	model.Model
	ID           int64     `json:"id"`
	ActorUserID  *int64    `json:"actor_user_id"`
	Action       string    `json:"action"`
	ResourceType string    `json:"resource_type"`
	ResourceID   int64     `json:"resource_id"`
	Reason       string    `json:"reason"`
	Details      string    `json:"details"`
	CreatedAt    time.Time `json:"created_at"`
}

func ManageSupport() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == RolePlatformOwner || user.Role == RoleSuperAdmin || user.Role == RoleOperationsAdmin || user.Role == RoleSupportAgent)
	}
}

func ViewAuditLogs() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == RolePlatformOwner || user.Role == RoleSuperAdmin || user.Role == RoleAuditor)
	}
}
