import { Form, Link } from '@inertiajs/react';
import AdminLayout from '../../layouts/AdminLayout';

interface User { name: string; email: string }
interface Customer { name: string; email: string }
interface Subscription {
    id: number;
    plan: string;
	billing_period: string;
    duration_months: number;
    amount: number;
    currency: string;
	max_profiles: number;
	grace_period_days: number;
    status: string;
    starts_at: string;
    ends_at: string | null;
    customer?: Customer | null;
}
interface Props { subscriptions: Subscription[]; user: User }

export default function Subscriptions({ subscriptions, user }: Props) {
    const field = 'h-9 w-full rounded-md border border-slate-200 bg-white px-2.5 text-xs outline-none focus:border-emerald-700';

    return <AdminLayout title="Subscriptions" section="Subscriptions" user={user}><section className="rounded-xl border border-emerald-200 bg-emerald-50 p-5"><h2 className="text-sm font-semibold text-emerald-950">Subscriptions start after payment approval</h2><p className="mt-1 text-xs text-emerald-900">Customers submit an MMK transfer reference from their dashboard. Verify the transfer in Payment review before the system creates a subscription.</p><Link href="/admin/payments" className="mt-3 inline-block text-xs font-semibold text-emerald-900 underline">Review payments →</Link></section>
                    <section className="overflow-hidden rounded-xl border border-slate-200 bg-white">
                        <div className="border-b border-slate-100 px-5 py-4"><h2 className="text-sm font-semibold">Subscription history</h2><p className="mt-1 text-xs text-slate-500">{subscriptions.length} record{subscriptions.length === 1 ? '' : 's'} · Plan and entitlement snapshots stay attached to each term.</p></div>
                        {subscriptions.length === 0 ? <div className="grid min-h-40 place-items-center text-xs text-slate-400">No subscriptions yet. Create one above.</div> : <div className="divide-y divide-slate-100">{subscriptions.map(subscription => <div key={subscription.id} className="grid gap-3 px-5 py-4 xl:grid-cols-[minmax(130px,1fr)_minmax(170px,1.2fr)_90px_130px_120px_auto] xl:items-center">
                            <div className="min-w-0"><p className="truncate text-xs font-semibold">{subscription.customer?.name ?? 'Customer unavailable'}</p><p className="truncate text-[11px] text-slate-400">{subscription.customer?.email ?? '—'}</p></div>
                            <Form action={`/admin/subscriptions/${subscription.id}`} method="put" className="contents">
                                <label className="text-[10px] text-slate-400">Status<select name="status" defaultValue={subscription.status} className={`${field} mt-1`}><StatusOptions allowActive={subscription.status === 'active'} /></select></label>
                                <button className="h-9 rounded-md border border-slate-200 px-3 text-xs font-medium text-slate-600 hover:bg-slate-50">Save state</button>
                            </Form>
                            <Form action={`/admin/subscriptions/${subscription.id}`} method="delete"><button className="text-xs text-red-600 hover:text-red-700">Cancel term</button></Form>
                            <p className="text-[10px] text-slate-400">{periodLabel(subscription.billing_period)} · {subscription.max_profiles} profiles · ends {subscription.ends_at ? new Date(subscription.ends_at).toLocaleDateString() : '—'}</p>
                        </div>)}</div>}
                    </section></AdminLayout>;
}

function periodLabel(period: string) {
    return ({ monthly: 'Monthly', quarterly: 'Quarterly', semiannual: 'Semiannual', annual: 'Annual' } as Record<string, string>)[period] ?? period;
}

function StatusOptions({ allowActive }: { allowActive: boolean }) {
    return <><option value="pending">Pending</option>{allowActive && <option value="active">Active</option>}<option value="past_due">Past due</option><option value="expired">Expired</option><option value="suspended">Suspended</option><option value="cancelled">Cancelled</option><option value="refunded">Refunded</option></>;
}
