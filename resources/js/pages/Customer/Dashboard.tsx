import { Form, Head, Link } from '@inertiajs/react';

interface User { name: string; email: string }
interface Subscription { plan: string; status: string; starts_at: string; ends_at: string | null; amount: number; currency: string; max_profiles: number }
interface Profile { id: number; name: string; bytes_used: number; revoked_at: string | null; created_at: string }
interface Props { user: User; subscription: Subscription | null; profiles: Profile[]; activeProfiles: number; availableProfiles: number }

export default function Dashboard({ user, subscription, profiles, activeProfiles, availableProfiles }: Props) {
    const activeSubscription = subscription?.status === 'active';

    return <div className="min-h-screen bg-slate-50 text-slate-900"><Head title="Your VPN · Outline VPN" /><header className="border-b border-slate-200 bg-white"><div className="mx-auto flex max-w-6xl items-center justify-between px-5 py-4"><Link href="/dashboard" className="font-semibold text-emerald-800">Outline VPN</Link><div className="flex items-center gap-4"><span className="hidden text-sm text-slate-500 sm:inline">{user.name}</span><Link href="/account/settings" className="text-sm text-emerald-800">Settings</Link><Form action="/logout" method="post"><button className="rounded-lg border border-slate-200 px-3 py-2 text-sm text-slate-600 hover:bg-slate-50">Sign out</button></Form></div></div></header>
        <main className="mx-auto max-w-6xl px-5 py-9"><div><p className="text-sm font-medium text-emerald-800">Customer portal</p><h1 className="mt-2 text-3xl font-semibold tracking-tight">Welcome, {user.name.split(' ')[0]}</h1><p className="mt-2 text-slate-500">Manage your subscription and VPN access profiles.</p></div>
            <div className="mt-7 grid gap-4 md:grid-cols-3"><Card title="Subscription" value={subscription?.plan ?? 'No active plan'} detail={subscription ? `${subscription.status} · since ${formatDate(subscription.starts_at)} · ${subscription.ends_at ? `ends ${formatDate(subscription.ends_at)}` : 'no expiry recorded'}` : 'Choose a plan to get started'} /><Card title="Profile slots" value={subscription ? `${activeProfiles} / ${subscription.max_profiles}` : `${activeProfiles} / —`} detail={subscription ? `${availableProfiles} available · profile provisioned state does not prove a connection` : 'A plan limit is required to show available slots'} /><Card title="Email" value={user.email} detail="Account email" />
            </div>
            <section className="mt-6 overflow-hidden rounded-xl border border-slate-200 bg-white"><div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 px-5 py-4"><div><h2 className="font-semibold">VPN access profiles</h2><p className="mt-1 text-sm text-slate-500">A profile is an access credential; it does not show whether a device is currently connected.</p></div><span className="rounded-full bg-slate-100 px-3 py-1 text-xs text-slate-600">{profiles.length} total</span></div>
                {profiles.length === 0 ? <div className="px-5 py-12 text-center"><p className="font-medium">No profiles yet</p><p className="mt-2 text-sm text-slate-500">Profiles will appear here when access provisioning is available for your subscription.</p></div> : <div className="divide-y divide-slate-100">{profiles.map(profile => <article key={profile.id} className="flex flex-wrap items-center justify-between gap-3 px-5 py-4"><div><h3 className="text-sm font-medium">{profile.name}</h3><p className="mt-1 text-xs text-slate-500">Created {formatDate(profile.created_at)} · {formatBytes(profile.bytes_used)} recorded usage</p></div><span className={`rounded-full px-2.5 py-1 text-xs font-medium ${profile.revoked_at ? 'bg-slate-100 text-slate-500' : 'bg-emerald-50 text-emerald-800'}`}>{profile.revoked_at ? 'Revoked' : 'Provisioned'}</span></article>)}</div>}</section>
            <div className="mt-6 grid gap-4 md:grid-cols-2"><section className="rounded-xl border border-slate-200 bg-white p-5"><h2 className="font-semibold">Available regions</h2><p className="mt-2 text-sm leading-6 text-slate-500">Region health and capacity are not connected yet, so no locations are shown as available.</p></section><section className="rounded-xl border border-slate-200 bg-white p-5"><h2 className="font-semibold">Recent payments and support</h2><p className="mt-2 text-sm leading-6 text-slate-500">Payment history and support tickets will appear here when those services are enabled.</p></section></div>
            {!activeSubscription && <p className="mt-6 rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900">Your account does not currently have an active subscription.</p>}
        </main></div>;
}

function Card({ title, value, detail }: { title: string; value: string; detail: string }) {
    return <section className="rounded-xl border border-slate-200 bg-white p-5"><p className="text-sm font-medium text-slate-500">{title}</p><p className="mt-4 truncate text-xl font-semibold">{value}</p><p className="mt-2 text-xs text-slate-500">{detail}</p></section>;
}

function formatDate(value: string) {
    return new Intl.DateTimeFormat(undefined, { dateStyle: 'medium' }).format(new Date(value));
}

function formatBytes(value: number) {
    if (value < 1_000_000) return `${Math.round(value / 1_000)} KB`;
    return `${(value / 1_000_000).toFixed(1)} MB`;
}
