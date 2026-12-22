import { Form, Head, Link } from '@inertiajs/react';

interface User { name: string; email: string }
interface Customer { name: string; email: string }
interface Subscription {
    id: number;
    plan: string;
    duration_months: number;
    amount: number;
    currency: string;
    status: string;
    starts_at: string;
    ends_at: string | null;
    customer?: Customer | null;
}
interface Plan { id: number; name: string; duration_months: number; amount: number; currency: string }
interface Props { subscriptions: Subscription[]; plans: Plan[]; user: User }

export default function Subscriptions({ subscriptions, plans, user }: Props) {
    const field = 'h-9 w-full rounded-md border border-slate-200 bg-white px-2.5 text-xs outline-none focus:border-emerald-700';

    return (
        <div className="min-h-screen bg-[#f6f7f9] text-slate-900">
            <Head title="Subscriptions · Outline Admin" />
            <aside className="fixed inset-y-0 left-0 z-10 hidden w-[248px] flex-col border-r border-slate-200 bg-white lg:flex">
                <div className="flex h-[76px] items-center gap-3 border-b border-slate-100 px-6"><div className="grid size-9 place-items-center rounded-xl bg-emerald-700 font-bold text-white">O</div><div><p className="text-sm font-semibold">Outline Admin</p><p className="text-[11px] text-slate-400">VPN operations</p></div></div>
                <nav className="space-y-1 px-4 pt-7"><p className="mb-3 px-3 text-[10px] font-semibold uppercase tracking-[.16em] text-slate-400">Workspace</p><Link href="/admin" className="flex h-10 items-center gap-3 rounded-lg px-3 text-sm text-slate-500 hover:bg-slate-50">◫ &nbsp;Overview</Link><Link href="/admin/plans" className="flex h-10 items-center gap-3 rounded-lg px-3 text-sm text-slate-500 hover:bg-slate-50">◇ &nbsp;Packages</Link><Link href="/admin/subscriptions" className="flex h-10 items-center gap-3 rounded-lg bg-emerald-50 px-3 text-sm font-medium text-emerald-800">↻ &nbsp;Subscriptions</Link></nav>
                <div className="mt-auto border-t border-slate-100 p-4"><p className="px-2 text-xs font-semibold">{user.name}</p><p className="px-2 pt-1 text-[10px] text-slate-400">{user.email}</p><Form action="/logout" method="post"><button className="mt-3 w-full rounded-lg px-3 py-2 text-left text-xs text-slate-500 hover:bg-slate-50">↪ &nbsp;Sign out</button></Form></div>
            </aside>
            <div className="lg:pl-[248px]">
                <header className="flex h-[76px] items-center border-b border-slate-200 bg-white px-5 sm:px-9"><div><p className="text-xs text-slate-400">Workspace / Subscriptions</p><h1 className="mt-0.5 text-lg font-semibold tracking-tight">Subscriptions</h1></div></header>
                <main className="mx-auto max-w-[1440px] space-y-5 p-5 sm:p-9">
                    <section className="rounded-xl border border-slate-200 bg-white p-5 sm:p-6">
                        <h2 className="text-sm font-semibold">Create subscription</h2><p className="mt-1 text-xs text-slate-500">Choose a package. Customer is matched by email, or created if new.</p>
                        <Form action="/admin/subscriptions" method="post" className="mt-5 grid gap-4 sm:grid-cols-2 xl:grid-cols-6">
                            {({ errors, processing }) => <>
                                <label className="text-xs font-medium text-slate-600 xl:col-span-1">Customer name<input name="customer_name" required className={`${field} mt-1.5`} />{errors.customer_name && <small className="mt-1 block text-red-600">{errors.customer_name}</small>}</label>
                                <label className="text-xs font-medium text-slate-600 xl:col-span-1">Email<input name="customer_email" type="email" required className={`${field} mt-1.5`} />{errors.customer_email && <small className="mt-1 block text-red-600">{errors.customer_email}</small>}</label>
                                <label className="text-xs font-medium text-slate-600 sm:col-span-2 xl:col-span-2">Package<select name="plan_id" required defaultValue="" className={`${field} mt-1.5`}><option value="" disabled>{plans.length ? 'Choose a package' : 'Create a package first'}</option>{plans.map(plan => <option key={plan.id} value={plan.id}>{plan.name} · {plan.duration_months} mo · {plan.amount.toLocaleString()} {plan.currency}</option>)}</select></label>
                                <label className="text-xs font-medium text-slate-600">Status<select name="status" defaultValue="active" className={`${field} mt-1.5`}><option value="active">Active</option><option value="expired">Expired</option><option value="cancelled">Cancelled</option></select></label>
                                <button disabled={processing || plans.length === 0} className="mt-auto h-9 rounded-md bg-emerald-700 px-4 text-xs font-medium text-white hover:bg-emerald-800 disabled:opacity-60">{processing ? 'Saving…' : 'Add subscription'}</button>
                            </>}
                        </Form>
                    </section>
                    <section className="overflow-hidden rounded-xl border border-slate-200 bg-white">
                        <div className="border-b border-slate-100 px-5 py-4"><h2 className="text-sm font-semibold">All subscriptions</h2><p className="mt-1 text-xs text-slate-500">{subscriptions.length} record{subscriptions.length === 1 ? '' : 's'} · Amounts are stored in MMK</p></div>
                        {subscriptions.length === 0 ? <div className="grid min-h-40 place-items-center text-xs text-slate-400">No subscriptions yet. Create one above.</div> : <div className="divide-y divide-slate-100">{subscriptions.map(subscription => <div key={subscription.id} className="grid gap-3 px-5 py-4 xl:grid-cols-[minmax(130px,1fr)_minmax(170px,1.2fr)_90px_130px_120px_auto] xl:items-center">
                            <div className="min-w-0"><p className="truncate text-xs font-semibold">{subscription.customer?.name ?? 'Customer unavailable'}</p><p className="truncate text-[11px] text-slate-400">{subscription.customer?.email ?? '—'}</p></div>
                            <Form action={`/admin/subscriptions/${subscription.id}`} method="put" className="contents">
                                <input type="hidden" name="customer_name" value={subscription.customer?.name ?? ''} /><input type="hidden" name="customer_email" value={subscription.customer?.email ?? ''} />
                                <label className="text-[10px] text-slate-400">Package<select name="plan_id" defaultValue={plans.find(plan => plan.name === subscription.plan && plan.duration_months === subscription.duration_months)?.id ?? ''} className={`${field} mt-1`}>{plans.map(plan => <option key={plan.id} value={plan.id}>{plan.name} · {plan.amount.toLocaleString()} MMK</option>)}</select></label>
                                <label className="text-[10px] text-slate-400">Status<select name="status" defaultValue={subscription.status} className={`${field} mt-1`}><option value="active">Active</option><option value="expired">Expired</option><option value="cancelled">Cancelled</option></select></label>
                                <button className="h-9 rounded-md border border-slate-200 px-3 text-xs font-medium text-slate-600 hover:bg-slate-50">Save</button>
                            </Form>
                            <Form action={`/admin/subscriptions/${subscription.id}`} method="delete"><button className="text-xs text-red-600 hover:text-red-700">Delete</button></Form>
                            <p className="text-[10px] text-slate-400">Ends {subscription.ends_at ? new Date(subscription.ends_at).toLocaleDateString() : '—'}</p>
                        </div>)}</div>}
                    </section>
                </main>
            </div>
        </div>
    );
}
