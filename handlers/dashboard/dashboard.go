package dashboard

import (
	"context"
	"sort"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminAccess()); err != nil {
		return web.Fail(err)
	}

	overview, err := loadOverview(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Dashboard/Index", inertia.Props{"user": models.CurrentUser(r), "overview": overview})
}

type Overview struct {
	TotalCustomers          int64            `json:"total_customers"`
	ActiveSubscribers       int64            `json:"active_subscribers"`
	NewSubscriptions        int64            `json:"new_subscriptions"`
	Renewals                int64            `json:"renewals"`
	ExpiringSubscriptions   int64            `json:"expiring_subscriptions"`
	CancellationsLast30Days int64            `json:"cancellations_last_30_days"`
	MRR                     int64            `json:"mrr"`
	ActiveProfiles          int64            `json:"active_profiles"`
	PendingProfiles         int64            `json:"pending_profiles"`
	RevokedProfiles         int64            `json:"revoked_profiles"`
	OnlineNodes             int64            `json:"online_nodes"`
	DegradedNodes           int64            `json:"degraded_nodes"`
	OfflineNodes            int64            `json:"offline_nodes"`
	MaintenanceNodes        int64            `json:"maintenance_nodes"`
	AllocatedCapacity       int64            `json:"allocated_capacity"`
	TotalCapacity           int64            `json:"total_capacity"`
	FailedPayments          int64            `json:"failed_payments"`
	PendingPayments         int64            `json:"pending_payments"`
	Refunds                 int64            `json:"refunds"`
	OpenTickets             *int64           `json:"open_tickets"`
	TrafficAvailable        bool             `json:"traffic_available"`
	CustomersByMonth        []MonthlyMetric  `json:"customers_by_month"`
	SubscriptionsByMonth    []MonthlyMetric  `json:"subscriptions_by_month"`
	CancellationsByMonth    []MonthlyMetric  `json:"cancellations_by_month"`
	RevenueByMonth          []MonthlyMetric  `json:"revenue_by_month"`
	RevenueByPlan           []NamedMetric    `json:"revenue_by_plan"`
	RevenueByPeriod         []NamedMetric    `json:"revenue_by_period"`
	CapacityByRegion        []CapacityMetric `json:"capacity_by_region"`
	RecentCustomers         []RecentCustomer `json:"recent_customers"`
}

type MonthlyMetric struct {
	Month string `json:"month"`
	Label string `json:"label"`
	Value int64  `json:"value"`
}

type NamedMetric struct {
	Name  string `json:"name"`
	Value int64  `json:"value"`
}

type CapacityMetric struct {
	Region    string `json:"region"`
	Allocated int64  `json:"allocated"`
	Capacity  int64  `json:"capacity"`
	Nodes     int64  `json:"nodes"`
}

type RecentCustomer struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type createdAtRow struct{ CreatedAt time.Time }

type paidPaymentRow struct {
	CustomerID    int64
	PlanName      string
	BillingPeriod string
	Amount        int64
	CreatedAt     time.Time
}

func loadOverview(ctx context.Context) (Overview, error) {
	var overview Overview
	now := date.Now(ctx)
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	chartStart := monthStart.AddDate(0, -11, 0)
	weekAhead := now.AddDate(0, 0, 7)
	overview.CustomersByMonth = emptyMonths(chartStart)
	overview.SubscriptionsByMonth = emptyMonths(chartStart)
	overview.CancellationsByMonth = emptyMonths(chartStart)
	overview.RevenueByMonth = emptyMonths(chartStart)

	customers, err := db.Table("customers").Count(ctx)
	if err != nil {
		return overview, err
	}
	overview.TotalCustomers = int64(customers)

	active, err := model.Query[models.Subscription]().WhereEq("status", models.SubscriptionActive).Get(ctx)
	if err != nil {
		return overview, err
	}
	for _, subscription := range active {
		if subscription.StartsAt.After(now) || subscription.EndsAt != nil && !subscription.EndsAt.After(now) {
			continue
		}
		overview.ActiveSubscribers++
		if subscription.DurationMonths > 0 {
			overview.MRR += subscription.Amount / subscription.DurationMonths
		}
		if subscription.EndsAt != nil && !subscription.EndsAt.Before(now) && !subscription.EndsAt.After(weekAhead) {
			overview.ExpiringSubscriptions++
		}
	}

	for _, item := range []struct {
		status string
		target *int64
	}{{models.ProfileActive, &overview.ActiveProfiles}, {models.ProfilePending, &overview.PendingProfiles}, {models.ProfileRevoked, &overview.RevokedProfiles}} {
		count, err := db.Table("access_keys").WhereEq("status", item.status).Count(ctx)
		if err != nil {
			return overview, err
		}
		*item.target = int64(count)
	}

	nodes, err := model.Query[models.VPNNode]().Get(ctx)
	if err != nil {
		return overview, err
	}
	regions := make(map[string]*CapacityMetric)
	for _, node := range nodes {
		switch node.Status {
		case models.NodeHealthy:
			overview.OnlineNodes++
		case models.NodeDegraded:
			overview.DegradedNodes++
		case models.NodeMaintenance, models.NodeDraining:
			overview.MaintenanceNodes++
		default:
			overview.OfflineNodes++
		}
		overview.AllocatedCapacity += node.Allocated
		overview.TotalCapacity += node.Capacity
		region := regions[node.RegionCode]
		if region == nil {
			region = &CapacityMetric{Region: node.RegionCode}
			regions[node.RegionCode] = region
		}
		region.Allocated += node.Allocated
		region.Capacity += node.Capacity
		region.Nodes++
	}
	for _, region := range regions {
		overview.CapacityByRegion = append(overview.CapacityByRegion, *region)
	}
	sort.Slice(overview.CapacityByRegion, func(i, j int) bool { return overview.CapacityByRegion[i].Region < overview.CapacityByRegion[j].Region })

	failed, err := db.Table("payments").WhereEq("status", models.PaymentFailed).Count(ctx)
	if err != nil {
		return overview, err
	}
	overview.FailedPayments = int64(failed)
	refunds, err := db.Table("payments").WhereEq("status", models.PaymentRefunded).Count(ctx)
	if err != nil {
		return overview, err
	}
	overview.Refunds = int64(refunds)
	pendingPayments, err := db.Table("payments").WhereEq("status", models.PaymentPending).Count(ctx)
	if err != nil {
		return overview, err
	}
	overview.PendingPayments = int64(pendingPayments)

	customerRows, err := db.Table("customers").Select("created_at").WhereGe("created_at", chartStart).Get[createdAtRow](ctx)
	if err != nil {
		return overview, err
	}
	for _, customer := range customerRows {
		addMonthValue(&overview.CustomersByMonth, customer.CreatedAt, 1, chartStart)
	}
	subscriptions, err := model.Query[models.Subscription]().WhereGe("created_at", chartStart).Get(ctx)
	if err != nil {
		return overview, err
	}
	for _, subscription := range subscriptions {
		addMonthValue(&overview.SubscriptionsByMonth, subscription.CreatedAt, 1, chartStart)
	}
	cancellations, err := model.Query[models.Subscription]().WhereNotNull("cancelled_at").WhereGe("cancelled_at", chartStart).Get(ctx)
	if err != nil {
		return overview, err
	}
	for _, subscription := range cancellations {
		if subscription.CancelledAt != nil && (subscription.Status == models.SubscriptionCancelled || subscription.Status == models.SubscriptionRefunded) {
			addMonthValue(&overview.CancellationsByMonth, *subscription.CancelledAt, 1, chartStart)
			if !subscription.CancelledAt.Before(now.AddDate(0, 0, -30)) && !subscription.CancelledAt.After(now) {
				overview.CancellationsLast30Days++
			}
		}
	}

	priorCustomers, err := db.Table("payments").WhereEq("status", models.PaymentPaid).WhereLt("created_at", monthStart).Distinct().Pluck[int64](ctx, "customer_id")
	if err != nil {
		return overview, err
	}
	returning := make(map[int64]bool, len(priorCustomers))
	for _, id := range priorCustomers {
		returning[id] = true
	}
	paidPayments, err := db.Table("payments").Select("customer_id", "plan_name", "billing_period", "amount", "created_at").WhereEq("status", models.PaymentPaid).WhereGe("created_at", chartStart).Get[paidPaymentRow](ctx)
	if err != nil {
		return overview, err
	}
	planRevenue := make(map[string]int64)
	periodRevenue := make(map[string]int64)
	for _, payment := range paidPayments {
		addMonthValue(&overview.RevenueByMonth, payment.CreatedAt, payment.Amount, chartStart)
		planRevenue[payment.PlanName] += payment.Amount
		periodRevenue[payment.BillingPeriod] += payment.Amount
		if !payment.CreatedAt.Before(monthStart) && !payment.CreatedAt.After(now) {
			if returning[payment.CustomerID] {
				overview.Renewals++
			} else {
				overview.NewSubscriptions++
			}
			returning[payment.CustomerID] = true
		}
	}
	overview.RevenueByPlan = namedMetrics(planRevenue)
	overview.RevenueByPeriod = namedMetrics(periodRevenue)

	recentCustomers, err := db.Table("customers").Select("id", "name", "email", "created_at").OrderByDesc("id").Limit(5).Get[RecentCustomer](ctx)
	if err != nil {
		return overview, err
	}
	overview.RecentCustomers = recentCustomers
	return overview, nil
}

func addMonthValue(metrics *[]MonthlyMetric, at time.Time, value int64, chartStart time.Time) {
	month := time.Date(at.Year(), at.Month(), 1, 0, 0, 0, 0, at.Location())
	index := (month.Year()-chartStart.Year())*12 + int(month.Month()-chartStart.Month())
	if index < 0 || index >= 12 {
		return
	}
	(*metrics)[index].Value += value
}

func emptyMonths(chartStart time.Time) []MonthlyMetric {
	metrics := make([]MonthlyMetric, 0, 12)
	for i := 0; i < 12; i++ {
		month := chartStart.AddDate(0, i, 0)
		metrics = append(metrics, MonthlyMetric{Month: month.Format("2006-01"), Label: month.Format("Jan")})
	}
	return metrics
}

func namedMetrics(values map[string]int64) []NamedMetric {
	metrics := make([]NamedMetric, 0, len(values))
	for name, value := range values {
		metrics = append(metrics, NamedMetric{Name: name, Value: value})
	}
	sort.Slice(metrics, func(i, j int) bool { return metrics[i].Value > metrics[j].Value })
	return metrics
}
