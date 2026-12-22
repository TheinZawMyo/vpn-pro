import { Link } from '@inertiajs/react';
import AdminLayout from '../../../layouts/AdminLayout';

interface Profile { id: number; name: string; protocol: string; region_code: string; status: string }
interface Event { id: number; action: string; from_status: string | null; to_status: string | null; reason: string | null; created_at: string }
interface User { name: string; email: string }
interface Props { profile: Profile; events: Event[]; user: User }

export default function History({ profile, events, user }: Props) {
    return <AdminLayout title="Profile operation history" section="VPN profiles" user={user}><Link href="/admin/profiles" className="text-sm font-medium text-emerald-800">← Back to VPN profiles</Link><div><h2 className="mt-3 text-2xl font-semibold">{profile.name}</h2><p className="mt-1 text-sm text-slate-500">{profile.protocol} · {profile.region_code} · {profile.status}</p></div><section className="divide-y divide-slate-100 overflow-hidden rounded-xl border border-slate-200 bg-white">{events.length === 0 ? <p className="p-6 text-sm text-slate-500">No operation history recorded.</p> : events.map(event => <article key={event.id} className="p-5"><div className="flex flex-wrap items-center justify-between gap-2"><h3 className="text-sm font-semibold">{event.action}</h3><time className="text-xs text-slate-400">{new Date(event.created_at).toLocaleString()}</time></div><p className="mt-1 text-xs text-slate-500">{event.from_status ?? '—'} → {event.to_status ?? '—'}</p>{event.reason && <p className="mt-2 whitespace-pre-wrap text-sm text-slate-600">{event.reason}</p>}</article>)}</section></AdminLayout>;
}
