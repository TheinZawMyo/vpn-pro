import { Form, Head, Link } from '@inertiajs/react';

export default function Register() {
    return (
        <main className="flex min-h-screen items-center justify-center bg-slate-50 px-5 py-12 text-slate-900">
            <Head title="Create account · Outline VPN" />
            <section className="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-8 shadow-sm">
                <p className="text-sm font-semibold text-emerald-800">Outline VPN</p>
                <h1 className="mt-6 text-2xl font-semibold">Create your account</h1>
                <p className="mt-2 text-sm text-slate-500">Create an account to manage your VPN subscription and access profiles.</p>
                <Form action="/register" method="post" className="mt-7 space-y-4">
                    {({ errors, processing }) => <>
                        <Field label="Name" name="name" type="text" autoComplete="name" error={errors.name} />
                        <Field label="Email address" name="email" type="email" autoComplete="email" error={errors.email} />
                        <Field label="Password" name="password" type="password" autoComplete="new-password" error={errors.password} />
                        <Field label="Confirm password" name="password_confirmation" type="password" autoComplete="new-password" />
                        <Check name="terms_accepted" label="I accept the Terms of Service." error={errors.terms_accepted} />
                        <Check name="privacy_accepted" label="I have read the Privacy Notice." error={errors.privacy_accepted} />
                        <button disabled={processing} className="h-11 w-full rounded-lg bg-emerald-700 font-medium text-white hover:bg-emerald-800 disabled:opacity-60">{processing ? 'Creating account…' : 'Create account'}</button>
                    </>}
                </Form>
                <p className="mt-6 text-center text-sm text-slate-500">Already registered? <Link href="/login" className="font-medium text-emerald-800">Sign in</Link></p>
            </section>
        </main>
    );
}

function Field({ label, name, type, autoComplete, error }: { label: string; name: string; type: string; autoComplete?: string; error?: string }) {
    return <label className="block text-sm font-medium">{label}<input name={name} type={type} autoComplete={autoComplete} required className="mt-2 h-11 w-full rounded-lg border border-slate-200 px-3 outline-none focus:border-emerald-700 focus:ring-2 focus:ring-emerald-700/10" />{error && <span className="mt-1 block text-xs text-red-600">{error}</span>}</label>;
}

function Check({ name, label, error }: { name: string; label: string; error?: string }) {
    return <label className="flex items-start gap-2 text-sm text-slate-600"><input name={name} type="checkbox" value="true" required className="mt-0.5 size-4 accent-emerald-700" /><span>{label}{error && <span className="mt-1 block text-xs text-red-600">{error}</span>}</span></label>;
}
