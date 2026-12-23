package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_21_000000_add_is_admin_to_users_table", Run: addIsAdminToUsersTable},
	{Name: "2026_12_21_000001_create_customers_table", Run: createCustomersTable},
	{Name: "2026_12_21_000002_create_subscriptions_table", Run: createSubscriptionsTable},
	{Name: "2026_12_21_000003_create_access_keys_table", Run: createAccessKeysTable},
	{Name: "2026_12_21_000004_add_duration_months_to_subscriptions_table", Run: addDurationMonthsToSubscriptionsTable},
	{Name: "2026_12_21_000005_create_subscription_plans_table", Run: createSubscriptionPlansTable},
	{Name: "2026_12_22_000000_add_role_to_users_table", Run: addRoleToUsersTable},
	{Name: "2026_12_22_000001_add_user_id_to_customers_table", Run: addUserIDToCustomersTable},
	{Name: "2026_12_22_000002_add_account_preferences_to_users_table", Run: addAccountPreferencesToUsersTable},
	{Name: "2026_12_22_000003_add_profile_limits_to_plans_and_subscriptions", Run: addProfileLimitsToPlansAndSubscriptions},
	{Name: "2026_12_22_000004_add_subscription_lifecycle_entitlements", Run: addSubscriptionLifecycleEntitlements},
	{Name: "2026_12_22_000005_add_profile_lifecycle_and_limit_requests", Run: addProfileLifecycleAndLimitRequests},
	{Name: "2026_12_22_000006_create_vpn_nodes_table", Run: createVPNNodesTable},
	{Name: "2026_12_22_000007_create_payments_table", Run: createPaymentsTable},
	{Name: "2026_12_22_000008_add_plan_presentation_and_customer_controls", Run: addPlanPresentationAndCustomerControls},
	{Name: "2026_12_22_000009_create_subscription_admin_events", Run: createSubscriptionAdminEvents},
	{Name: "2026_12_23_000001_create_support_tickets_table", Run: createSupportTicketsTable},
	{Name: "2026_12_23_000002_create_support_messages_table", Run: createSupportMessagesTable},
	{Name: "2026_12_23_000003_create_announcements_table", Run: createAnnouncementsTable},
	{Name: "2026_12_23_000004_create_audit_logs_table", Run: createAuditLogsTable},
	{Name: "2026_12_24_000001_add_provider_payment_processing", Run: addProviderPaymentProcessing},
	{Name: "2026_12_24_000002_add_wireguard_provisioning", Run: addWireGuardProvisioning},
	{Name: "2026_12_24_000003_make_subscription_event_actor_nullable", Run: makeSubscriptionEventActorNullable},
}
