import { Form } from '@inertiajs/react';
import AdminLayout from '../../../layouts/AdminLayout';

interface Customer { name: string; email: string }
interface Subscription { plan: string; max_profiles: number; profile_limit_override: number | null }
interface Request { id: number; requested_limit: number; reason: string; status: string; created_at: string; customer?: Customer | null; subscription?: Subscription | null }
interface User { name: string }
interface Props { requests: Request[]; user: User }

export default function ProfileLimitRequests({ requests, user }: Props) {
    return <AdminLayout title="Profile limit requests" section="Profile limit requests" user={user}><h1 className="text-2xl font-semibold">Profile limit requests</h1><p className="mt-2 text-sm text-slate-500">Approvals override the current subscription limit and retain the review reason.</p><section className="mt-6 divide-y divide-slate-100 overflow-hidden rounded-xl border border-slate-200 bg-white">{requests.length === 0 ? <p className="p-8 text-center text-sm text-slate-500">No limit requests.</p> : requests.map(request => <article key={request.id} className="p-5"><h2 className="font-semibold">{request.customer?.name} <span className="font-normal text-slate-500">({request.customer?.email})</span></h2><p className="mt-1 text-sm text-slate-600">{request.subscription?.plan}: {request.subscription?.profile_limit_override ?? request.subscription?.max_profiles} current slots → {request.requested_limit} requested</p><p className="mt-3 whitespace-pre-wrap rounded-lg bg-slate-50 p-3 text-sm text-slate-600">{request.reason}</p>{request.status === 'pending' ? <Form action={`/admin/profile-limit-requests/${request.id}`} method="put" className="mt-4 grid gap-3 sm:grid-cols-[180px_1fr_auto]"><select name="status" defaultValue="approved" className="h-10 rounded-lg border border-slate-200 px-3 text-sm"><option value="approved">Approve override</option><option value="rejected">Reject request</option></select><input name="reason" required minLength={5} maxLength={500} placeholder="Review reason" className="h-10 rounded-lg border border-slate-200 px-3 text-sm" /><button className="rounded-lg bg-emerald-700 px-4 py-2 text-sm font-medium text-white">Save decision</button></Form> : <p className="mt-3 text-xs font-medium text-slate-500">{request.status}</p>}</article>)}</section></AdminLayout>;
}
