import { Form, Head, Link } from '@inertiajs/react';

interface User { name: string; email: string }
interface Plan { id: number; name: string; duration_months: number; max_profiles: number; amount: number; currency: string; is_active: boolean }
interface Props { plans: Plan[]; user: User }

export default function Plans({ plans, user }: Props) {
    const input = 'h-9 w-full rounded-md border border-slate-200 bg-white px-2.5 text-xs outline-none focus:border-emerald-700';

    return (
        <div className="min-h-screen bg-[#f6f7f9] text-slate-900">
            <Head title="Packages · Outline Admin" />
            <aside className="fixed inset-y-0 left-0 z-10 hidden w-[248px] flex-col border-r border-slate-200 bg-white lg:flex">
                <div className="flex h-[76px] items-center gap-3 border-b border-slate-100 px-6"><div className="grid size-9 place-items-center rounded-xl bg-emerald-700 font-bold text-white">O</div><div><p className="text-sm font-semibold">Outline Admin</p><p className="text-[11px] text-slate-400">VPN operations</p></div></div>
                <nav className="space-y-1 px-4 pt-7"><p className="mb-3 px-3 text-[10px] font-semibold uppercase tracking-[.16em] text-slate-400">Workspace</p><Link href="/admin" className="flex h-10 items-center gap-3 rounded-lg px-3 text-sm text-slate-500 hover:bg-slate-50">◫ &nbsp;Overview</Link><Link href="/admin/plans" className="flex h-10 items-center gap-3 rounded-lg bg-emerald-50 px-3 text-sm font-medium text-emerald-800">◇ &nbsp;Packages</Link><Link href="/admin/subscriptions" className="flex h-10 items-center gap-3 rounded-lg px-3 text-sm text-slate-500 hover:bg-slate-50">↻ &nbsp;Subscriptions</Link></nav>
                <div className="mt-auto border-t border-slate-100 p-4"><p className="px-2 text-xs font-semibold">{user.name}</p><p className="px-2 pt-1 text-[10px] text-slate-400">{user.email}</p><Form action="/logout" method="post"><button className="mt-3 w-full rounded-lg px-3 py-2 text-left text-xs text-slate-500 hover:bg-slate-50">↪ &nbsp;Sign out</button></Form></div>
            </aside>
            <div className="lg:pl-[248px]">
                <header className="flex h-[76px] items-center border-b border-slate-200 bg-white px-5 sm:px-9"><div><p className="text-xs text-slate-400">Workspace / Packages</p><h1 className="mt-0.5 text-lg font-semibold tracking-tight">Subscription packages</h1></div></header>
                <main className="mx-auto max-w-[1200px] space-y-5 p-5 sm:p-9">
                    <section className="rounded-xl border border-slate-200 bg-white p-5 sm:p-6">
                        <h2 className="text-sm font-semibold">Add a package</h2><p className="mt-1 text-xs text-slate-500">Package prices are stored in MMK and copied to a subscription when selected.</p>
                        <Form action="/admin/plans" method="post" className="mt-5 grid gap-4 sm:grid-cols-2 xl:grid-cols-[1.4fr_1fr_1fr_1fr_auto_auto] xl:items-end">
                            <label className="text-xs font-medium text-slate-600">Package name<input name="name" required placeholder="3 month plan" className={`${input} mt-1.5`} /></label>
                            <label className="text-xs font-medium text-slate-600">Duration (months)<input name="duration_months" type="number" min="1" max="36" step="1" required placeholder="3" className={`${input} mt-1.5`} /></label>
                            <label className="text-xs font-medium text-slate-600">Price (MMK)<input name="amount" type="number" min="1" step="1" required placeholder="13000" className={`${input} mt-1.5`} /></label>
                            <label className="text-xs font-medium text-slate-600">Profile limit<input name="max_profiles" type="number" min="1" max="100" step="1" required defaultValue="3" className={`${input} mt-1.5`} /></label>
                            <label className="flex h-9 items-center gap-2 text-xs text-slate-600"><input type="checkbox" name="is_active" value="true" defaultChecked className="size-4 accent-emerald-700" />Active</label>
                            <button className="h-9 rounded-md bg-emerald-700 px-4 text-xs font-medium text-white hover:bg-emerald-800">Add package</button>
                        </Form>
                    </section>
                    <section className="overflow-hidden rounded-xl border border-slate-200 bg-white">
                        <div className="border-b border-slate-100 px-5 py-4"><h2 className="text-sm font-semibold">Packages and prices</h2><p className="mt-1 text-xs text-slate-500">Edit duration, price, or availability. Existing subscriptions keep their recorded price.</p></div>
                        {plans.length === 0 ? <div className="grid min-h-36 place-items-center text-xs text-slate-400">No packages yet.</div> : <div className="divide-y divide-slate-100">{plans.map(plan => <div key={plan.id} className="grid gap-3 px-5 py-4 xl:grid-cols-[1.5fr_1fr_1fr_1fr_auto_auto] xl:items-end">
                            <Form action={`/admin/plans/${plan.id}`} method="put" className="contents">
                                <label className="text-[10px] text-slate-400">Name<input name="name" required defaultValue={plan.name} className={`${input} mt-1`} /></label>
                                <label className="text-[10px] text-slate-400">Duration in months<input name="duration_months" type="number" min="1" max="36" required defaultValue={plan.duration_months} className={`${input} mt-1`} /></label>
                                <label className="text-[10px] text-slate-400">Price (MMK)<input name="amount" type="number" min="1" required defaultValue={plan.amount} className={`${input} mt-1`} /></label>
                                <label className="text-[10px] text-slate-400">Profile limit<input name="max_profiles" type="number" min="1" max="100" required defaultValue={plan.max_profiles} className={`${input} mt-1`} /></label>
                                <label className="flex h-9 items-center gap-2 text-xs text-slate-600"><input type="checkbox" name="is_active" value="true" defaultChecked={plan.is_active} className="size-4 accent-emerald-700" />Active</label>
                                <button className="h-9 rounded-md border border-slate-200 px-3 text-xs font-medium text-slate-600 hover:bg-slate-50">Save</button>
                            </Form>
                            <Form action={`/admin/plans/${plan.id}`} method="delete"><button className="text-xs text-red-600 hover:text-red-700">Delete</button></Form>
                        </div>)}</div>}
                    </section>
                </main>
            </div>
        </div>
    );
}
