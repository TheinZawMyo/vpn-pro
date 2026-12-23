import { Link } from '@inertiajs/react';

export interface PaginationLink {
    url: string | null;
    label: string;
    active: boolean;
}

export interface Paginated<T> {
    data: T[];
    links: PaginationLink[];
    from: number | null;
    to: number | null;
    total: number;
}

type Props = Omit<Paginated<unknown>, 'data'>;

export default function AdminPagination({ links, from, to, total }: Props) {
    if (total === 0) return null;

    return <div className="flex flex-wrap items-center justify-between gap-3 border-t border-slate-100 px-4 py-3">
        <p className="text-xs text-slate-500">Showing {from}–{to} of {total}</p>
        <nav aria-label="Pagination" className="flex flex-wrap items-center gap-1">
            {links.map((link, index) => link.url ? <Link key={`${link.label}-${index}`} href={link.url} preserveScroll className={`rounded-md px-2.5 py-1.5 text-xs ${link.active ? 'bg-emerald-700 font-medium text-white' : 'text-slate-600 hover:bg-slate-100'}`} dangerouslySetInnerHTML={{ __html: link.label }} /> : <span key={`${link.label}-${index}`} aria-disabled="true" className="px-2.5 py-1.5 text-xs text-slate-400" dangerouslySetInnerHTML={{ __html: link.label }} />)}
        </nav>
    </div>;
}
