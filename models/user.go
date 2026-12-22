package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
)

type User struct {
	ID                         int64      `json:"id"`
	Name                       string     `json:"name"`
	Email                      string     `json:"email"`
	Role                       Role       `json:"role"`
	EmailVerifiedAt            *time.Time `json:"email_verified_at"`
	Locale                     string     `json:"locale"`
	NotificationsEnabled       bool       `json:"notifications_enabled" db:",default"`
	TermsAcceptedAt            *time.Time `json:"terms_accepted_at"`
	PrivacyAcceptedAt          *time.Time `json:"privacy_accepted_at"`
	AccountDeletionRequestedAt *time.Time `json:"account_deletion_requested_at"`
	SuspendedAt                *time.Time `json:"suspended_at"`
	SuspensionReason           *string    `json:"-"`
	SuspendedBy                *int64     `json:"-"`
	Password                   string     `json:"-"`
	RememberToken              *string    `json:"-"`
	CreatedAt                  time.Time  `json:"created_at"`
	UpdatedAt                  time.Time  `json:"updated_at"`
}

type Role string

const (
	RolePlatformOwner   Role = "platform_owner"
	RoleSuperAdmin      Role = "super_admin"
	RoleOperationsAdmin Role = "operations_admin"
	RoleFinanceAdmin    Role = "finance_admin"
	RoleSupportAgent    Role = "support_agent"
	RoleReseller        Role = "reseller"
	RoleCustomer        Role = "customer"
	RoleAuditor         Role = "auditor"
)

func AdminAccess() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role != RoleCustomer && user.Role != "")
	}
}

func ManagePlans() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == RolePlatformOwner || user.Role == RoleSuperAdmin)
	}
}

func ManageSubscriptions() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == RolePlatformOwner || user.Role == RoleSuperAdmin || user.Role == RoleFinanceAdmin)
	}
}

func ManageNodes() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == RolePlatformOwner || user.Role == RoleSuperAdmin || user.Role == RoleOperationsAdmin)
	}
}

func ManageProfiles() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == RolePlatformOwner || user.Role == RoleSuperAdmin || user.Role == RoleOperationsAdmin)
	}
}

func ManageCustomers() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == RolePlatformOwner || user.Role == RoleSuperAdmin || user.Role == RoleOperationsAdmin || user.Role == RoleSupportAgent)
	}
}

var _ auth.Authenticatable = User{}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
