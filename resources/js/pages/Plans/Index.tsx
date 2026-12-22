import { Form } from '@inertiajs/react';
import AdminLayout from '../../layouts/AdminLayout';

interface User { name: string; email: string }
interface Entitlements { allowed_protocols?: string[]; allowed_regions?: string[]; traffic_quota_bytes?: number; traffic_reset_period?: string; fair_use_policy?: string; support_tier?: string; reseller_eligible?: boolean }
interface Plan { id: number; name: string; description: string; billing_period: string; duration_months: number; max_profiles: number; grace_period_days: number; entitlements: Entitlements; amount: number; currency: string; is_active: boolean; is_visible: boolean; effective_at: string | null; version: number }
interface Props { plans: Plan[]; user: User }

export default function Plans({ plans, user }: Props) {
    const input = 'h-9 w-full rounded-md border border-slate-200 bg-white px-2.5 text-xs outline-none focus:border-emerald-700';

    return <AdminLayout title="Subscription packages" section="Packages" user={user}><section className="rounded-xl border border-slate-200 bg-white p-5 sm:p-6">
                        <h2 className="text-sm font-semibold">Add a package</h2><p className="mt-1 text-xs text-slate-500">Subscriptions copy the selected period, price, and entitlements when created.</p>
                        <Form action="/admin/plans" method="post" className="mt-5 grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
                            <PlanFields input={input} />
                            <div className="flex items-center gap-4 xl:col-span-4"><label className="flex h-9 items-center gap-2 text-xs text-slate-600"><input type="checkbox" name="is_active" value="true" defaultChecked className="size-4 accent-emerald-700" />Active</label><label className="flex h-9 items-center gap-2 text-xs text-slate-600"><input type="checkbox" name="is_visible" value="true" defaultChecked className="size-4 accent-emerald-700" />Visible to customers</label><button className="h-9 rounded-md bg-emerald-700 px-4 text-xs font-medium text-white hover:bg-emerald-800">Add package</button></div>
                        </Form>
                    </section>
                    <section className="overflow-hidden rounded-xl border border-slate-200 bg-white">
                        <div className="border-b border-slate-100 px-5 py-4"><h2 className="text-sm font-semibold">Packages and prices</h2><p className="mt-1 text-xs text-slate-500">Plan edits apply to new subscriptions. Existing subscriptions retain their snapshot.</p></div>
                        {plans.length === 0 ? <div className="grid min-h-36 place-items-center text-xs text-slate-400">No packages yet.</div> : <div className="divide-y divide-slate-100">{plans.map(plan => <div key={plan.id} className="px-5 py-4">
                            <p className="mb-3 text-[11px] text-slate-500">Version {plan.version} · Effective {plan.effective_at ? new Date(plan.effective_at).toLocaleString() : 'not set'}</p><Form action={`/admin/plans/${plan.id}`} method="put" className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
                                <PlanFields input={input} plan={plan} />
                                <div className="flex items-center gap-4 xl:col-span-4"><label className="flex h-9 items-center gap-2 text-xs text-slate-600"><input type="checkbox" name="is_active" value="true" defaultChecked={plan.is_active} className="size-4 accent-emerald-700" />Active</label><label className="flex h-9 items-center gap-2 text-xs text-slate-600"><input type="checkbox" name="is_visible" value="true" defaultChecked={plan.is_visible} className="size-4 accent-emerald-700" />Visible to customers</label><button className="h-9 rounded-md border border-slate-200 px-3 text-xs font-medium text-slate-600 hover:bg-slate-50">Save plan</button></div>
                            </Form>
                            <Form action={`/admin/plans/${plan.id}`} method="delete" className="mt-2"><button className="text-xs text-red-600 hover:text-red-700">Delete plan</button></Form>
                        </div>)}</div>}
                    </section></AdminLayout>;
}

function PlanFields({ input, plan }: { input: string; plan?: Plan }) {
    const entitlements = plan?.entitlements;
    const quotaGB = entitlements?.traffic_quota_bytes ? Math.floor(entitlements.traffic_quota_bytes / 1_000_000_000) : 0;
    return <>
        <Field input={input} label="Package name" name="name" defaultValue={plan?.name} placeholder="Quarterly plan" />
        <Field input={input} label="Description" name="description" defaultValue={plan?.description} placeholder="Package details" />
        <label className="text-xs font-medium text-slate-600">Billing period<select name="billing_period" required defaultValue={plan?.billing_period ?? 'monthly'} className={`${input} mt-1.5`}><option value="monthly">Monthly</option><option value="quarterly">Quarterly</option><option value="semiannual">Semiannual</option><option value="annual">Annual</option></select></label>
        <Field input={input} label="Price (MMK)" name="amount" type="number" min="1" defaultValue={plan?.amount} placeholder="5000" />
        <Field input={input} label="Active profile limit" name="max_profiles" type="number" min="1" max="100" defaultValue={plan?.max_profiles ?? 3} />
        <Field input={input} label="Grace period (days)" name="grace_period_days" type="number" min="0" max="30" defaultValue={plan?.grace_period_days ?? 0} />
        <Field input={input} label="Allowed protocols (comma separated)" name="allowed_protocols" defaultValue={entitlements?.allowed_protocols?.join(',') ?? 'outline'} placeholder="outline,wireguard" />
        <Field input={input} label="Allowed regions (* or SG,JP,TH,US)" name="allowed_regions" defaultValue={entitlements?.allowed_regions?.join(',') ?? '*'} placeholder="SG,JP" />
        <Field input={input} label="Traffic quota (GB, 0 = unlimited)" name="traffic_quota_gb" type="number" min="0" defaultValue={quotaGB} />
        <label className="text-xs font-medium text-slate-600">Quota reset<select name="traffic_reset_period" defaultValue={entitlements?.traffic_reset_period ?? 'none'} className={`${input} mt-1.5`}><option value="none">No quota</option><option value="monthly">Monthly</option><option value="quarterly">Quarterly</option><option value="annual">Annually</option></select></label>
        <label className="text-xs font-medium text-slate-600">Support tier<select name="support_tier" defaultValue={entitlements?.support_tier ?? 'standard'} className={`${input} mt-1.5`}><option value="standard">Standard</option><option value="priority">Priority</option></select></label>
        <label className="text-xs font-medium text-slate-600">Fair use policy<input name="fair_use_policy" defaultValue={entitlements?.fair_use_policy ?? ''} className={`${input} mt-1.5`} placeholder="Optional policy text" /></label>
        <label className="flex h-9 items-center gap-2 text-xs text-slate-600"><input type="checkbox" name="reseller_eligible" value="true" defaultChecked={entitlements?.reseller_eligible} className="size-4 accent-emerald-700" />Reseller eligible</label>
    </>;
}

function Field({ input, label, name, defaultValue, placeholder, type = 'text', min, max }: { input: string; label: string; name: string; defaultValue?: string | number; placeholder?: string; type?: string; min?: string | number; max?: string | number }) {
    return <label className="text-xs font-medium text-slate-600">{label}<input name={name} type={type} min={min} max={max} required defaultValue={defaultValue} placeholder={placeholder} className={`${input} mt-1.5`} /></label>;
}
