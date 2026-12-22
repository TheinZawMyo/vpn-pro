package profiles

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

var (
	errNoEligibleSubscription = errors.New("no eligible subscription")
	errProfileLimitReached    = errors.New("profile limit reached")
	errNoNodeCapacity         = errors.New("no healthy node with capacity")
	errProtocolNotAllowed     = errors.New("protocol is not allowed")
	errRegionNotAllowed       = errors.New("region is not allowed")
	errInvalidPublicKey       = errors.New("invalid WireGuard public key")
)

type CreateProfile struct {
	Name           string `json:"name"`
	Protocol       string `json:"protocol"`
	RegionCode     string `json:"region_code"`
	PublicKey      string `json:"public_key"`
	IdempotencyKey string `json:"idempotency_key"`
}

func (f *CreateProfile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Protocol, rule.Required, rule.In("outline", "wireguard", "openvpn")),
		rule.Field(&f.RegionCode, rule.Required, rule.Max(3)),
		rule.Field(&f.PublicKey, rule.Max(64)),
		rule.Field(&f.IdempotencyKey, rule.Required, rule.Min(16), rule.Max(128)),
	)
}

type RenameProfile struct {
	Name string `json:"name"`
}

func (f *RenameProfile) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(120)))
}

type AdminProfileUpdate struct {
	Name         string `json:"name"`
	Status       string `json:"status"`
	OutlineKeyID string `json:"outline_key_id"`
	AccessURL    string `json:"access_url"`
	AssignedNode string `json:"assigned_node_id"`
	Reason       string `json:"reason"`
}

func (f *AdminProfileUpdate) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Status, rule.Required, rule.In(models.ProfilePending, models.ProfileActive, models.ProfileSuspended, models.ProfileRevoking, models.ProfileRevoked, models.ProfileFailed)),
		rule.Field(&f.OutlineKeyID, rule.Max(255)),
		rule.Field(&f.AccessURL, rule.Max(4096)),
		rule.Field(&f.AssignedNode, rule.Max(120)),
		rule.Field(&f.Reason, rule.Required, rule.Max(500)),
	)
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.RoleCustomer {
		return web.Abort(404)
	}
	form, err := r.Validate[CreateProfile]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Protocol != "outline" {
		return web.Invalid("protocol", "This protocol is not available until node provisioning is connected.")
	}
	if form.Protocol == "wireguard" && !validPublicKey(form.PublicKey) {
		return web.Invalid("public_key", "Enter a valid WireGuard public key. The private key must stay on your device.")
	}
	if form.Protocol != "wireguard" && form.PublicKey != "" {
		return web.Invalid("public_key", "Only WireGuard profiles use a public key.")
	}

	customer, err := model.Query[models.Customer]().WhereEq("user_id", user.ID).First(r)
	if err != nil {
		return web.Fail(err)
	}
	_, duplicate, err := reserveProfile(r, user, customer, form)
	if err != nil {
		switch {
		case errors.Is(err, errNoEligibleSubscription):
			return web.Invalid("subscription", "An active subscription is required to create a profile.")
		case errors.Is(err, errProfileLimitReached):
			return web.Invalid("profile", "You have used all available profile slots. Revoke a profile or request a limit increase.")
		case errors.Is(err, errProtocolNotAllowed):
			return web.Invalid("protocol", "This protocol is not included in your subscription.")
		case errors.Is(err, errRegionNotAllowed):
			return web.Invalid("region_code", "This region is not included in your subscription.")
		case errors.Is(err, errNoNodeCapacity):
			return web.Invalid("region_code", "No healthy server currently has capacity in this region. Choose another region or try later.")
		default:
			return web.Fail(err)
		}
	}
	if duplicate {
		inertia.Flash(r, "status", "That profile request was already received.")
	} else {
		inertia.Flash(r, "status", "Profile slot reserved. Operations will provision the access profile and update its status.")
	}
	return web.RedirectRoute("dashboard")
}

func Rename(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.RoleCustomer {
		return web.Abort(404)
	}
	profile, err := ownedProfile(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[RenameProfile]()
	if err != nil {
		return web.Fail(err)
	}
	if profile.Status == models.ProfileRevoking || profile.Status == models.ProfileRevoked {
		return web.Invalid("name", "A revoked profile cannot be renamed.")
	}
	oldName := profile.Name
	profile.Name = strings.TrimSpace(form.Name)
	if err := model.Save(r, &profile); err != nil {
		return web.Fail(err)
	}
	if err := recordEvent(r, profile.ID, user.ID, "profile.renamed", profile.Status, profile.Status, "Renamed from "+oldName); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Profile name updated.")
	return web.RedirectRoute("dashboard")
}

func Revoke(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.RoleCustomer {
		return web.Abort(404)
	}
	profile, err := ownedProfile(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if profile.Status == models.ProfileRevoked || profile.Status == models.ProfileRevoking {
		return web.RedirectRoute("dashboard")
	}
	from := profile.Status
	profile.Status = models.ProfileRevoking
	now := date.Now(r)
	profile.RevocationRequestedAt = &now
	if err := model.Save(r, &profile); err != nil {
		return web.Fail(err)
	}
	if err := recordEvent(r, profile.ID, user.ID, "profile.revocation_requested", from, profile.Status, "Customer requested revocation"); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Profile revocation requested. Operations will confirm node removal before marking it revoked.")
	return web.RedirectRoute("dashboard")
}

func Config(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	profile, err := ownedProfile(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if profile.Status != models.ProfileActive || profile.AccessURL == "" {
		return web.Abort(404)
	}
	now := date.Now(r)
	profile.LastConfigRetrievedAt = &now
	if err := model.Save(r, &profile); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]string{"config": profile.AccessURL}).
		WithHeader("Cache-Control", "no-store, private").
		WithHeader("Pragma", "no-cache").
		WithHeader("Referrer-Policy", "no-referrer").
		WithHeader("X-Content-Type-Options", "nosniff")
}

func AdminIndex(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageProfiles()); err != nil {
		return web.Fail(err)
	}
	filters, err := r.Query[ProfileFilters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.AccessKey]().With("customer").OrderByDesc("id")
	if filters.Status != "" {
		query = query.WhereEq("status", filters.Status)
	}
	if filters.Region != "" {
		query = query.WhereEq("region_code", strings.ToUpper(filters.Region))
	}
	if filters.Node != "" {
		query = query.WhereEq("assigned_node_id", strings.TrimSpace(filters.Node))
	}
	if filters.CustomerEmail != "" {
		customer, err := model.Query[models.Customer]().WhereEq("email", strings.ToLower(filters.CustomerEmail)).First(r)
		if err != nil {
			return inertia.Render("Admin/Profiles/Index", inertia.Props{"profiles": []models.AccessKey{}, "filters": filters, "user": models.CurrentUser(r)})
		}
		query = query.WhereEq("customer_id", customer.ID)
	}
	profiles, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/Profiles/Index", inertia.Props{"profiles": profiles, "filters": filters, "user": models.CurrentUser(r)})
}

type ProfileFilters struct {
	CustomerEmail string `json:"customer_email"`
	Status        string `json:"status"`
	Region        string `json:"region"`
	Node          string `json:"node"`
}

func AdminUpdate(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageProfiles()); err != nil {
		return web.Fail(err)
	}
	profile, err := model.FromRoute[models.AccessKey](r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[AdminProfileUpdate]()
	if err != nil {
		return web.Fail(err)
	}
	outlineKeyID := profile.OutlineKeyID
	if form.OutlineKeyID != "" {
		outlineKeyID = strings.TrimSpace(form.OutlineKeyID)
	}
	if form.Status == models.ProfileActive && profile.Protocol != "outline" {
		return web.Invalid("status", "This protocol requires node-agent provisioning, which is not available yet.")
	}
	if form.Status == models.ProfileActive && profile.Protocol == "outline" && (form.AccessURL == "" && profile.AccessURL == "" || outlineKeyID == "" || strings.HasPrefix(outlineKeyID, "pending-")) {
		return web.Invalid("access_url", "Enter the provisioned Outline key ID and access URL before marking the profile active.")
	}
	from := profile.Status
	if !validTransition(from, form.Status) {
		return web.Invalid("status", "That profile status transition is not allowed.")
	}
	profile.Name = strings.TrimSpace(form.Name)
	profile.Status = form.Status
	if form.OutlineKeyID != "" {
		profile.OutlineKeyID = strings.TrimSpace(form.OutlineKeyID)
	}
	if form.AccessURL != "" {
		profile.AccessURL = strings.TrimSpace(form.AccessURL)
	}
	if profile.Status == models.ProfileRevoked {
		now := date.Now(r)
		profile.RevokedAt = &now
		profile.AccessURL = ""
	}
	if profile.Status == models.ProfileActive {
		profile.RevokedAt = nil
		profile.RevocationRequestedAt = nil
	}
	actorID := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		if (profile.Status == models.ProfileRevoked || profile.Status == models.ProfileFailed) && from != models.ProfileRevoked && from != models.ProfileFailed && profile.AssignedNodeID != nil {
			node, err := model.Query[models.VPNNode]().WhereEq("node_key", *profile.AssignedNodeID).LockForUpdate().First(ctx)
			if err != nil {
				return err
			}
			if node.Allocated > 0 {
				node.Allocated--
				if err := model.Save(ctx, &node); err != nil {
					return err
				}
			}
		}
		if err := model.Save(ctx, &profile); err != nil {
			return err
		}
		return recordEvent(ctx, profile.ID, actorID, "profile.admin_updated", from, profile.Status, form.Reason)
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Profile status saved.")
	return web.RedirectRoute("admin.profiles.index")
}

func validTransition(from, to string) bool {
	if from == to {
		return true
	}
	allowed := map[string][]string{
		models.ProfilePending:   {models.ProfileActive, models.ProfileRevoking, models.ProfileFailed},
		models.ProfileActive:    {models.ProfileSuspended, models.ProfileRevoking, models.ProfileFailed},
		models.ProfileSuspended: {models.ProfileActive, models.ProfileRevoking, models.ProfileFailed},
		models.ProfileRevoking:  {models.ProfileRevoked, models.ProfileActive, models.ProfileFailed},
	}
	for _, status := range allowed[from] {
		if status == to {
			return true
		}
	}
	return false
}

func AdminHistory(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageProfiles()); err != nil {
		return web.Fail(err)
	}
	profile, err := model.FromRoute[models.AccessKey](r)
	if err != nil {
		return web.Fail(err)
	}
	events, err := model.Query[models.ProfileEvent]().WhereEq("access_key_id", profile.ID).OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/Profiles/History", inertia.Props{"profile": profile, "events": events, "user": models.CurrentUser(r)})
}

type BulkRevokeForm struct {
	Reason string `json:"reason"`
}

func (f *BulkRevokeForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Required, rule.Min(5), rule.Max(500)))
}

func AdminRevokeCustomer(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageProfiles()); err != nil {
		return web.Fail(err)
	}
	customer, err := model.FromRoute[models.Customer](r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[BulkRevokeForm]()
	if err != nil {
		return web.Fail(err)
	}
	profiles, err := model.Query[models.AccessKey]().WhereEq("customer_id", customer.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	actorID := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		for i := range profiles {
			profile := &profiles[i]
			if profile.Status == models.ProfileRevoking || profile.Status == models.ProfileRevoked || profile.Status == models.ProfileFailed {
				continue
			}
			from := profile.Status
			profile.Status = models.ProfileRevoking
			now := date.Now(ctx)
			profile.RevocationRequestedAt = &now
			if err := model.Save(ctx, profile); err != nil {
				return err
			}
			if err := recordEvent(ctx, profile.ID, actorID, "profile.bulk_revocation_requested", from, profile.Status, strings.TrimSpace(form.Reason)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Revocation requested for all eligible customer profiles.")
	return web.RedirectRoute("admin.profiles.index")
}

func ownedProfile(r *web.Request, userID int64) (models.AccessKey, error) {
	customer, err := model.Query[models.Customer]().WhereEq("user_id", userID).First(r)
	if err != nil {
		return models.AccessKey{}, err
	}
	return model.Query[models.AccessKey]().WhereEq("customer_id", customer.ID).Find(r, r.PathValue("profile"))
}

func reserveProfile(r *web.Request, user *models.User, customer models.Customer, form CreateProfile) (models.AccessKey, bool, error) {
	var reserved models.AccessKey
	duplicate := false
	err := db.Transaction(r, func(ctx context.Context) error {
		prior, err := model.Query[models.AccessKey]().WhereEq("idempotency_key", form.IdempotencyKey).Get(ctx)
		if err != nil {
			return err
		}
		for _, profile := range prior {
			if profile.CustomerID != customer.ID {
				return fmt.Errorf("idempotency key belongs to another customer")
			}
			reserved = profile
			duplicate = true
			return nil
		}

		subscriptions, err := model.Query[models.Subscription]().
			WhereEq("customer_id", customer.ID).
			WhereEq("status", models.SubscriptionActive).
			OrderByDesc("id").
			LockForUpdate().
			Get(ctx)
		if err != nil {
			return err
		}
		now := date.Now(ctx)
		var subscription *models.Subscription
		for i := range subscriptions {
			candidate := &subscriptions[i]
			if candidate.StartsAt.After(now) || candidate.EndsAt != nil && candidate.EndsAt.Before(now.AddDate(0, 0, -int(candidate.GracePeriodDays))) {
				continue
			}
			subscription = candidate
			break
		}
		if subscription == nil {
			return errNoEligibleSubscription
		}
		if !hasString(subscription.Entitlements.V.AllowedProtocols, form.Protocol) {
			return errProtocolNotAllowed
		}
		region := strings.ToUpper(strings.TrimSpace(form.RegionCode))
		if !hasString(subscription.Entitlements.V.AllowedRegions, "*") && !hasString(subscription.Entitlements.V.AllowedRegions, region) {
			return errRegionNotAllowed
		}
		nodes, err := model.Query[models.VPNNode]().
			WhereEq("protocol", form.Protocol).
			WhereEq("region_code", region).
			WhereEq("status", models.NodeHealthy).
			OrderBy("allocated").
			OrderBy("id").
			LockForUpdate().
			Get(ctx)
		if err != nil {
			return err
		}
		var selectedNode *models.VPNNode
		for i := range nodes {
			if nodes[i].Allocated >= nodes[i].Capacity {
				continue
			}
			if selectedNode == nil || float64(nodes[i].Allocated)/float64(nodes[i].Capacity) < float64(selectedNode.Allocated)/float64(selectedNode.Capacity) {
				selectedNode = &nodes[i]
			}
		}
		if selectedNode == nil {
			return errNoNodeCapacity
		}

		limit := subscription.MaxProfiles
		if subscription.ProfileLimitOverride != nil {
			limit = *subscription.ProfileLimitOverride
		}
		profiles, err := model.Query[models.AccessKey]().WhereEq("customer_id", customer.ID).Get(ctx)
		if err != nil {
			return err
		}
		reservedSlots := 0
		for _, profile := range profiles {
			if profile.Status != models.ProfileRevoked && profile.Status != models.ProfileFailed {
				reservedSlots++
			}
		}
		if int64(reservedSlots) >= limit {
			return errProfileLimitReached
		}

		placeholder, err := newPlaceholderID()
		if err != nil {
			return err
		}
		idempotencyKey := form.IdempotencyKey
		profile := models.AccessKey{
			CustomerID:     customer.ID,
			SubscriptionID: &subscription.ID,
			Name:           strings.TrimSpace(form.Name),
			Protocol:       form.Protocol,
			RegionCode:     region,
			Status:         models.ProfilePending,
			IdempotencyKey: &idempotencyKey,
			OutlineKeyID:   placeholder,
			AccessURL:      "",
		}
		if form.PublicKey != "" {
			profile.PublicKey = &form.PublicKey
		}
		profile.AssignedNodeID = &selectedNode.NodeKey
		selectedNode.Allocated++
		if err := model.Save(ctx, selectedNode); err != nil {
			return err
		}
		if err := model.Create(ctx, &profile); err != nil {
			return err
		}
		if err := recordEvent(ctx, profile.ID, user.ID, "profile.requested", "", profile.Status, "Customer requested a profile"); err != nil {
			return err
		}
		reserved = profile
		return nil
	})
	return reserved, duplicate, err
}

func recordEvent(ctx context.Context, profileID, actorID int64, action, from, to, reason string) error {
	event := models.ProfileEvent{
		AccessKeyID: profileID,
		ActorUserID: &actorID,
		Action:      action,
		FromStatus:  stringPtr(from),
		ToStatus:    stringPtr(to),
		Reason:      stringPtr(reason),
		CreatedAt:   date.Now(ctx),
	}
	return model.Create(ctx, &event)
}

func hasString(values []string, expected string) bool {
	for _, value := range values {
		if value == expected {
			return true
		}
	}
	return false
}

func validPublicKey(value string) bool {
	decoded, err := base64.StdEncoding.DecodeString(value)
	return err == nil && len(decoded) == 32
}

func newPlaceholderID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", fmt.Errorf("generate pending profile id: %w", err)
	}
	return "pending-" + hex.EncodeToString(value[:]), nil
}

func stringPtr(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
