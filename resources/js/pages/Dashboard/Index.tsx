import { Form, Link } from '@inertiajs/react';
import AdminLayout from '../../layouts/AdminLayout';

interface User { name: string; email: string }
interface MonthlyMetric { month: string; label: string; value: number }
interface NamedMetric { name: string; value: number }
interface CapacityMetric { region: string; allocated: number; capacity: number; nodes: number }
interface RecentCustomer { id: number; name: string; email: string; created_at: string }
interface Overview {
    total_customers: number;
    active_subscribers: number;
    new_subscriptions: number;
    renewals: number;
    expiring_subscriptions: number;
    cancellations_last_30_days: number;
    mrr: number;
    active_profiles: number;
    pending_profiles: number;
    revoked_profiles: number;
    online_nodes: number;
    degraded_nodes: number;
    offline_nodes: number;
    maintenance_nodes: number;
    allocated_capacity: number;
    total_capacity: number;
    pending_payments: number;
    failed_payments: number;
    refunds: number;
    open_tickets: number | null;
    traffic_available: boolean;
    customers_by_month: MonthlyMetric[];
    subscriptions_by_month: MonthlyMetric[];
    cancellations_by_month: MonthlyMetric[];
    revenue_by_month: MonthlyMetric[];
    revenue_by_plan: NamedMetric[];
    revenue_by_period: NamedMetric[];
    capacity_by_region: CapacityMetric[];
    recent_customers: RecentCustomer[];
}
interface Props { user: User; overview: Overview }

export default function Dashboard({ user, overview }: Props) {
    return <AdminLayout title="Dashboard" section="Overview" user={user}>
                <div><h2 className="text-[26px] font-semibold tracking-tight">Good to see you, {user.name.split(' ')[0]}</h2><p className="mt-1 text-sm text-slate-500">Current service and payment overview, updated when this page loads.</p></div>
                <p className="rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-xs text-amber-800">Node health is operator-managed until heartbeat monitoring is connected.</p>
                <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
                    <KPI title="Total customers" value={number(overview.total_customers)} detail="Registered customer records" />
                    <KPI title="Active subscribers" value={number(overview.active_subscribers)} detail={`${overview.expiring_subscriptions} expire within 7 days`} href="/admin/subscriptions" />
                    <KPI title="Monthly recurring revenue" value={money(overview.mrr)} detail="Active subscription amount ÷ term months" />
                    <KPI title="Payment review queue" value={number(overview.pending_payments)} detail={`${overview.failed_payments} failed · ${overview.refunds} refunded`} href="/admin/payments" />
                </div>
                <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
                    <KPI title="New subscriptions · this month" value={number(overview.new_subscriptions)} detail={`${overview.renewals} repeat-customer payments approved this month`} href="/admin/subscriptions" />
                    <KPI title="Profile states" value={`${overview.active_profiles} active`} detail={`${overview.pending_profiles} pending · ${overview.revoked_profiles} revoked`} href="/admin/profiles" />
                    <KPI title="VPN nodes" value={`${overview.online_nodes} healthy`} detail={`${overview.degraded_nodes} degraded · ${overview.offline_nodes} offline · ${overview.maintenance_nodes} draining/maintenance`} href="/admin/nodes" />
                    <KPI title="Allocated node capacity" value={`${number(overview.allocated_capacity)} / ${number(overview.total_capacity)}`} detail="Reserved profiles across configured nodes" href="/admin/nodes" />
                </div>
                <div className="grid gap-5 xl:grid-cols-2">
                    <Chart title="New customers" subtitle="Monthly registrations · last 12 months" data={overview.customers_by_month} color="bg-emerald-600" />
                    <Chart title="Verified MMK revenue" subtitle="Approved manual payments · last 12 months" data={overview.revenue_by_month} color="bg-blue-600" format={money} />
                    <CompareChart title="Subscription activity" subtitle="Created subscriptions and cancellations by month" first={{ label: 'Created', data: overview.subscriptions_by_month, color: 'bg-emerald-600' }} second={{ label: 'Cancelled', data: overview.cancellations_by_month, color: 'bg-rose-500' }} />
                    <section className="rounded-xl border border-slate-200 bg-white p-5"><h3 className="text-sm font-semibold">Node capacity by region</h3><p className="mt-1 text-xs text-slate-400">Allocated profile slots against configured capacity</p>{overview.capacity_by_region.length === 0 ? <Empty>No node capacity has been configured.</Empty> : <div className="mt-5 space-y-4">{overview.capacity_by_region.map(item => <div key={item.region}><div className="mb-1 flex justify-between text-xs"><span className="font-medium">{item.region} <span className="font-normal text-slate-400">· {item.nodes} nodes</span></span><span className="text-slate-500">{item.allocated} / {item.capacity}</span></div><div className="h-2 overflow-hidden rounded-full bg-slate-100"><div className="h-full rounded-full bg-emerald-600" style={{ width: `${item.capacity ? Math.min(100, item.allocated / item.capacity * 100) : 0}%` }} /></div></div>)}</div>}</section>
                </div>
                <div className="grid gap-5 xl:grid-cols-2">
                    <NamedChart title="Verified revenue by plan" data={overview.revenue_by_plan} format={money} />
                    <NamedChart title="Verified revenue by billing period" data={overview.revenue_by_period} format={money} />
                </div>
                <section className="overflow-hidden rounded-xl border border-slate-200 bg-white"><div className="flex items-center justify-between border-b border-slate-100 px-5 py-4"><div><h3 className="text-sm font-semibold">Recent customers</h3><p className="mt-1 text-[11px] text-slate-400">Latest registered accounts</p></div><span className="text-xs text-slate-400">Showing {overview.recent_customers.length}</span></div>{overview.recent_customers.length === 0 ? <Empty>No customers have registered yet.</Empty> : <div className="divide-y divide-slate-100">{overview.recent_customers.map(customer => <div key={customer.id} className="flex flex-wrap items-center justify-between gap-2 px-5 py-3"><div><p className="text-xs font-semibold">{customer.name}</p><p className="mt-1 text-[11px] text-slate-500">{customer.email}</p></div><p className="text-[11px] text-slate-400">Joined {new Date(customer.created_at).toLocaleDateString()}</p></div>)}</div>}</section>
                <p className="rounded-lg border border-slate-200 bg-white px-4 py-3 text-xs leading-5 text-slate-500">Traffic in/out, node heartbeats and incidents, support tickets, reseller attribution, and historical active-subscriber snapshots are not connected yet, so they are omitted from these charts.</p>
    </AdminLayout>;
}

function KPI({ title, value, detail, href }: { title: string; value: string; detail: string; href?: string }) {
    const content = <><p className="text-xs font-medium text-slate-500">{title}</p><p className="mt-4 truncate text-2xl font-semibold tracking-tight">{value}</p><p className="mt-2 text-[11px] leading-4 text-slate-500">{detail}</p></>;
    return href ? <Link href={href} className="rounded-xl border border-slate-200 bg-white p-5 transition hover:border-emerald-300">{content}</Link> : <section className="rounded-xl border border-slate-200 bg-white p-5">{content}</section>;
}

function Chart({ title, subtitle, data, color, format = number }: { title: string; subtitle: string; data: MonthlyMetric[]; color: string; format?: (value: number) => string }) {
    const max = Math.max(...data.map(item => item.value), 1);
    return <section className="rounded-xl border border-slate-200 bg-white p-5"><h3 className="text-sm font-semibold">{title}</h3><p className="mt-1 text-xs text-slate-400">{subtitle}</p>{data.every(item => item.value === 0) ? <Empty>No records in this period.</Empty> : <div className="mt-5 grid h-48 grid-cols-12 items-end gap-2">{data.map(item => <div key={item.month} className="flex h-full min-w-0 flex-col items-center justify-end gap-2" title={`${item.label}: ${format(item.value)}`}><span className="hidden text-[9px] text-slate-500 sm:block">{item.value ? format(item.value) : ''}</span><div className={`w-full rounded-t ${color}`} style={{ height: `${Math.max(item.value > 0 ? 3 : 0, item.value / max * 100)}%` }} /><span className="text-[9px] text-slate-400">{item.label}</span></div>)}</div>}</section>;
}

function CompareChart({ title, subtitle, first, second }: { title: string; subtitle: string; first: { label: string; data: MonthlyMetric[]; color: string }; second: { label: string; data: MonthlyMetric[]; color: string } }) {
    const max = Math.max(...first.data.map(item => item.value), ...second.data.map(item => item.value), 1);
    return <section className="rounded-xl border border-slate-200 bg-white p-5"><div className="flex flex-wrap items-start justify-between gap-3"><div><h3 className="text-sm font-semibold">{title}</h3><p className="mt-1 text-xs text-slate-400">{subtitle}</p></div><div className="flex gap-3 text-[10px] text-slate-500"><span><i className={`mr-1 inline-block size-2 rounded-full ${first.color}`} />{first.label}</span><span><i className={`mr-1 inline-block size-2 rounded-full ${second.color}`} />{second.label}</span></div></div>{first.data.every(item => item.value === 0) && second.data.every(item => item.value === 0) ? <Empty>No records in this period.</Empty> : <div className="mt-5 grid h-48 grid-cols-12 items-end gap-2">{first.data.map((item, index) => <div key={item.month} className="flex h-full min-w-0 flex-col items-center justify-end gap-2"><div className="flex h-full w-full items-end justify-center gap-0.5"><div title={`${first.label}: ${item.value}`} className={`w-1/2 rounded-t ${first.color}`} style={{ height: `${Math.max(item.value ? 3 : 0, item.value / max * 100)}%` }} /><div title={`${second.label}: ${second.data[index]?.value ?? 0}`} className={`w-1/2 rounded-t ${second.color}`} style={{ height: `${Math.max(second.data[index]?.value ? 3 : 0, (second.data[index]?.value ?? 0) / max * 100)}%` }} /></div><span className="text-[9px] text-slate-400">{item.label}</span></div>)}</div>}</section>;
}

function NamedChart({ title, data, format = number }: { title: string; data: NamedMetric[]; format?: (value: number) => string }) {
    const max = Math.max(...data.map(item => item.value), 1);
    return <section className="rounded-xl border border-slate-200 bg-white p-5"><h3 className="text-sm font-semibold">{title}</h3>{data.length === 0 ? <Empty>No approved payments recorded.</Empty> : <div className="mt-5 space-y-4">{data.map(item => <div key={item.name}><div className="mb-1 flex justify-between gap-3 text-xs"><span className="truncate font-medium">{item.name}</span><span className="shrink-0 text-slate-500">{format(item.value)}</span></div><div className="h-2 overflow-hidden rounded-full bg-slate-100"><div className="h-full rounded-full bg-blue-600" style={{ width: `${Math.max(2, item.value / max * 100)}%` }} /></div></div>)}</div>}</section>;
}

function Empty({ children }: { children: string }) { return <p className="mt-5 rounded-lg bg-slate-50 px-4 py-7 text-center text-xs text-slate-400">{children}</p>; }
function number(value: number) { return new Intl.NumberFormat().format(value); }
function money(value: number) { return `${new Intl.NumberFormat().format(value)} MMK`; }
