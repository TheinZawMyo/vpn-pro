import { Form, Link } from '@inertiajs/react';
import AdminPagination, { type Paginated } from "../../../components/AdminPagination";
import AdminLayout from '../../../layouts/AdminLayout';

interface User { name: string; email: string; suspended_at?: string | null }
interface Customer { id: number; name: string; email: string; created_at: string; user?: User | null }
interface Props { customers: Paginated<Customer>; filters: { q?: string; status?: string }; user: User }

export default function Customers({ customers, filters, user }: Props) {
    const field = 'h-9 rounded-md border border-slate-200 bg-white px-3 text-xs';
    return <AdminLayout title="Customers" section="Customers" user={user}>
        <section className="rounded-xl border border-slate-200 bg-white p-5">
            <Form action="/admin/customers" method="get" className="flex flex-wrap gap-2">
                <input name="q" defaultValue={filters.q} placeholder="ID, name, or email" className={`${field} min-w-64 flex-1`} />
                <select name="status" defaultValue={filters.status ?? ''} className={field}><option value="">All accounts</option><option value="active">Active</option><option value="suspended">Suspended</option></select>
                <button className="rounded-md bg-emerald-700 px-4 text-xs font-medium text-white">Search</button>
            </Form>
        </section>
        <section className="overflow-hidden rounded-xl border border-slate-200 bg-white">
            <div className="border-b border-slate-100 px-5 py-4 text-xs text-slate-500">{customers.total} customer records</div>
            <div className="divide-y divide-slate-100">{customers.data.map(c => <Link key={c.id} href={`/admin/customers/${c.id}`} className="flex items-center justify-between gap-4 px-5 py-4 hover:bg-slate-50"><div><p className="text-sm font-semibold">{c.name} <span className="font-normal text-slate-400">#{c.id}</span></p><p className="mt-1 text-xs text-slate-500">{c.email}</p></div><span className={`rounded-full px-2.5 py-1 text-[10px] ${c.user?.suspended_at ? 'bg-red-50 text-red-700' : 'bg-emerald-50 text-emerald-700'}`}>{c.user?.suspended_at ? 'Suspended' : 'Active'}</span></Link>)}</div>
        </section>
    <AdminPagination links={customers.links} from={customers.from} to={customers.to} total={customers.total} /></AdminLayout>;
}
