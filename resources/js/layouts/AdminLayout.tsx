import type { ReactNode } from 'react';
import { Form, Head, Link } from '@inertiajs/react';

interface User { name: string; email?: string }
interface Props { title: string; section: string; user: User; children: ReactNode }

const navigation = [
    { label: 'Overview', href: '/admin', icon: '◫' },
    { label: 'Packages', href: '/admin/plans', icon: '◇' },
    { label: 'Subscriptions', href: '/admin/subscriptions', icon: '↻' },
    { label: 'Customers', href: '/admin/customers', icon: '◎' },
    { label: 'VPN profiles', href: '/admin/profiles', icon: '⌘' },
    { label: 'Profile limit requests', href: '/admin/profile-limit-requests', icon: '⇧' },
    { label: 'VPN nodes', href: '/admin/nodes', icon: '⌖' },
    { label: 'Payments', href: '/admin/payments', icon: '$' },
    { label: 'Support', href: '/admin/support', icon: '?' },
    { label: 'Announcements', href: '/admin/announcements', icon: '!' },
    { label: 'Audit log', href: '/admin/audit', icon: '≡' },
];

export default function AdminLayout({ title, section, user, children }: Props) {
    return <div className="min-h-screen bg-[#f6f7f9] text-slate-900">
        <Head title={`${title} · Veilnet Admin`} />
        <aside className="fixed inset-y-0 left-0 z-20 hidden w-[248px] flex-col border-r border-slate-200 bg-white lg:flex">
            <Link href="/admin" className="flex h-[76px] items-center gap-3 border-b border-slate-100 px-6"><span className="grid size-9 place-items-center rounded-xl bg-emerald-700 font-bold text-white">V</span><span><span className="block text-sm font-semibold">Veilnet Admin</span><span className="block text-[11px] text-slate-400">VPN operations</span></span></Link>
            <div className="px-4 pt-7"><p className="mb-3 px-3 text-[10px] font-semibold uppercase tracking-[.16em] text-slate-400">Workspace</p><nav className="space-y-1">{navigation.map(item => <Link key={item.label} href={item.href} aria-current={item.label === section ? 'page' : undefined} className={`flex min-h-10 items-center gap-3 rounded-lg px-3 py-2 text-sm ${item.label === section ? 'bg-emerald-50 font-medium text-emerald-800' : 'text-slate-500 hover:bg-slate-50'}`}><span className="w-4 text-center text-base">{item.icon}</span>{item.label}</Link>)}</nav></div>
            <div className="mt-auto border-t border-slate-100 p-4"><div className="mb-3 flex items-center gap-3 px-2"><span className="grid size-9 place-items-center rounded-full bg-slate-100 text-xs font-semibold text-slate-600">{user.name.slice(0, 1).toUpperCase()}</span><span className="min-w-0"><span className="block truncate text-xs font-semibold">{user.name}</span>{user.email && <span className="block truncate text-[10px] text-slate-400">{user.email}</span>}</span></div><Form action="/logout" method="post"><button className="w-full rounded-lg px-3 py-2 text-left text-xs text-slate-500 hover:bg-slate-50">↪ &nbsp;Sign out</button></Form></div>
        </aside>
        <div className="lg:pl-[248px]">
            <header className="sticky top-0 z-10 border-b border-slate-200 bg-white"><div className="flex h-[68px] items-center justify-between px-5 sm:px-9"><div><p className="text-xs text-slate-400">Workspace / {section}</p><h1 className="mt-0.5 text-lg font-semibold tracking-tight">{title}</h1></div><span className="hidden text-sm text-slate-500 sm:block">{user.name}</span></div><nav aria-label="Admin pages" className="flex gap-1 overflow-x-auto border-t border-slate-100 px-4 py-2 lg:hidden">{navigation.map(item => <Link key={item.label} href={item.href} className={`shrink-0 rounded-md px-3 py-2 text-xs ${item.label === section ? 'bg-emerald-50 font-medium text-emerald-800' : 'text-slate-500'}`}>{item.label}</Link>)}</nav></header>
            <main className="mx-auto max-w-[1440px] space-y-5 p-5 sm:p-9">{children}</main>
        </div>
    </div>;
}
