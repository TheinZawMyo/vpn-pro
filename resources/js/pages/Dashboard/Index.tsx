import { Form, Head, Link } from '@inertiajs/react';

interface User { name: string; email: string }
interface Props { user: User }

const nav = [
    { label: 'Overview', icon: '◫', active: true },
    { label: 'Customers', icon: '♙' },
    { label: 'Packages', icon: '◇' },
    { label: 'Subscriptions', icon: '↻' },
    { label: 'Access keys', icon: '⌘' },
];

export default function Dashboard({ user }: Props) {
    return (
        <div className="min-h-screen bg-[#f6f7f9] text-slate-900">
            <Head title="Overview · Outline Admin" />
            <aside className="fixed inset-y-0 left-0 z-10 hidden w-[248px] flex-col border-r border-slate-200 bg-white lg:flex">
                <div className="flex h-[76px] items-center gap-3 border-b border-slate-100 px-6">
                    <div className="grid size-9 place-items-center rounded-xl bg-emerald-700 font-bold text-white">O</div>
                    <div><p className="text-sm font-semibold">Outline Admin</p><p className="text-[11px] text-slate-400">VPN operations</p></div>
                </div>
                <div className="px-4 pt-7"><p className="mb-3 px-3 text-[10px] font-semibold uppercase tracking-[.16em] text-slate-400">Workspace</p>
                    <nav className="space-y-1">{nav.map(item => <Link key={item.label} href={item.label === 'Subscriptions' ? '/admin/subscriptions' : item.label === 'Packages' ? '/admin/plans' : '/admin'} className={`flex h-10 items-center gap-3 rounded-lg px-3 text-sm ${item.active ? 'bg-emerald-50 font-medium text-emerald-800' : 'text-slate-500 hover:bg-slate-50'}`}><span className="w-4 text-center text-base">{item.icon}</span>{item.label}{item.label !== 'Overview' && <span className="ml-auto rounded bg-slate-100 px-1.5 py-0.5 text-[9px] text-slate-400">{item.label === 'Subscriptions' || item.label === 'Packages' ? 'Open' : 'Soon'}</span>}</Link>)}</nav>
                </div>
                <div className="mt-auto border-t border-slate-100 p-4">
                    <div className="mb-3 flex items-center gap-3 px-2"><div className="grid size-9 place-items-center rounded-full bg-slate-100 text-xs font-semibold text-slate-600">{user.name.slice(0, 1).toUpperCase()}</div><div className="min-w-0"><p className="truncate text-xs font-semibold">{user.name}</p><p className="truncate text-[10px] text-slate-400">{user.email}</p></div></div>
                    <Form action="/logout" method="post"><button className="w-full rounded-lg px-3 py-2 text-left text-xs text-slate-500 hover:bg-slate-50">↪ &nbsp;Sign out</button></Form>
                </div>
            </aside>
            <div className="lg:pl-[248px]">
                <header className="flex h-[76px] items-center justify-between border-b border-slate-200 bg-white px-5 sm:px-9"><div><p className="text-xs text-slate-400">Workspace / Overview</p><h1 className="mt-0.5 text-lg font-semibold tracking-tight">Dashboard</h1></div><div className="flex items-center gap-3"><span className="hidden rounded-full border border-amber-200 bg-amber-50 px-3 py-1.5 text-[11px] font-medium text-amber-700 sm:inline-flex">● &nbsp;Setup required</span><Form action="/logout" method="post"><button className="rounded-lg border border-slate-200 px-3 py-2 text-xs font-medium text-slate-600 hover:bg-slate-50 lg:hidden">Sign out</button></Form><div className="grid size-9 place-items-center rounded-full bg-slate-100 text-xs font-semibold">{user.name.slice(0, 1).toUpperCase()}</div></div></header>
                <main className="mx-auto max-w-[1440px] p-5 sm:p-9">
                    <div className="mb-7 flex flex-wrap items-end justify-between gap-3"><div><h2 className="text-[26px] font-semibold tracking-tight">Good to see you, {user.name.split(' ')[0]}</h2><p className="mt-1 text-sm text-slate-500">Here’s what’s happening with your VPN service.</p></div><button disabled className="cursor-not-allowed rounded-lg bg-emerald-700 px-4 py-2.5 text-xs font-medium text-white opacity-50">＋ Create access key</button></div>
                    <div className="mb-6 grid gap-4 sm:grid-cols-2 xl:grid-cols-4">{[['Total customers', '—', 'Customer records'], ['Active subscriptions', '—', 'Current plans'], ['Active access keys', '—', 'Connected keys'], ['Revenue this month', '—', 'Sales overview']].map(([title, value, hint]) => <section key={title} className="rounded-xl border border-slate-200 bg-white p-5"><div className="flex items-center justify-between"><p className="text-xs font-medium text-slate-500">{title}</p><span className="text-slate-300">↗</span></div><p className="mt-4 text-[28px] font-semibold tracking-tight">{value}</p><p className="mt-1 text-[11px] text-slate-400">{hint}</p></section>)}</div>
                    <section className="rounded-xl border border-slate-200 bg-white">
                        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 px-5 py-4"><div><h3 className="text-sm font-semibold">Monthly revenue</h3><p className="mt-1 text-[11px] text-slate-400">Revenue reporting will appear when sales are recorded.</p></div><button className="rounded-md border border-slate-200 px-2.5 py-1.5 text-[10px] text-slate-500">Last 12 months⌄</button></div>
                        <div className="grid min-h-[260px] place-items-center px-5 py-10"><div className="text-center"><div className="mx-auto mb-3 grid size-11 place-items-center rounded-full bg-slate-50 text-slate-400">⌁</div><p className="text-sm font-medium text-slate-700">No sales data yet</p><p className="mt-1 max-w-xs text-xs leading-5 text-slate-400">Once subscriptions and payments are connected, monthly revenue trends will show here.</p></div></div>
                    </section>
                    <section className="mt-5 rounded-xl border border-slate-200 bg-white"><div className="flex items-center justify-between border-b border-slate-100 px-5 py-4"><div><h3 className="text-sm font-semibold">Recent customers</h3><p className="mt-1 text-[11px] text-slate-400">A quick look at your latest accounts</p></div><button disabled className="text-xs font-medium text-emerald-700 opacity-50">View all →</button></div><div className="grid min-h-[124px] place-items-center text-xs text-slate-400">No customers added yet</div></section>
                    <p className="mt-6 text-center text-[10px] text-slate-400">Connect an Outline server and add your first customer to get started.</p>
                </main>
            </div>
        </div>
    );
}
