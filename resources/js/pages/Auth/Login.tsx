import { Form, Head, Link } from '@inertiajs/react';

export default function Login() {
    return (
        <main className="flex min-h-screen items-center justify-center bg-[#f6f7f9] px-5 py-12 text-slate-900">
            <Head title="Sign in · Outline VPN" />
            <section className="w-full max-w-[420px] rounded-2xl border border-slate-200 bg-white p-8 shadow-sm">
                <div className="mb-9 flex items-center gap-3">
                    <div className="grid size-10 place-items-center rounded-xl bg-emerald-700 text-lg font-bold text-white">O</div>
                    <div><p className="font-semibold tracking-tight">Outline VPN</p><p className="text-xs text-slate-500">Secure account access</p></div>
                </div>
                <h1 className="text-2xl font-semibold tracking-tight">Welcome back</h1>
                <p className="mt-2 text-sm text-slate-500">Sign in to manage your VPN account.</p>
                <Form action="/login" method="post" className="mt-8 space-y-5">
                    {({ errors, processing }) => <>
                        <label className="block text-sm font-medium">Email address
                            <input name="email" type="email" autoComplete="username" required className="mt-2 h-11 w-full rounded-lg border border-slate-200 px-3 outline-none transition focus:border-emerald-700 focus:ring-2 focus:ring-emerald-700/10" />
                            {errors.email && <span className="mt-1 block text-xs text-red-600">{errors.email}</span>}
                        </label>
                        <label className="block text-sm font-medium">Password
                            <input name="password" type="password" autoComplete="current-password" required className="mt-2 h-11 w-full rounded-lg border border-slate-200 px-3 outline-none transition focus:border-emerald-700 focus:ring-2 focus:ring-emerald-700/10" />
                            {errors.password && <span className="mt-1 block text-xs text-red-600">{errors.password}</span>}
                        </label>
                        <div className="text-right"><Link href="/forgot-password" className="text-xs font-medium text-emerald-800">Forgot password?</Link></div>
                        <label className="flex items-center gap-2 text-sm text-slate-600"><input name="remember" type="checkbox" value="true" className="size-4 accent-emerald-700" />Keep me signed in</label>
                        <button disabled={processing} className="h-11 w-full rounded-lg bg-emerald-700 font-medium text-white transition hover:bg-emerald-800 disabled:opacity-60">{processing ? 'Signing in…' : 'Sign in'}</button>
                    </>}
                </Form>
                <p className="mt-6 text-center text-sm text-slate-500">New to Outline VPN? <Link href="/register" className="font-medium text-emerald-800">Create an account</Link></p>
            </section>
        </main>
    );
}
