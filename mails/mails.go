package mails

import (
	"fmt"
	"html"
	"strings"
	"time"

	"go.laravel.com/mail"
)

type PaymentConfirmed struct {
	CustomerName string
	PlanName     string
	Amount       int64
	Currency     string
	EndsAt       time.Time
	Subscription int64
}

func (m PaymentConfirmed) Build() mail.Message {
	text := fmt.Sprintf("Hello %s,\n\nYour payment for %s (%d %s) was confirmed and your subscription is active until %s.\n",
		m.CustomerName, m.PlanName, m.Amount, m.Currency, m.EndsAt.UTC().Format(time.RFC3339))
	body := fmt.Sprintf("<p>Hello %s,</p><p>Your payment for <strong>%s</strong> (%d %s) was confirmed and your subscription is active until %s.</p>",
		html.EscapeString(m.CustomerName), html.EscapeString(m.PlanName), m.Amount, html.EscapeString(m.Currency), html.EscapeString(m.EndsAt.UTC().Format(time.RFC3339)))
	return mail.Message{Subject: "Payment confirmed", Text: text, HTML: body}
}

type ProfileProvisioned struct {
	CustomerName string
	ProfileName  string
	Protocol     string
	RegionCode   string
}

func (m ProfileProvisioned) Build() mail.Message {
	text := fmt.Sprintf("Hello %s,\n\nYour %s profile \"%s\" in %s is ready. Open the customer dashboard to view its connection details.\n",
		m.CustomerName, strings.ToUpper(m.Protocol), m.ProfileName, m.RegionCode)
	body := fmt.Sprintf("<p>Hello %s,</p><p>Your %s profile <strong>%s</strong> in %s is ready. Open the customer dashboard to view its connection details.</p>",
		html.EscapeString(m.CustomerName), html.EscapeString(strings.ToUpper(m.Protocol)), html.EscapeString(m.ProfileName), html.EscapeString(m.RegionCode))
	return mail.Message{Subject: "VPN profile ready", Text: text, HTML: body}
}

type ProfileRevoked struct {
	CustomerName string
	ProfileName  string
}

func (m ProfileRevoked) Build() mail.Message {
	text := fmt.Sprintf("Hello %s,\n\nThe profile \"%s\" has been revoked and removed from its VPN node.\n", m.CustomerName, m.ProfileName)
	body := fmt.Sprintf("<p>Hello %s,</p><p>The profile <strong>%s</strong> has been revoked and removed from its VPN node.</p>", html.EscapeString(m.CustomerName), html.EscapeString(m.ProfileName))
	return mail.Message{Subject: "VPN profile revoked", Text: text, HTML: body}
}

type SubscriptionExpired struct {
	CustomerName string
	PlanName     string
}

func (m SubscriptionExpired) Build() mail.Message {
	text := fmt.Sprintf("Hello %s,\n\nYour %s subscription has expired. Profiles have been revoked according to the expiry policy.\n", m.CustomerName, m.PlanName)
	body := fmt.Sprintf("<p>Hello %s,</p><p>Your <strong>%s</strong> subscription has expired. Profiles have been revoked according to the expiry policy.</p>", html.EscapeString(m.CustomerName), html.EscapeString(m.PlanName))
	return mail.Message{Subject: "Subscription expired", Text: text, HTML: body}
}
