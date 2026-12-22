import { Head, Link } from '@inertiajs/react';

interface Plan {
    id: number;
    name: string;
    duration_months: number;
    max_profiles: number;
    amount: number;
    currency: string;
}

interface User { name: string; role: string }
interface Props { plans: Plan[]; user: User | null }

export default function Welcome({ plans, user }: Props) {
    const accountHref = user?.role === 'customer' ? '/dashboard' : '/admin';

    return (
        <div className="min-h-screen bg-[#f8faf9] text-slate-900">
            <Head title="Private VPN access, made simple" />
            <header className="border-b border-slate-200/80 bg-white/90">
                <div className="mx-auto flex max-w-7xl items-center justify-between px-5 py-4 sm:px-8">
                    <Link href="/" className="flex items-center gap-3" aria-label="Outline VPN home">
                        <span className="grid size-10 place-items-center rounded-xl bg-emerald-700 text-lg font-bold text-white">O</span>
                        <span className="font-semibold tracking-tight">Outline VPN</span>
                    </Link>
                    <nav className="flex items-center gap-3 sm:gap-6" aria-label="Main navigation">
                        <a href="#plans" className="hidden text-sm text-slate-600 hover:text-slate-950 sm:inline">Plans</a>
                        {user ? <Link href={accountHref} className="rounded-lg bg-emerald-700 px-4 py-2.5 text-sm font-medium text-white hover:bg-emerald-800">My account</Link> : <>
                            <Link href="/login" className="text-sm font-medium text-slate-600 hover:text-slate-950">Sign in</Link>
                            <Link href="/register" className="rounded-lg bg-emerald-700 px-4 py-2.5 text-sm font-medium text-white hover:bg-emerald-800">Get started</Link>
                        </>}
                    </nav>
                </div>
            </header>

            <main>
                <section className="mx-auto grid max-w-7xl items-center gap-12 px-5 py-16 sm:px-8 sm:py-24 lg:grid-cols-[1.1fr_.9fr] lg:py-28">
                    <div>
                        <p className="inline-flex items-center gap-2 rounded-full border border-emerald-200 bg-emerald-50 px-3 py-1.5 text-xs font-semibold text-emerald-800"><span className="size-1.5 rounded-full bg-emerald-600" />VPN access for your everyday devices</p>
                        <h1 className="mt-7 max-w-2xl text-4xl font-semibold leading-[1.08] tracking-tight sm:text-6xl">A simpler way to manage your <span className="text-emerald-700">private access.</span></h1>
                        <p className="mt-6 max-w-xl text-base leading-7 text-slate-600 sm:text-lg">Choose a subscription, keep track of your access profiles, and manage your account from one clear dashboard.</p>
                        <div className="mt-8 flex flex-wrap items-center gap-3"><Link href={user ? accountHref : '/register'} className="rounded-lg bg-emerald-700 px-5 py-3 text-sm font-semibold text-white shadow-sm hover:bg-emerald-800">{user ? 'Open my account' : 'Create your account'} <span aria-hidden="true">→</span></Link><a href="#how-it-works" className="rounded-lg border border-slate-300 bg-white px-5 py-3 text-sm font-semibold text-slate-700 hover:bg-slate-50">How it works</a></div>
                        <div className="mt-10 flex flex-wrap gap-x-6 gap-y-3 text-xs font-medium text-slate-500"><span className="flex items-center gap-2"><CheckIcon />Profile limits shown clearly</span><span className="flex items-center gap-2"><CheckIcon />Manage access in your account</span></div>
                    </div>
                    <div className="relative mx-auto w-full max-w-lg">
                        <div className="absolute -inset-5 rounded-[2rem] bg-emerald-100/70 blur-2xl" />
                        <div className="relative overflow-hidden rounded-3xl border border-slate-200 bg-white p-5 shadow-xl shadow-emerald-950/5 sm:p-7">
                            <div className="flex items-center justify-between border-b border-slate-100 pb-5"><div><p className="text-xs font-medium text-slate-400">CUSTOMER PORTAL</p><p className="mt-1 font-semibold">Your access at a glance</p></div><span className="grid size-10 place-items-center rounded-full bg-emerald-50 text-emerald-800"><ShieldIcon /></span></div>
                            <div className="mt-5 rounded-2xl bg-slate-50 p-5"><div className="flex items-start justify-between gap-3"><div><p className="text-xs text-slate-500">Subscription</p><p className="mt-1 text-lg font-semibold">Easy to understand</p></div><span className="rounded-full bg-emerald-100 px-2.5 py-1 text-[10px] font-semibold text-emerald-800">ACCOUNT VIEW</span></div><div className="mt-5 grid grid-cols-2 gap-3"><div className="rounded-xl border border-slate-200 bg-white p-3"><p className="text-[10px] text-slate-400">PROFILE SLOTS</p><p className="mt-1 text-sm font-semibold">Used and available</p></div><div className="rounded-xl border border-slate-200 bg-white p-3"><p className="text-[10px] text-slate-400">ACCOUNT</p><p className="mt-1 text-sm font-semibold">Manage in one place</p></div></div></div>
                            <div className="mt-4 flex items-center gap-3 rounded-xl border border-slate-100 p-4"><span className="grid size-9 place-items-center rounded-lg bg-emerald-50 text-emerald-700"><LockIcon /></span><div><p className="text-sm font-medium">Your account, your controls</p><p className="mt-1 text-xs text-slate-500">Review profiles and subscription status any time.</p></div></div>
                        </div>
                    </div>
                </section>

                <section id="how-it-works" className="border-y border-slate-200 bg-white"><div className="mx-auto max-w-7xl px-5 py-14 sm:px-8 sm:py-16"><div className="max-w-xl"><p className="text-xs font-semibold uppercase tracking-[.16em] text-emerald-700">Getting started</p><h2 className="mt-3 text-3xl font-semibold tracking-tight">Three steps to your account</h2></div><div className="mt-9 grid gap-4 md:grid-cols-3">{steps.map((step, index) => <article key={step.title} className="rounded-2xl border border-slate-200 bg-[#fbfcfb] p-5 sm:p-6"><span className="grid size-9 place-items-center rounded-xl bg-emerald-100 text-sm font-semibold text-emerald-800">0{index + 1}</span><h3 className="mt-5 font-semibold">{step.title}</h3><p className="mt-2 text-sm leading-6 text-slate-600">{step.body}</p></article>)}</div></div></section>

                <section id="plans" className="mx-auto max-w-7xl px-5 py-16 sm:px-8 sm:py-20"><div className="flex flex-wrap items-end justify-between gap-4"><div><p className="text-xs font-semibold uppercase tracking-[.16em] text-emerald-700">Subscriptions</p><h2 className="mt-3 text-3xl font-semibold tracking-tight">Choose a plan that fits</h2><p className="mt-2 text-sm text-slate-600">Profile allowance and duration are shown before you create an account.</p></div><Link href={user ? accountHref : '/register'} className="text-sm font-semibold text-emerald-800 hover:text-emerald-950">{user ? 'Go to account' : 'Create an account'} →</Link></div>
                    {plans.length === 0 ? <div className="mt-8 rounded-2xl border border-dashed border-slate-300 bg-white p-8 text-center text-sm text-slate-500">Plans are being prepared. Please check back soon.</div> : <div className="mt-8 grid gap-4 md:grid-cols-2 lg:grid-cols-3">{plans.map(plan => <article key={plan.id} className="rounded-2xl border border-slate-200 bg-white p-6 shadow-sm"><p className="text-sm font-semibold text-slate-500">{plan.name}</p><p className="mt-5 text-3xl font-semibold tracking-tight">{formatAmount(plan.amount, plan.currency)}<span className="ml-1 text-sm font-normal text-slate-500">/{plan.duration_months} mo</span></p><div className="mt-5 border-t border-slate-100 pt-4"><p className="flex items-center gap-2 text-sm text-slate-600"><CheckIcon /> Up to {plan.max_profiles} access profiles</p></div><Link href={user ? accountHref : '/register'} className="mt-6 block rounded-lg border border-emerald-700 px-4 py-2.5 text-center text-sm font-semibold text-emerald-800 hover:bg-emerald-50">Get started</Link></article>)}</div>}
                </section>
            </main>
            <footer className="border-t border-slate-200 bg-white"><div className="mx-auto flex max-w-7xl flex-col gap-3 px-5 py-6 text-xs text-slate-500 sm:flex-row sm:items-center sm:justify-between sm:px-8"><span>© {new Date().getFullYear()} Outline VPN</span><span>Manage your subscription and access from your customer account.</span></div></footer>
        </div>
    );
}

const steps = [
    { title: 'Create your account', body: 'Register with your email address and choose your account preferences.' },
    { title: 'Pick a subscription', body: 'Compare plan duration and the number of access profiles included.' },
    { title: 'Manage your access', body: 'Use your dashboard to review subscription status and profile usage.' },
];

function formatAmount(amount: number, currency: string) {
    return `${new Intl.NumberFormat('en', { maximumFractionDigits: 0 }).format(amount)} ${currency}`;
}

function CheckIcon() {
    return <svg aria-hidden="true" viewBox="0 0 20 20" className="size-4 shrink-0 text-emerald-700" fill="none"><path d="m4 10 4 4 8-8" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" /></svg>;
}

function ShieldIcon() {
    return <svg aria-hidden="true" viewBox="0 0 24 24" className="size-5" fill="none"><path d="M12 3 19 6v5c0 4.8-2.9 8.2-7 10-4.1-1.8-7-5.2-7-10V6l7-3Z" stroke="currentColor" strokeWidth="1.6" /><path d="m9 12 2 2 4-4" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" /></svg>;
}

function LockIcon() {
    return <svg aria-hidden="true" viewBox="0 0 24 24" className="size-4" fill="none"><rect x="5" y="10" width="14" height="11" rx="2" stroke="currentColor" strokeWidth="1.6" /><path d="M8 10V7a4 4 0 1 1 8 0v3" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" /></svg>;
}
