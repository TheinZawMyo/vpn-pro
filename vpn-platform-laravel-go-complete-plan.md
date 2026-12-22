# VPN Subscription & Management Platform

## Complete Product, Architecture & Development Plan

**Document version:** 2.0\
**Backend framework:** Laravel Go\
**Frontend:** Inertia.js + React + TypeScript + Tailwind CSS\
**Database:** PostgreSQL\
**Cache / queue / coordination:** Redis (where supported and
configured)\
**Initial VPN protocol:** WireGuard\
**Later protocol:** OpenVPN\
**Target regions:** Singapore, Japan, Thailand, United States

------------------------------------------------------------------------

## 1. Executive Summary

Build a branded, subscription-based VPN platform. Customers use familiar
third-party VPN clients (for example, WireGuard-compatible apps) while
the platform provides account management, subscriptions, device/profile
limits, configuration delivery, payments, support, and a customer
dashboard.

Administrators manage customers, plans, subscriptions, payments, VPN
regions, nodes, peer provisioning, service health, support, and reports.
A later release may add reseller accounts and white-label capabilities.

The architecture separates:

-   **Control plane:** Laravel Go web application, database, billing,
    entitlements, customer/admin portals, provisioning orchestration,
    and audit history.
-   **Data plane:** Regional VPN servers that carry customer traffic.
-   **Node agent:** A small Go service on each VPN server that accepts
    narrowly scoped, authenticated management commands from the control
    plane.

The control plane must never carry customer VPN traffic. VPN nodes must
continue forwarding established tunnels if the web dashboard is
temporarily unavailable, subject to subscription-expiry and revocation
policy.

## 2. Product Principles and Non-Goals

### Principles

1.  Third-party VPN clients are supported; a proprietary client is not
    required for MVP.
2.  A VPN profile/key pair is the unit counted for device limits. It is
    not reliable proof of a unique physical device.
3.  All subscription entitlements are checked server-side.
4.  Every peer provisioning and revocation operation is auditable and
    idempotent.
5.  VPN node management uses a narrow command API, never arbitrary shell
    execution.
6.  Sensitive configuration material is treated as a credential.
7.  Node health and capacity determine whether a location can be
    selected.
8.  Privacy promises must match actual logging, retention,
    hosting-provider, and legal practices.

### Non-goals for MVP

-   Building custom iOS, Android, Windows, or macOS VPN clients.
-   Guaranteeing that a profile cannot be copied to another device.
-   Claiming perfect real-time connection detection from WireGuard.
-   Launching every country or protocol before operational readiness.
-   Implementing multi-tenant white-label reselling before the core
    subscription lifecycle is stable.

## 3. Technology Stack

  -----------------------------------------------------------------------
  Layer                   Technology              Responsibility
  ----------------------- ----------------------- -----------------------
  Backend                 Laravel Go              Routing, middleware,
                                                  sessions, auth,
                                                  validation, models,
                                                  migrations, queues,
                                                  notifications,
                                                  workflows

  Web UI bridge           Inertia.js (built into  Server-driven page
                          Laravel Go)             props and SPA
                                                  navigation

  Frontend                React + TypeScript      Customer and admin
                                                  pages

  Styling                 Tailwind CSS            Responsive UI

  Build                   Vite                    Frontend assets

  Database                PostgreSQL              Transactional platform
                                                  data

  Cache / coordination    Redis                   Cache, rate limits,
                                                  short-lived locks,
                                                  queue backend if
                                                  selected

  VPN                     WireGuard               Initial tunnel protocol

  Node management         Go node agent           Peer lifecycle, health,
                                                  metrics, reconciliation

  Later VPN protocol      OpenVPN                 Additional client
                                                  compatibility

  Infrastructure          Ubuntu LTS VPS          App and regional VPN
                                                  nodes

  Provisioning            Ansible + cloud-init    Repeatable server setup

  Metrics                 Prometheus + Grafana    Node and application
                                                  observability

  Logs                    Structured JSON logs +  Operational
                          central collection      troubleshooting

  CI/CD                   Git-based pipeline      Test, build, deploy,
                                                  rollback
  -----------------------------------------------------------------------

### Laravel Go implementation notes

-   Use Laravel Go for the **control-plane web application**. Do not
    substitute Laravel PHP in this design.
-   Use the framework's built-in Inertia integration with React,
    TypeScript, Tailwind, and Vite.
-   Organize routes in the framework's web and API route files; keep
    route declarations thin and place domain logic in
    application/service packages.
-   Use typed Go structs for models, request data, jobs, and service
    boundaries.
-   Use database migrations checked into source control.
-   Use framework authentication, authorization, validation, queue,
    notification, and testing facilities where they fit the installed
    version.
-   Use `context.Context` through database and service operations;
    define clear transaction boundaries.
-   Keep the exact Laravel Go release/commit pinned in `go.mod` and the
    build pipeline. The framework is in beta; pre-1.0 APIs may change.
    Do not update it automatically in production.
-   Before implementation, verify each required capability against the
    exact pinned version. If a feature is absent or changes, implement
    behind a small application interface rather than coupling business
    logic to unstable internals.

Official references: - https://laravel.com/go/docs -
https://laravel.com/go/docs/inertia -
https://laravel.com/go/docs/routing -
https://laravel.com/go/docs/main/queues

## 4. System Architecture

``` text
 Customer browser
       |
       | HTTPS
       v
+----------------------------------------------------+
| Laravel Go Control Plane                           |
|                                                    |
| Inertia + React customer portal / admin portal     |
| Auth / RBAC / Plans / Subscriptions / Payments     |
| Device & profile lifecycle / Support / Audit       |
| Provisioning orchestrator / Node registry          |
+-------------------------+--------------------------+
                          |
              +-----------+-----------+
              |                       |
              v                       v
        PostgreSQL                 Redis
        source of truth            cache / locks /
                                   queue (if enabled)
              |
              v
       Queue workers / scheduled jobs
              |
       Signed, idempotent commands
              |
       +------+----------+----------+----------+
       |                 |          |          |
       v                 v          v          v
   SG VPN node       JP VPN node  TH VPN node  US VPN node
   WireGuard         WireGuard    WireGuard    WireGuard
   Go node agent     Go agent     Go agent     Go agent
       ^                 ^          ^          ^
       +-----------------+----------+----------+
                    health / counters /
                    command results

 Customer device -- encrypted WireGuard tunnel --> VPN node --> Internet
```

### 4.1 Control-plane responsibilities

-   Customer registration, login, sessions, MFA, and account profile.
-   Admin and reseller authorization.
-   Product plans, prices, subscriptions, renewals, and entitlements.
-   Payment intents, provider callbacks, receipts, refunds, and
    reconciliation.
-   Device/profile registration and device-slot enforcement.
-   Region and node selection.
-   Provisioning command creation, dispatch, retries, and
    reconciliation.
-   Customer/admin Inertia pages.
-   Notifications, support tickets, reports, and audit logs.

### 4.2 VPN data-plane responsibilities

-   Terminate WireGuard tunnels and forward traffic.
-   Apply peer address and routing rules.
-   Enforce peer removal/revocation at the VPN layer.
-   Report health, interface state, peer counters, and capacity metrics.
-   Keep management ports private; expose only the node-agent endpoint
    to the control plane or a private management network.

### 4.3 Node agent responsibilities

-   Authenticate the control plane using mTLS or an equivalent strong
    machine identity.
-   Accept only versioned, allowlisted command types.
-   Validate command ID, timestamp, expiry, signature, and replay
    protection.
-   Create, update, disable, and remove WireGuard peers.
-   Return structured operation results.
-   Publish heartbeats and metrics.
-   Reconcile actual node configuration with desired state.
-   Never expose arbitrary command execution, shell access, filesystem
    browsing, or unrestricted privileged APIs.

Run the network-facing agent unprivileged where possible. Use a narrowly
scoped privileged helper or service interface for the minimum operations
required to change WireGuard state. Restrict the helper to validated
inputs and fixed operations.

## 5. Deployment Topology

### 5.1 Initial MVP

Start with:

-   One control-plane application deployment.
-   One PostgreSQL primary with automated backups.
-   One Redis deployment if required by selected queue/cache features.
-   One staging environment.
-   One or two VPN nodes in legally approved, operationally suitable
    regions.
-   A separate node agent on every VPN node.

Do not purchase four regional VPN servers merely to make the country
selector look complete. Add a region only after network quality,
provider terms, legal requirements, and support procedures have been
checked.

### 5.2 Target regional layout

  Region          Suggested initial label   Release
  --------------- ------------------------- ---------------
  Singapore       Singapore                 MVP candidate
  Japan           Japan                     Release 2
  Thailand        Thailand                  Release 2
  United States   United States             Release 2

A true regional exit IP requires a VPN server in that region. A
control-plane server in one country does not create exits in other
countries.

### 5.3 Network boundaries

-   Public Internet: customer HTTPS and VPN tunnel ports only.
-   Control plane: HTTPS behind a reverse proxy/load balancer.
-   Database: private network only; never public.
-   Redis: private network only; require authentication and TLS where
    supported.
-   Node management: private network or strict firewall allowlist; mTLS.
-   VPN nodes: expose only required WireGuard UDP port(s), SSH
    restricted to operator access, and node-agent management port on the
    private management network.
-   Do not expose PostgreSQL, Redis, metrics exporters, or node-agent
    administration to the public Internet.

## 6. Roles and Permissions

  -----------------------------------------------------------------------
  Role                                Scope
  ----------------------------------- -----------------------------------
  Platform Owner                      All platform settings, security,
                                      staff, billing, and operations

  Super Admin                         Platform-wide customer, plan,
                                      subscription, and node
                                      administration

  Operations Admin                    Node health, maintenance, peer
                                      lifecycle, capacity

  Finance Admin                       Payments, refunds, invoices,
                                      financial reports

  Support Agent                       Customer lookup, tickets, limited
                                      pre-approved account actions

  Reseller                            Only their own customers, assigned
                                      plans, and reseller reports

  Customer                            Own profile, subscription, devices,
                                      configurations, payments, tickets

  Auditor                             Read-only access to explicitly
                                      permitted records and audit trails
  -----------------------------------------------------------------------

Requirements:

-   Enforce authorization on the server for every action.
-   Apply least privilege; avoid a single all-powerful staff role for
    routine work.
-   Require MFA for privileged accounts.
-   Log sensitive admin actions with actor, target, timestamp, reason,
    and before/after values where safe.
-   Require re-authentication for high-risk actions such as changing
    MFA, issuing refunds, or revoking all customer devices.
-   Resellers must never access other resellers' customers,
    platform-wide secrets, or unrestricted node controls.

## 7. Customer Portal

### 7.1 Account and authentication

-   Sign up, sign in, sign out.
-   Email verification and password reset.
-   Optional customer MFA.
-   Session and login-device management.
-   Login history and suspicious-login notifications.
-   Profile, language, and notification preferences.
-   Terms, privacy notice, and acceptable-use acceptance records.
-   Account deletion and data export request workflow, subject to legal
    retention duties.

### 7.2 Customer dashboard

Display:

-   Current plan, subscription state, start date, renewal date, and
    expiry.
-   Device/profile slots used and available.
-   Registered profiles and their statuses.
-   Available regions and maintenance notices.
-   Traffic usage only if the measurement and reset policy is defined.
-   Recent payments, invoices, support tickets, and account activity.
-   Service announcements.

Do not equate "profile exists" with "device is connected." Display
distinct states such as `pending`, `provisioned`, `recent_activity`,
`suspended`, `revoking`, and `revoked`. WireGuard does not provide a
definitive always-on connected/disconnected state; use recent handshake
and traffic observations with clear wording.

### 7.3 Plans and subscriptions

Support configurable billing periods:

-   Monthly
-   Quarterly
-   Semiannual
-   Annual

Subscription features:

-   Purchase and renewal.
-   Upgrade/downgrade rules.
-   Proration policy.
-   Grace period.
-   Cancellation and auto-renew where supported.
-   Pending, active, past-due, expired, suspended, cancelled, refunded
    states.
-   Renewal and expiry reminders.
-   Subscription history and receipts.

Plan entitlements must be data-driven:

-   Maximum active device profiles.
-   Allowed protocols.
-   Allowed countries/regions.
-   Optional traffic quota and reset period.
-   Optional fair-use policy.
-   Support tier.
-   Optional reseller eligibility.
-   Optional concurrency policy only if it can be measured and enforced
    reliably.

Store a snapshot of purchased entitlements on each subscription. Later
plan edits must not silently change an already-paid term.

### 7.4 Device/profile management

Customer actions:

-   Create a profile and give it a friendly name (e.g. iPhone, Windows
    laptop).
-   Select an eligible protocol and region.
-   View creation date, last config retrieval, recent activity, and
    status.
-   Rename a profile.
-   Revoke a profile.
-   Replace a lost device/profile.
-   View remaining slots.
-   Request a limit increase through support.

Admin actions:

-   Set plan-level profile limits.
-   Override a subscription's limit with a reason.
-   Search profiles by customer, region, node, and status.
-   Suspend or revoke one or all profiles.
-   View provisioning and revocation history.

#### Device-limit definition

For WireGuard, count one independently provisioned peer/key pair as one
device slot. This is a **profile limit**, not guaranteed physical-device
detection. A customer can copy a configuration to another device; the
platform cannot reliably prevent that with a standard third-party
client.

#### Atomic slot reservation flow

1.  Customer submits a create-profile request with an idempotency key.
2.  Begin a database transaction.
3.  Lock the subscription/entitlement row (or use a proven atomic
    reservation mechanism).
4.  Confirm subscription is active and region/protocol are allowed.
5.  Count active plus pending/reserved profiles.
6.  Reject if the plan limit would be exceeded.
7.  Create a `pending` profile and reserve the slot.
8.  Commit the transaction.
9.  Dispatch a provisioning command to the selected node.
10. Mark `active` only after the node confirms installation.
11. On failure, mark the operation failed and release the reservation
    safely.
12. On revocation, send an idempotent remove command; mark the profile
    revoked after confirmation or after a clearly defined
    compensating/reconciliation process.

Never rely on a frontend count to enforce device limits. Test
simultaneous requests to ensure two concurrent requests cannot consume
the final slot.

### 7.5 VPN configuration centre

For WireGuard:

-   Generate the client key pair on the client where the chosen UX
    allows it.
-   Send the public key to the control plane; do not upload or store the
    private key.
-   Store the server-side peer public key, assigned tunnel IP, node,
    profile ID, and policy metadata.
-   Display a QR code and downloadable `.conf` only through an
    authenticated flow.
-   Use `Cache-Control: no-store` for sensitive configuration responses.
-   Do not include private keys in logs, analytics, error reports, or
    support screenshots.
-   Provide revoke-and-regenerate instructions.

If server-side config generation is unavoidable, handle client
private-key material transiently, avoid persistence, redact it from
logs, and document the risk. Treat QR codes and config files as
credentials.

For OpenVPN in a later release:

-   Issue unique client certificates/credentials.
-   Support certificate rotation and revocation.
-   Protect `.ovpn` downloads.
-   Provide recovery and replacement flows.
-   Test compatibility with named official clients and supported OS
    versions.

A WireGuard profile cannot be imported into OpenVPN Connect. Each
protocol needs its own compatible configuration and client instructions.

### 7.6 Region and server selection

-   List country, verified city (if known), protocol, status, and
    maintenance state.
-   Show approximate latency only when measured from a meaningful probe
    location.
-   Show load/capacity only when the metric is consistent and current.
-   Allow automatic assignment or customer selection according to plan.
-   Do not assign nodes that are unhealthy, draining, under maintenance,
    or over configured capacity.
-   Use capacity-aware selection with a fallback policy.
-   Avoid promising exact geolocation beyond the address provider's
    actual registration/geolocation data.

### 7.7 Billing and payments

-   Checkout and payment status.
-   Payment history and receipt/invoice pages.
-   Promo codes and discounts.
-   Manual payment verification if needed for the launch market.
-   Refund request workflow.
-   Provider webhook signature validation.
-   Idempotent payment processing and reconciliation.
-   Currency and exchange-rate policy if multiple currencies are
    accepted.
-   Never store raw card number or CVV.
-   Separate `initiated`, `pending`, `paid`, `failed`, `refunded`,
    `partially_refunded`, and `disputed` states.

Payment success must be confirmed by a trusted provider callback or a
verified manual process, not by trusting a browser redirect.

### 7.8 Notifications

-   Subscription created, renewed, expiring, and expired.
-   Payment success/failure.
-   New profile provisioned.
-   Profile revoked or suspended.
-   Node maintenance and service incidents.
-   Security/login alerts.
-   Email and in-dashboard channels initially; add SMS or messaging
    channels only after consent and provider review.

### 7.9 Support centre

-   Ticket creation and categories.
-   Priority and status.
-   Customer/admin conversation history.
-   Attachments with type/size validation and malware scanning where
    practical.
-   Staff assignment.
-   Internal notes hidden from customers.
-   FAQ and setup guides.
-   Ticket activity audit.

## 8. Admin Dashboard

### 8.1 Overview

KPIs:

-   Total customers and active subscribers.
-   New subscriptions and renewals.
-   Expiring subscriptions.
-   MRR with a documented calculation.
-   Revenue by period, plan, and reseller.
-   Active, pending, and revoked profiles.
-   Nodes online, degraded, offline, or in maintenance.
-   Traffic in/out and node capacity.
-   Payment failures, refunds, and open tickets.

Charts:

-   New customers over time.
-   Active subscriptions and churn.
-   Revenue by plan and reseller.
-   Traffic and bandwidth by node/region.
-   Provisioning failures and node incidents.

### 8.2 Customer management

-   Search by customer ID, email, name, subscription, or profile.
-   View account, subscription, payment, profile, and ticket history.
-   Suspend/unsuspend with mandatory reason.
-   Revoke sessions.
-   Adjust subscription dates/entitlements with permission and reason.
-   Add internal notes.
-   Export only authorized records.
-   Never show private keys in normal admin screens.

### 8.3 Plan management

Fields:

-   Name, description, visibility, active state.
-   Price, currency, and billing period.
-   Profile/device limit.
-   Allowed protocols and regions.
-   Traffic quota and reset policy, if offered.
-   Fair-use policy.
-   Support tier.
-   Effective date and version.

Rules:

-   Existing subscriptions retain their purchased entitlement snapshot.
-   Price changes apply to new purchases unless a migration is
    explicitly approved.
-   All plan limits are validated on the backend.

### 8.4 Subscription management

-   Search/filter by status, plan, customer, date, and reseller.
-   Create manual/comped subscriptions with permission and audit reason.
-   Extend, suspend, resume, cancel, or expire subscriptions.
-   Override profile limits within platform policy.
-   View payment and entitlement history.
-   Preview changes before applying them.
-   Bulk operations require confirmation, limits, and audit records.

### 8.5 VPN node management

Node fields:

-   Node ID and display name.
-   Country, region, city, provider, and public endpoint.
-   Management endpoint and machine identity reference.
-   Protocols and interface names.
-   Tunnel subnet and address allocation range.
-   Capacity thresholds.
-   Current health, load, and maintenance status.
-   Agent version and last heartbeat.
-   Provisioning/reconciliation status.

Actions:

-   Register and validate node.
-   Enable/disable scheduling.
-   Put node into maintenance/draining mode.
-   Update capacity thresholds.
-   Rotate node credentials.
-   View peer count and traffic counters.
-   Inspect command history and failures.
-   Trigger safe reconciliation.
-   Never expose arbitrary shell execution from the dashboard.

### 8.6 Protocol management

-   Enable/disable a protocol globally or per region.
-   Manage protocol-specific port and configuration templates.
-   Manage client setup documentation.
-   Track compatibility tests by client and OS.
-   Maintain certificate lifecycle for OpenVPN when introduced.

### 8.7 Finance

-   Payments, refunds, disputes, and manual verification.
-   Revenue summaries and exports.
-   Payment provider settings with secrets stored outside ordinary
    database display.
-   Webhook event history and replay-safe reconciliation.
-   Invoice/receipt templates and numbering policy.

### 8.8 Reseller management (Release 2)

-   Create and suspend reseller accounts.
-   Assign plans and price lists.
-   Set commission or wholesale pricing model.
-   Set maximum customer/profile limits.
-   Track reseller-owned customers and subscriptions.
-   Reseller balance/settlement reports if applicable.
-   Strict tenant scoping: a reseller can access only their own customer
    records.
-   Record every manual adjustment and settlement.

### 8.9 Support, announcements, and audit

-   Ticket queues, assignment, internal notes, and canned replies.
-   Publish service announcements and maintenance notices.
-   Search immutable audit events.
-   Export operational reports with access controls.
-   Keep security/audit retention separate from product analytics
    retention.

## 9. Domain Model and Database Design

Use PostgreSQL as the source of truth. Use UUIDs or ULIDs for externally
exposed identifiers; keep internal foreign keys consistent. Store
timestamps in UTC and convert to the customer's display timezone at the
UI boundary.

Suggested tables:

### Identity and authorization

-   `users`
-   `user_profiles`
-   `sessions` (or framework-managed equivalent)
-   `roles`
-   `permissions`
-   `role_permissions`
-   `user_roles`
-   `mfa_methods`
-   `login_events`

### Catalogue and billing

-   `plans`
-   `plan_versions`
-   `plan_entitlements`
-   `subscriptions`
-   `subscription_entitlement_snapshots`
-   `subscription_events`
-   `payments`
-   `payment_provider_events`
-   `refunds`
-   `invoices`
-   `coupons`
-   `coupon_redemptions`

### VPN inventory and provisioning

-   `regions`
-   `vpn_nodes`
-   `node_protocols`
-   `node_heartbeats`
-   `node_metrics_snapshots`
-   `vpn_profiles`
-   `vpn_peers`
-   `ip_allocations`
-   `provisioning_commands`
-   `provisioning_attempts`
-   `node_reconciliation_runs`

### Customer operations

-   `notifications`
-   `notification_preferences`
-   `support_tickets`
-   `support_messages`
-   `support_attachments`
-   `announcements`
-   `audit_logs`

### Reseller (Release 2)

-   `resellers`
-   `reseller_customers`
-   `reseller_plan_prices`
-   `reseller_commissions`
-   `reseller_settlements`

### Important data rules

-   Unique public key per WireGuard peer (at least within the relevant
    key scope).
-   Unique tunnel IP per node/interface allocation range.
-   Unique provider transaction/event ID for webhook idempotency.
-   Unique idempotency key for provisioning operations.
-   Foreign keys and indexes for customer, subscription, node, profile
    status, and time-based reporting.
-   Use database constraints in addition to application validation.
-   Do not store WireGuard client private keys.
-   Store secrets in a secret manager or encrypted secret store, not
    plaintext columns.
-   Keep audit events append-only for normal application roles.

## 10. Core Business Workflows

### 10.1 Purchase subscription

1.  Customer selects plan and billing term.
2.  Backend calculates price and creates a pending payment.
3.  Customer pays through the selected provider.
4.  Provider sends a signed callback.
5.  Backend verifies signature, amount, currency, merchant reference,
    and event uniqueness.
6.  Payment becomes paid.
7.  Subscription is activated with an entitlement snapshot.
8.  Customer receives confirmation.
9.  Renewal/expiry jobs are scheduled or derived from subscription
    timestamps.

### 10.2 Provision a WireGuard profile

1.  Customer selects a permitted region.
2.  Backend checks subscription and entitlements.
3.  Backend atomically reserves a profile slot.
4.  Backend selects a healthy node with available capacity.
5.  Backend allocates a unique tunnel IP.
6.  Client generates a key pair and submits the public key.
7.  Backend creates a pending peer and a provisioning command.
8.  Command dispatcher sends a signed, idempotent request to the node
    agent.
9.  Agent applies the peer and reports the result.
10. Backend marks the profile provisioned and returns the client
    configuration payload.
11. All transitions are recorded.

If the agent times out, do not blindly create a second peer.
Query/reconcile by command ID and peer identity before retrying.

### 10.3 Revoke a profile

1.  Customer/admin requests revocation.
2.  Backend marks profile `revoking` and blocks new config retrieval.
3.  Backend sends an idempotent remove command.
4.  Agent removes the peer and confirms.
5.  Backend releases the tunnel IP and device slot.
6.  Profile becomes `revoked`; history remains.
7.  If the node is offline, keep the operation pending, retry safely,
    and alert operations. Define a policy for subscription expiry while
    a node is unreachable.

### 10.4 Subscription expiry

-   A scheduled job identifies subscriptions that have expired or passed
    grace.
-   Mark subscription expired/suspended according to policy.
-   Block new profile creation and config retrieval immediately.
-   Dispatch peer revocation commands to all assigned nodes.
-   Track incomplete revocations until confirmed.
-   Send customer notification.
-   Reconcile node state periodically to ensure stale peers do not
    remain.

### 10.5 Node failure and maintenance

-   Heartbeat monitor detects missed heartbeats.
-   Mark node degraded/offline based on a documented threshold.
-   Stop assigning new profiles to the node.
-   Alert operations.
-   Existing customer tunnels may fail; do not claim seamless failover
    unless a tested design supports it.
-   For planned maintenance, drain the node, notify customers, and
    provision replacement profiles on healthy nodes if policy permits.

## 11. Laravel Go Application Structure

Keep domain code independent from framework-specific request/response
details where practical.

Illustrative structure (adapt to the generated Laravel Go application
and its actual conventions):

``` text
app/
  handlers/
    auth/
    dashboard/
    plans/
    subscriptions/
    profiles/
    regions/
    payments/
    admin/
    support/
  models/
  services/
    billing/
    subscriptions/
    entitlements/
    profiles/
    provisioning/
    nodeclient/
    payments/
    notifications/
  policies/
  jobs/
  events/
  mail/
  support/
routes/
  web.go
  api.go
resources/
  js/
    pages/
      Auth/
      Customer/
      Admin/
      Support/
    components/
    layouts/
    types/
database/
  migrations/
tests/
  feature/
  integration/
  unit/
```

This is a logical organization, not a claim that every folder is
generated by Laravel Go. Follow the exact directory layout of the pinned
starter project.

### Application boundaries

-   **Handlers:** Parse/validate input, authorize, call services, return
    Inertia or API responses.
-   **Services:** Own business rules and transactions.
-   **Models/repositories:** Database persistence and query composition.
-   **Jobs:** Retryable asynchronous work such as provisioning,
    notifications, expiry, and reconciliation.
-   **Node client:** Typed HTTP client for the node-agent protocol.
-   **Policies:** Centralized permission checks.
-   **Events:** Domain events for audit/notifications, not a substitute
    for durable state transitions.

Use Inertia for browser-facing customer/admin pages. Use JSON API routes
only where needed for machine clients, payment webhooks, node-agent
communication, or future mobile apps. Keep webhook and node routes
outside browser session/CSRF assumptions and protect them with their own
signature/authentication scheme.

## 12. Frontend Structure

``` text
resources/js/
  components/
    ui/
    forms/
    tables/
    charts/
    vpn/
  layouts/
    CustomerLayout.tsx
    AdminLayout.tsx
    AuthLayout.tsx
  pages/
    Auth/
    Customer/
      Dashboard.tsx
      Subscription/
      Devices/
      Configurations/
      Locations/
      Billing/
      Support/
      Settings/
    Admin/
      Dashboard.tsx
      Customers/
      Plans/
      Subscriptions/
      Nodes/
      Profiles/
      Payments/
      Resellers/
      Support/
      Reports/
      Settings/
  hooks/
  lib/
  types/
```

UI requirements:

-   Responsive desktop/mobile layouts.
-   Accessible forms, labels, focus states, and error messages.
-   Clear loading, empty, success, and failure states.
-   Never put secrets or private configuration material into analytics
    events.
-   Confirm destructive actions.
-   Show device-slot usage and explain profile-vs-physical-device
    limits.
-   Distinguish profile provisioning from recent VPN activity.

## 13. API and Route Design

Illustrative routes; align naming with the framework's route
conventions.

### Browser / Inertia routes

``` text
GET     /                       Public landing page
GET     /plans                  Plan catalogue
GET     /dashboard              Customer dashboard
GET     /dashboard/devices      Profile list
POST    /dashboard/devices      Create profile
PATCH   /dashboard/devices/{id} Rename profile
DELETE  /dashboard/devices/{id} Revoke profile
GET     /dashboard/configs/{id} Secure config retrieval
GET     /dashboard/billing      Payment and invoice history
GET     /dashboard/support     Customer tickets

GET     /admin                  Admin overview
GET     /admin/customers        Customer management
GET     /admin/plans            Plan management
GET     /admin/subscriptions    Subscription management
GET     /admin/nodes            Node management
GET     /admin/profiles         Profile management
GET     /admin/payments         Finance
GET     /admin/audit            Audit search
```

### Machine/API routes

``` text
POST    /api/webhooks/payments/{provider}
POST    /api/node/v1/heartbeat
POST    /api/node/v1/commands/{command_id}/result
GET     /api/node/v1/nodes/{node_id}/desired-state
POST    /api/internal/provisioning/{profile_id}/retry
```

Machine routes require separate authentication, signature verification,
timestamp validation, replay protection, and strict request-size/time
limits. Do not expose internal retry routes publicly without
authorization.

## 14. Node Agent Protocol

Define a versioned JSON or protobuf contract. Each command should
include:

-   `command_id`
-   `node_id`
-   `command_type`
-   `schema_version`
-   `issued_at`
-   `expires_at`
-   `idempotency_key`
-   `payload`
-   signature or authenticated transport context

Allowed command types:

-   `peer.create`
-   `peer.update`
-   `peer.disable`
-   `peer.revoke`
-   `node.status`
-   `node.reconcile`

Agent rules:

-   Reject unknown command types and unknown schema versions.
-   Reject expired commands and replayed command IDs.
-   Validate all IPs, public keys, interface names, and allowed ranges.
-   Enforce node-specific address pools.
-   Never accept shell strings or arbitrary file paths.
-   Return a stable result code and operation state.
-   Persist enough local operation state to make retries safe.
-   Send heartbeat with agent version, uptime, interface health, peer
    count, and coarse resource metrics.
-   Do not send customer browsing history or destination traffic
    metadata to the control plane.

## 15. Security and Privacy Requirements

### Application security

-   HTTPS everywhere.
-   Secure, HttpOnly, SameSite cookies.
-   CSRF protection on browser session routes.
-   Password hashing using the framework's supported secure
    password-hashing configuration.
-   MFA for administrators.
-   Rate limits on login, password reset, profile creation, and
    sensitive endpoints.
-   Strict input validation and output encoding.
-   Parameterized database queries.
-   Secrets outside source control.
-   Dependency scanning and pinned versions.
-   Admin IP allowlist where operationally practical.
-   Security headers and a restrictive Content Security Policy.

### Node security

-   Unique identity per node.
-   mTLS or equivalent strong authentication.
-   Private management network/firewall allowlist.
-   Least privilege and restricted helper operations.
-   Signed, expiring, idempotent commands.
-   Regular OS/kernel/WireGuard updates.
-   SSH keys only; disable password/root SSH login where feasible.
-   Separate operator access from application node-agent access.
-   No public metrics endpoint without authentication/network
    restriction.

### Privacy and logging

-   Decide exactly which operational logs are collected and for how
    long.
-   Minimize retention of IP addresses and other personal data.
-   Do not log private keys, full VPN configurations, passwords, session
    tokens, or payment secrets.
-   Do not claim "no logs" unless the technical architecture, hosting
    provider, incident process, and applicable law support that
    statement.
-   Publish an accurate privacy notice and retention schedule.
-   Restrict staff access to customer data and audit access.

### Legal and operational gate

Before selling or operating a commercial VPN service in each target
country, obtain qualified local legal advice. Confirm applicable
cybersecurity, telecommunications/service-provider, privacy, consumer,
payment, hosting-provider, sanctions, and acceptable-use obligations. Do
not assume that a technical deployment is automatically lawful. This
plan is an engineering blueprint, not legal advice.

## 16. Monitoring and Operations

### Application monitoring

-   Request rate, latency, error rate.
-   Database connection pool and slow queries.
-   Queue depth, job age, retries, and failures.
-   Payment webhook success/failure.
-   Provisioning command latency and failure rate.
-   Subscription expiry job completion.

### Node monitoring

-   Heartbeat age.
-   WireGuard interface status.
-   Peer count and handshake recency.
-   Inbound/outbound byte counters.
-   CPU, memory, disk, network throughput.
-   Packet drops and interface errors.
-   Node capacity and configured safety threshold.

### Alerts

-   Node offline/degraded.
-   Provisioning or revocation backlog.
-   Reconciliation mismatch.
-   Queue backlog or repeated job failures.
-   Payment callback verification failures.
-   Database backup failure.
-   Disk usage or resource saturation.
-   Certificate/credential expiry.

### Backups and recovery

-   Automated PostgreSQL backups and point-in-time recovery where
    available.
-   Encrypted off-site backup copies.
-   Redis persistence only according to the role Redis plays; never
    treat cache as the source of truth.
-   Back up application configuration and infrastructure definitions
    securely.
-   Test restore procedures on a schedule.
-   Document RPO/RTO targets and incident contacts.

## 17. Testing Strategy

### Unit tests

-   Plan entitlement calculation.
-   Subscription state transitions.
-   Device-slot reservation.
-   Node selection and capacity rules.
-   Payment amount/currency/signature validation.
-   Command signing, expiry, and idempotency.

### Integration tests

-   PostgreSQL migrations and transactions.
-   Queue dispatch and retry behavior.
-   Node-agent API authentication.
-   Provisioning and revocation against a test WireGuard node.
-   Payment provider sandbox callbacks.
-   Notification delivery.

### Concurrency tests

-   Multiple simultaneous profile requests when one slot remains.
-   Duplicate payment webhooks.
-   Duplicate provisioning commands.
-   Concurrent revoke and subscription-expiry operations.
-   Node timeout followed by retry/reconciliation.

### End-to-end tests

-   Register → buy plan → payment verified → subscription active.
-   Create profile → import into supported WireGuard client → establish
    tunnel.
-   Revoke profile → tunnel access removed.
-   Subscription expires → profiles revoked.
-   Admin suspends customer → new provisioning blocked.
-   Reseller sees only their own customers (Release 2).

### Operational acceptance

-   Restore database from backup.
-   Rotate node credentials.
-   Deploy and rollback application.
-   Drain and replace a VPN node.
-   Recover a failed provisioning operation without duplicate peers.

## 18. CI/CD and Environments

Environments:

-   Local development
-   Shared development/integration
-   Staging
-   Production

Pipeline:

1.  Format Go code and run static checks.
2.  Run unit and integration tests.
3.  Run frontend lint/type checks/build.
4.  Run dependency and secret scanning.
5.  Build immutable application artifact.
6.  Apply reviewed database migrations.
7.  Deploy to staging and run smoke tests.
8.  Promote the same artifact to production.
9.  Verify health checks and queue workers.
10. Keep a rollback plan; database migrations must be
    backward-compatible where possible.

Pin Go version, Laravel Go dependency version/commit, Node.js version,
and frontend package lockfile. Because Laravel Go is beta, framework
upgrades require a dedicated compatibility test and staging soak period.

## 19. Development Roadmap

### Phase 0 --- Technical validation

-   Pin Laravel Go version/commit.
-   Create a clean starter app using official installation instructions.
-   Verify Inertia React + TypeScript + Tailwind build.
-   Verify PostgreSQL migrations, authentication, authorization, queues,
    scheduler/workflows, and testing.
-   Build a small node-agent proof of concept.
-   Test one WireGuard node end-to-end.
-   Review legal/provider requirements for the first launch market.

**Exit criteria:** A customer can log in, and a test profile can be
provisioned and revoked on a test node through authenticated commands.

### Phase 1 --- Platform foundation

-   Project structure and CI.
-   Authentication, customer/admin roles, MFA for staff.
-   PostgreSQL schema and migrations.
-   Customer and admin layouts.
-   Audit logging.
-   Plan catalogue and subscription state model.

### Phase 2 --- WireGuard MVP

-   Node registry and agent identity.
-   Heartbeat and node health.
-   Public-key registration and IP allocation.
-   Atomic profile-slot reservation.
-   Provision/revoke workflows.
-   Config download and QR code.
-   Customer device/profile pages.
-   Node reconciliation and alerts.

### Phase 3 --- Billing and launch readiness

-   One payment method or controlled manual verification.
-   Webhook verification and reconciliation.
-   Subscription activation, renewal, expiry, and reminders.
-   Admin finance pages.
-   Support centre and service announcements.
-   Backup/restore and incident runbooks.
-   Security review and load tests.

### Phase 4 --- First production region

-   Deploy first approved VPN node.
-   Capacity test and network-quality test.
-   Publish third-party client setup guides.
-   Limited beta customers.
-   Monitor support volume, provisioning failures, and node capacity.
-   Expand only after operational acceptance.

### Phase 5 --- Multi-region and commercial features

-   Add Japan, Thailand, and United States nodes as approved and
    justified.
-   Capacity-aware regional assignment.
-   OpenVPN support with certificate lifecycle.
-   Coupons, referrals, invoices, and additional payment methods.
-   Reseller accounts and reporting.

### Phase 6 --- Scale and optimization

-   Multi-node redundancy and planned migration workflows.
-   Advanced abuse prevention and rate limits.
-   Analytics and churn reporting.
-   Optional first-party clients only if they solve a real UX or
    security problem.
-   White-label reseller platform if business demand justifies the
    complexity.

## 20. MVP Acceptance Checklist

-   [ ] Laravel Go app builds reproducibly with a pinned version.
-   [ ] Inertia + React + TypeScript + Tailwind work in production
    build.
-   [ ] Customer registration, login, password reset, and email
    verification work.
-   [ ] Admin RBAC and MFA work.
-   [ ] Plans and subscription entitlements are configurable.
-   [ ] Payment state cannot be changed by an untrusted browser
    redirect.
-   [ ] One healthy WireGuard node can be registered.
-   [ ] Node agent uses authenticated, allowlisted, idempotent commands.
-   [ ] Customer can create and download a WireGuard profile.
-   [ ] Device/profile limit cannot be exceeded under concurrent
    requests.
-   [ ] Revoked profile is removed from the VPN node.
-   [ ] Expired subscription blocks new profile creation and triggers
    revocation.
-   [ ] Node failure prevents new assignments and raises an alert.
-   [ ] Private keys and configuration secrets are not logged or stored
    unnecessarily.
-   [ ] Backups can be restored.
-   [ ] Monitoring, alerts, support, and incident runbooks are ready.
-   [ ] Legal and hosting-provider reviews are complete for the launch
    market.

## 21. Key Technical Decisions to Record Before Coding

1.  Exact Laravel Go beta version/commit and supported Go version.
2.  Whether the selected release's queue/cache drivers meet deployment
    needs.
3.  PostgreSQL version and backup/PITR strategy.
4.  Redis role: cache only, queue backend, distributed locks, or a
    subset.
5.  WireGuard address allocation model per node.
6.  Whether client keys are generated in the browser/client or by a
    trusted setup utility.
7.  Payment provider(s), currencies, webhook contracts, and manual
    verification policy.
8.  Subscription grace-period and expiry behavior when a node is
    unreachable.
9.  Traffic quota measurement and reset policy, if any.
10. First launch country, hosting provider, legal requirements, and
    support coverage.

------------------------------------------------------------------------

## Final Architecture Recommendation

Use **Laravel Go as the single control-plane web application** with its
built-in Inertia integration, React, TypeScript, and Tailwind. Keep
PostgreSQL as the source of truth. Add Redis only for the
cache/queue/coordination functions actually selected. Run a **separate,
minimal Go node agent** on every WireGuard server. Start with WireGuard
and one or two operationally validated regions; add more countries,
OpenVPN, and reseller functionality only after the MVP is stable.

This keeps customer/business logic centralized while isolating
privileged VPN-node operations behind a small, auditable service.
