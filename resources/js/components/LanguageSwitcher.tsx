import { Form } from '@inertiajs/react';

export default function LanguageSwitcher({ locale, action = '/account/locale' }: { locale?: string; action?: string }) {
    const current = locale === 'my' ? 'my' : 'en';
    return <div className="flex items-center gap-1 rounded-lg border border-slate-200 bg-slate-50 p-1" aria-label="Language">
        {(['en', 'my'] as const).map(value => <Form key={value} action={action} method="post" className="contents">
            <input type="hidden" name="locale" value={value} />
            <button type="submit" aria-pressed={current === value} className={`rounded-md px-2 py-1 text-xs ${current === value ? 'bg-white font-semibold text-emerald-800 shadow-sm' : 'text-slate-500'}`}>{value === 'en' ? 'EN' : 'မြန်မာ'}</button>
        </Form>)}
    </div>;
}
