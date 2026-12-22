import { Form, Link } from '@inertiajs/react';
import AdminLayout from '../../../layouts/AdminLayout';

interface User { id: number; name: string; email: string; suspended_at: string | null; suspension_reason?: string | null }
interface Customer { id: number; name: string; email: string; phone: string | null; notes: string | null; created_at: string; user?: User | null }
interface Subscription { id: number; plan: string; status: string; amount: number; currency: string; starts_at: string; ends_at: string | null; max_profiles: number }
interface Payment { id: number; plan_name: string; amount: number; currency: string; status: string; transaction_reference: string; created_at: string }
interface Profile { id: number; name: string; protocol: string; region_code: string; status: string; bytes_used: number; created_at: string }
interface Event { id: number; subscription_id: number; action: string; reason: string; details: string; created_at: string }
interface Props { customer: Customer; subscriptions: Subscription[]; payments: Payment[]; profiles: Profile[]; subscription_events: Event[]; user: User }

export default function CustomerShow({ customer, subscriptions, payments, profiles, subscription_events, user }: Props) {
    const box = 'rounded-xl border border-slate-200 bg-white p-5'; const field = 'h-9 w-full rounded-md border border-slate-200 px-3 text-xs';
    return <AdminLayout title="Customer record" section="Customers" user={user}>
        <Link href="/admin/customers" className="text-xs text-emerald-800">← Customer search</Link>
        <section className={`${box} mt-3`}><div className="flex flex-wrap items-start justify-between gap-4"><div><h2 className="text-lg font-semibold">{customer.name} <span className="text-sm font-normal text-slate-400">#{customer.id}</span></h2><p className="mt-1 text-xs text-slate-500">{customer.email} · {customer.phone ?? 'No phone'} · joined {new Date(customer.created_at).toLocaleDateString()}</p><p className="mt-2 text-xs">Account: <b className={customer.user?.suspended_at ? 'text-red-700' : 'text-emerald-700'}>{customer.user?.suspended_at ? 'Suspended' : 'Active'}</b> {customer.user?.suspension_reason}</p></div><a href={`/admin/customers/${customer.id}/export`} className="rounded-md border border-slate-200 px-3 py-2 text-xs">Export authorized record</a></div>
            {customer.user && <div className="mt-4 grid gap-3 border-t border-slate-100 pt-4 sm:grid-cols-3"><Form action={`/admin/customers/${customer.id}/suspension`} method="post" className="flex gap-2 sm:col-span-2"><input name="reason" required minLength={5} placeholder={customer.user.suspended_at ? 'Reason for unsuspending' : 'Suspension reason'} className={field} /><button className="shrink-0 rounded-md bg-amber-600 px-3 text-xs text-white">{customer.user.suspended_at ? 'Unsuspend' : 'Suspend'}</button></Form><Form action={`/admin/customers/${customer.id}/sessions/revoke`} method="post"><button className="h-9 w-full rounded-md border border-slate-200 px-3 text-xs">Revoke all sessions</button></Form></div>}</section>
        <section className={box}><h2 className="text-sm font-semibold">Internal notes</h2><pre className="mt-2 whitespace-pre-wrap text-xs text-slate-600">{customer.notes || 'No internal notes.'}</pre><Form action={`/admin/customers/${customer.id}/notes`} method="post" className="mt-3 flex gap-2"><input name="note" required minLength={2} maxLength={2000} placeholder="Add an internal note" className={field} /><button className="shrink-0 rounded-md border border-slate-200 px-3 text-xs">Add note</button></Form></section>
        <Rows title="Subscriptions" empty="No subscription records." rows={subscriptions.map(s => `#${s.id} · ${s.plan} · ${s.status} · ${s.amount.toLocaleString()} ${s.currency} · ${new Date(s.starts_at).toLocaleDateString()} to ${s.ends_at ? new Date(s.ends_at).toLocaleDateString() : 'no end'} · ${s.max_profiles} profiles`)} />
        <Rows title="Subscription change history" empty="No administrative subscription changes." rows={subscription_events.map(e => `#${e.subscription_id} · ${e.action} · ${e.details} · ${e.reason} · ${new Date(e.created_at).toLocaleString()}`)} />
        <Rows title="Payments" empty="No payments." rows={payments.map(p => `#${p.id} · ${p.plan_name} · ${p.amount.toLocaleString()} ${p.currency} · ${p.status} · reference ${p.transaction_reference} · ${new Date(p.created_at).toLocaleString()}`)} />
        <Rows title="Profiles" empty="No profiles." rows={profiles.map(p => `#${p.id} · ${p.name} · ${p.protocol}/${p.region_code} · ${p.status} · ${p.bytes_used.toLocaleString()} bytes · created ${new Date(p.created_at).toLocaleDateString()}`)} />
        <p className="text-xs text-slate-400">Support ticket history is unavailable because ticket records are not connected in this application.</p>
    </AdminLayout>;
}

function Rows({ title, empty, rows }: { title: string; empty: string; rows: string[] }) { return <section className="overflow-hidden rounded-xl border border-slate-200 bg-white"><h2 className="border-b border-slate-100 px-5 py-4 text-sm font-semibold">{title}</h2>{rows.length ? <div className="divide-y divide-slate-100">{rows.map((row, i) => <p key={i} className="px-5 py-3 text-xs text-slate-600">{row}</p>)}</div> : <p className="px-5 py-4 text-xs text-slate-400">{empty}</p>}</section>; }
