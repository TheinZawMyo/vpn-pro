import { Head, Link } from '@inertiajs/react';
import heroArtwork from '../../images/veilnet-hero.svg';
import LanguageSwitcher from '../components/LanguageSwitcher';

interface Plan {
    id: number;
    name: string;
    duration_months: number;
    max_profiles: number;
    amount: number;
    currency: string;
}

interface User {
    name: string;
    role: string;
    locale?: string;
}
interface Props {
    plans: Plan[];
    user: User | null;
    locale: string;
}

type IconName = 'shield' | 'lock' | 'bolt' | 'device' | 'arrow' | 'check';

function Icon({ name, className = 'size-5' }: { name: IconName; className?: string }) {
    const paths: Record<IconName, React.ReactNode> = {
        shield: (
            <>
                <path d="M12 3 19 6v5c0 4.8-2.9 8.2-7 10-4.1-1.8-7-5.2-7-10V6l7-3Z" />
                <path d="m9 12 2 2 4-4" />
            </>
        ),
        lock: (
            <>
                <rect x="5" y="10" width="14" height="11" rx="2" />
                <path d="M8 10V7a4 4 0 0 1 8 0v3m-4 7v-3" />
            </>
        ),
        bolt: <path d="m13 2-8 12h6l-1 8 9-12h-6l1-8Z" />,
        device: (
            <>
                <rect x="3" y="4" width="14" height="11" rx="2" />
                <path d="M7 19h6m-3-4v4" />
                <rect x="18" y="9" width="4" height="10" rx="1" />
            </>
        ),
        arrow: <path d="M5 12h14m-6-6 6 6-6 6" />,
        check: <path d="m5 12 4 4L19 6" />,
    };
    return (
        <svg
            aria-hidden="true"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.6"
            strokeLinecap="round"
            strokeLinejoin="round"
            className={className}
        >
            {paths[name]}
        </svg>
    );
}

function Brand({ light = false }: { light?: boolean }) {
    return (
        <Link
            href="/"
            className={`inline-flex shrink-0 items-center gap-2.5 ${light ? 'text-white' : 'text-[#102e32]'}`}
            aria-label="Veilnet home"
        >
            <span className="grid size-9 place-items-center rounded-xl bg-[#baf5d7] text-[#103e3b]">
                <svg aria-hidden="true" viewBox="0 0 36 36" className="size-7" fill="none">
                    <path
                        d="M8 10.5 18 27l10-16.5M12 10.5l6 10 6-10"
                        stroke="currentColor"
                        strokeWidth="2.6"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                    />
                </svg>
            </span>
            <span className="text-xl font-bold tracking-[-.06em]">
                veilnet<span className="text-[#8cc8b5]">.</span>
            </span>
        </Link>
    );
}

export default function Welcome({ plans, user, locale }: Props) {
    const my = locale === 'my';
    const recommendedPlanId = plans.reduce<Plan | null>((recommended, plan) =>
        recommended === null || plan.amount / plan.duration_months < recommended.amount / recommended.duration_months
            ? plan
            : recommended,
    null)?.id;
    const accountHref = user?.role === 'customer' ? '/dashboard' : '/admin';
    const startHref = user ? accountHref : '/register';
    const features: { icon: IconName; number: string; title: string; body: string }[] = my
        ? [
              {
                  icon: 'shield',
                  number: '01',
                  title: 'Secure by design',
                  body: 'VPN connection ဖြင့် သင့် online အသုံးပြုမှုအတွက် အကာအကွယ်တစ်လွှာ ထပ်ထည့်ပါ။',
              },
              {
                  icon: 'lock',
                  number: '02',
                  title: 'Private by nature',
                  body: 'သင့် access key နှင့် profile များကို သင့်အကောင့်တစ်နေရာတည်းမှ ထိန်းချုပ်ပါ။',
              },
              {
                  icon: 'bolt',
                  number: '03',
                  title: 'Ready to move',
                  body: 'နေ့စဉ် browsing၊ အလုပ်နှင့် ချိတ်ဆက်အသုံးပြုမှုအတွက် ရိုးရှင်းစွာ စတင်ပါ။',
              },
          ]
        : [
              {
                  icon: 'shield',
                  number: '01',
                  title: 'Secure by design',
                  body: 'Add a layer of protection to your online activity with a VPN connection.',
              },
              {
                  icon: 'lock',
                  number: '02',
                  title: 'Private by nature',
                  body: 'Keep control of your access keys and profiles from one simple account.',
              },
              {
                  icon: 'bolt',
                  number: '03',
                  title: 'Ready to move',
                  body: 'Get connected simply for everyday browsing, work, and everything in between.',
              },
          ];
    const steps = my
        ? [
              { title: 'အကောင့်ဖွင့်ပါ', body: 'အီးမေးလ်လိပ်စာဖြင့် အကောင့်အသစ်ဖွင့်ပါ။' },
              { title: 'သင့် plan ကိုရွေးပါ', body: 'သက်တမ်းနှင့် profile အရေအတွက်ကို နှိုင်းယှဉ်ပြီး ရွေးချယ်ပါ။' },
              { title: 'ချိတ်ဆက်အသုံးပြုပါ', body: 'Profile အဆင်သင့်ဖြစ်ပါက သင့် client app ဖြင့် ချိတ်ဆက်ပါ။' },
          ]
        : [
              { title: 'Create an account', body: 'Sign up with your email address to get started.' },
              { title: 'Choose your plan', body: 'Find the duration and number of profiles that fit your life.' },
              { title: 'Make your connection', body: 'Once your profile is ready, connect using your client app.' },
          ];

    return (
        <div className="min-h-screen bg-[#f5f7f3] text-[#132e31]">
            <Head title={my ? 'Veilnet — လုံခြုံသော VPN အသုံးပြုမှု' : 'Veilnet — a little more freedom online'} />
            <div className="overflow-hidden bg-[#f1f5ee]">
                <header className="relative z-10 border-b border-white/10 bg-[#071b22]">
                    <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-x-4 gap-y-3 px-5 py-4 sm:px-8">
                        <Brand light />
                        <nav className="flex items-center gap-3 sm:gap-6" aria-label="Main navigation">
                            <a
                                href="#why-veilnet"
                                className="hidden text-sm text-white/70 transition hover:text-white lg:inline"
                            >
                                {my ? 'အကြောင်း' : 'Why Veilnet'}
                            </a>
                            <a
                                href="#plans"
                                className="hidden text-sm text-white/70 transition hover:text-white sm:inline"
                            >
                                {my ? 'Plan များ' : 'Plans'}
                            </a>
                            <LanguageSwitcher locale={locale} action="/locale" />
                            {user ? (
                                <Link
                                    href={accountHref}
                                    className="rounded-full bg-[#baf5d7] px-4 py-2.5 text-xs font-semibold text-[#103b36] transition hover:bg-white sm:text-sm"
                                >
                                    {my ? 'ကျွန်ုပ်၏အကောင့်' : 'My account'}
                                </Link>
                            ) : (
                                <>
                                    <Link
                                        href="/login"
                                        className="hidden text-sm font-medium text-white/80 hover:text-white sm:inline"
                                    >
                                        {my ? 'ဝင်ရန်' : 'Sign in'}
                                    </Link>
                                    <Link
                                        href="/register"
                                        className="rounded-full bg-[#baf5d7] px-4 py-2.5 text-xs font-semibold text-[#103b36] transition hover:bg-white sm:px-5 sm:text-sm"
                                    >
                                        {my ? 'စတင်ရန်' : 'Get started'}
                                    </Link>
                                </>
                            )}
                        </nav>
                    </div>
                </header>

                <main className="mx-auto max-w-7xl px-5 pb-12 pt-12 sm:px-8 sm:pb-16 sm:pt-16 lg:pb-20 lg:pt-20">
                    <div className="grid items-center gap-12 lg:grid-cols-[1fr_1fr] lg:gap-14">
                        <div className="max-w-xl lg:py-10">
                            <p className="inline-flex items-center gap-2.5 text-xs font-bold uppercase tracking-[.18em] text-[#347d6b]">
                                <span className="h-px w-8 bg-[#54a58b]" />
                                {my ? 'သင့်အတွက် ပိုမိုလွတ်လပ်သော အင်တာနက်' : 'A little more freedom online'}
                            </p>
                            <h1 className="mt-7 text-5xl font-semibold leading-[1.08] tracking-[-.055em] text-[#102e31] sm:text-6xl lg:text-[4.6rem]">
                                {my ? (
                                    <>
                                        သင့်ကမ္ဘာကို{' '}
                                        <span className="font-serif font-normal italic text-[#397f6c]">လုံခြုံစွာ</span>{' '}
                                        ချိတ်ဆက်ပါ။
                                    </>
                                ) : (
                                    <>
                                        A safer place to{' '}
                                        <span className="font-serif font-normal italic text-[#397f6c]">be online.</span>
                                    </>
                                )}
                            </h1>
                            <p className="mt-6 max-w-md text-base leading-8 text-[#61776e] sm:text-lg">
                                {my
                                    ? 'အလုပ်လုပ်ချိန်၊ ရှာဖွေကြည့်ရှုချိန်၊ ဘယ်နေရာမှာမဆို သင့်အတွက် လုံခြုံပြီး ရိုးရှင်းသော VPN access။'
                                    : 'Make space for a more secure, private connection. Simple VPN access for wherever your day takes you.'}
                            </p>
                            <div className="mt-9 flex flex-wrap items-center gap-5">
                                <Link
                                    href={startHref}
                                    className="inline-flex items-center gap-8 rounded-full bg-[#123e39] px-6 py-4 text-sm font-semibold text-white transition hover:bg-[#246453]"
                                >
                                    {user
                                        ? my
                                            ? 'အကောင့်သို့သွားရန်'
                                            : 'Open my account'
                                        : my
                                          ? 'စတင်အသုံးပြုရန်'
                                          : 'Get started'}
                                    <Icon name="arrow" className="size-4" />
                                </Link>
                                <a
                                    href="#how-it-works"
                                    className="inline-flex items-center gap-2 text-sm font-semibold text-[#245d50] transition hover:text-[#102e31]"
                                >
                                    {my ? 'အသုံးပြုပုံ' : 'See how it works'} <Icon name="arrow" className="size-4" />
                                </a>
                            </div>
                            <div className="mt-12 flex flex-wrap gap-x-7 gap-y-4 border-t border-[#d5e2d6] pt-6 text-xs font-semibold uppercase tracking-[.12em] text-[#516c60]">
                                <span className="flex items-center gap-2">
                                    <Icon name="shield" className="size-4 text-[#39866e]" /> Secure
                                </span>
                                <span className="flex items-center gap-2">
                                    <Icon name="lock" className="size-4 text-[#39866e]" /> Private
                                </span>
                                <span className="flex items-center gap-2">
                                    <Icon name="bolt" className="size-4 text-[#39866e]" /> Fast
                                </span>
                            </div>
                        </div>
                        <div className="relative min-h-[380px] overflow-hidden rounded-[2rem] bg-[#0a2e33] shadow-xl shadow-[#173d31]/10 sm:min-h-[480px] lg:min-h-[570px]">
                            <div
                                aria-hidden="true"
                                className="absolute inset-0 bg-cover bg-center"
                                style={{ backgroundImage: `url(${heroArtwork})` }}
                            />
                            <div
                                aria-hidden="true"
                                className="absolute inset-0 bg-gradient-to-t from-[#071e23]/90 via-[#071e23]/10 to-[#071e23]/20"
                            />
                            <div className="absolute left-6 right-6 top-6 flex items-center justify-between text-white sm:left-8 sm:right-8 sm:top-8">
                                <span className="flex items-center gap-2 text-xs font-semibold uppercase tracking-[.16em]">
                                    <Icon name="shield" className="size-4 text-[#baf5d7]" /> Veilnet
                                </span>
                                <span className="rounded-full border border-white/25 bg-[#0b292c]/40 px-3 py-1.5 text-[10px] font-medium uppercase tracking-[.12em] text-[#d3f5e4]">
                                    {my ? 'သင့်နေ့စဉ်အတွက်' : 'For every day'}
                                </span>
                            </div>
                            <div className="absolute bottom-6 left-6 right-6 rounded-2xl border border-white/20 bg-[#103b3b]/80 p-5 text-white backdrop-blur-md sm:bottom-8 sm:left-8 sm:right-8 sm:p-6">
                                <div className="flex items-center gap-4">
                                    <span className="grid size-12 shrink-0 place-items-center rounded-xl bg-[#baf5d7] text-[#164a40]">
                                        <Icon name="device" className="size-6" />
                                    </span>
                                    <div>
                                        <p className="text-sm font-semibold">
                                            {my ? 'သင့်စက်တိုင်းအတွက် ပိုမိုလွတ်လပ်မှု' : 'More freedom on your devices'}
                                        </p>
                                        <p className="mt-1 text-xs leading-5 text-[#bed8cd]">
                                            {my ? 'ဖုန်းနှင့် ကွန်ပျူတာများတွင် ချိတ်ဆက်ပါ' : 'Connect from your phone or computer'}
                                        </p>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>
                </main>
            </div>

            <section id="why-veilnet" className="mx-auto max-w-7xl px-5 py-20 sm:px-8 sm:py-28">
                <div className="grid gap-7 lg:grid-cols-[.8fr_1.2fr] lg:gap-20">
                    <div>
                        <p className="text-xs font-bold uppercase tracking-[.2em] text-[#367d6f]">
                            {my ? 'ဘာကြောင့် Veilnet လဲ' : 'A better kind of connection'}
                        </p>
                        <h2 className="mt-4 max-w-md text-4xl font-semibold leading-[1.12] tracking-[-.045em] sm:text-5xl">
                            {my ? 'စိတ်ချလက်ချ၊ ကိုယ့်ပုံစံအတိုင်း။' : 'More life online. Less to worry about.'}
                        </h2>
                    </div>
                    <p className="max-w-xl self-end text-base leading-8 text-[#657975]">
                        {my
                            ? 'လုံခြုံမှုနဲ့ privacy ကို ရှုပ်ထွေးစရာမလိုဘဲ နေ့စဉ်အသုံးပြုနိုင်ဖို့ Veilnet က ကူညီပေးပါတယ်။'
                            : 'Good privacy should feel effortless. Veilnet brings your VPN access and account together, so you can get on with your day.'}
                    </p>
                </div>
                <div className="mt-12 grid gap-4 md:grid-cols-3">
                    {features.map((feature) => (
                        <article
                            key={feature.number}
                            className="rounded-[1.5rem] border border-[#dce7df] bg-white p-7 sm:p-8"
                        >
                            <div className="flex items-start justify-between">
                                <span className="grid size-12 place-items-center rounded-2xl bg-[#e7f6ed] text-[#277a65]">
                                    <Icon name={feature.icon} />
                                </span>
                                <span className="text-xs font-medium text-[#9eafa7]">{feature.number} / 03</span>
                            </div>
                            <h3 className="mt-12 text-xl font-semibold tracking-tight">{feature.title}</h3>
                            <p className="mt-3 text-sm leading-7 text-[#687c76]">{feature.body}</p>
                        </article>
                    ))}
                </div>
            </section>

            <section id="how-it-works" className="bg-[#e7efe8]">
                <div className="mx-auto grid max-w-7xl gap-12 px-5 py-20 sm:px-8 sm:py-24 lg:grid-cols-2 lg:gap-20">
                    <div>
                        <p className="text-xs font-bold uppercase tracking-[.2em] text-[#367d6f]">
                            {my ? 'ရိုးရှင်းစွာ စတင်ပါ' : 'Simple from the start'}
                        </p>
                        <h2 className="mt-4 max-w-md text-4xl font-semibold leading-[1.12] tracking-[-.045em] sm:text-5xl">
                            {my ? 'အဆင့်အနည်းငယ်နဲ့ ချိတ်ဆက်ပါ။' : 'A little setup. A lot more freedom.'}
                        </h2>
                        <div className="mt-9 inline-flex items-center gap-4 rounded-2xl border border-[#cbded0] bg-white/65 p-4 pr-7">
                            <span className="grid size-12 place-items-center rounded-xl bg-[#153d3c] text-[#baf5d7]">
                                <Icon name="device" className="size-6" />
                            </span>
                            <div>
                                <p className="text-sm font-semibold">{my ? 'သင့်စက်များအတွက်' : 'Made for your devices'}</p>
                                <p className="mt-1 text-xs text-[#657975]">
                                    {my ? 'လက်ရှိ Outline client ဖြင့် ချိတ်ဆက်နိုင်သည်' : 'Connect using the Outline client'}
                                </p>
                            </div>
                        </div>
                        <p className="mt-4 max-w-sm text-xs leading-6 text-[#657975]">
                            {my
                                ? 'လက်ရှိ Outline profile များကိုသာ အသုံးပြုနိုင်ပြီး WireGuard provisioning ကို ပြင်ဆင်နေဆဲဖြစ်သည်။'
                                : 'Outline profiles are currently available. WireGuard provisioning is not yet available.'}
                        </p>
                    </div>
                    <div className="divide-y divide-[#cbded0]">
                        {steps.map((step, index) => (
                            <article key={step.title} className="flex gap-6 py-6 first:pt-0 last:pb-0">
                                <span className="grid size-10 shrink-0 place-items-center rounded-full border border-[#accabb] text-xs font-semibold text-[#347665]">
                                    0{index + 1}
                                </span>
                                <div>
                                    <h3 className="text-lg font-semibold">{step.title}</h3>
                                    <p className="mt-2 text-sm leading-7 text-[#657975]">{step.body}</p>
                                </div>
                            </article>
                        ))}
                    </div>
                </div>
            </section>

            <section id="plans" className="mx-auto max-w-7xl px-5 py-20 sm:px-8 sm:py-28">
                <div className="flex flex-wrap items-end justify-between gap-5">
                    <div>
                        <p className="text-xs font-bold uppercase tracking-[.2em] text-[#367d6f]">
                            {my ? 'သင့်အတွက် ရွေးချယ်မှုများ' : 'Find your fit'}
                        </p>
                        <h2 className="mt-4 text-4xl font-semibold tracking-[-.045em] sm:text-5xl">
                            {my ? 'သင့်အတွက် သင့်တော်သော plan။' : 'Your connection, your plan.'}
                        </h2>
                        <p className="mt-4 text-sm leading-7 text-[#657975]">
                            {my
                                ? 'Plan သက်တမ်းနှင့် ပါဝင်သော profile အရေအတွက်ကို နှိုင်းယှဉ်ပါ။'
                                : 'Choose the duration and profile allowance that work for you.'}
                        </p>
                    </div>
                    <Link
                        href={startHref}
                        className="inline-flex items-center gap-2 text-sm font-semibold text-[#287760] hover:text-[#133c32]"
                    >
                        {user ? (my ? 'အကောင့်သို့သွားရန်' : 'Go to account') : my ? 'အကောင့်ဖွင့်ရန်' : 'Create an account'}{' '}
                        <Icon name="arrow" className="size-4" />
                    </Link>
                </div>
                {plans.length === 0 ? (
                    <div className="mt-10 rounded-3xl border border-dashed border-[#b9cfc1] bg-white p-10 text-center text-sm text-[#657975]">
                        {my
                            ? 'Plan များ ပြင်ဆင်နေပါသည်။ နောက်မှပြန်လာကြည့်ပါ။'
                            : 'Plans are being prepared. Please check back soon.'}
                    </div>
                ) : (
                    <div className="mt-12 overflow-hidden rounded-[2rem] border border-[#dce7df] bg-white shadow-[0_24px_80px_-48px_rgba(18,62,57,.28)]">
                        <div className="hidden grid-cols-[1.2fr_.8fr_.8fr_auto] gap-6 bg-[#f3f8f4] px-8 py-4 text-[10px] font-bold uppercase tracking-[.18em] text-[#71837b] sm:grid">
                            <span>{my ? 'Plan' : 'Plan'}</span><span>{my ? 'သက်တမ်း' : 'Duration'}</span><span>{my ? 'ပါဝင်မှု' : 'Includes'}</span><span>{my ? 'ဈေးနှုန်း' : 'Price'}</span>
                        </div>
                        <div className="divide-y divide-[#edf2ed]">
                            {plans.map((plan, index) => {
                                const recommended = plan.id === recommendedPlanId;
                                return (
                                    <article key={plan.id} className={`grid gap-5 px-6 py-6 sm:grid-cols-[1.2fr_.8fr_.8fr_auto] sm:items-center sm:gap-6 sm:px-8 ${recommended ? 'bg-[#eaf6ee]' : 'bg-white'}`}>
                                        <div className="flex items-center gap-4">
                                            <span className={`grid size-11 shrink-0 place-items-center rounded-2xl text-sm font-semibold ${recommended ? 'bg-[#123e39] text-white' : 'bg-[#f0f5f1] text-[#367d6f]'}`}>{String(index + 1).padStart(2, '0')}</span>
                                            <div>
                                                <p className="font-semibold text-[#123e39]">{plan.name}</p>
                                                {recommended && <span className="mt-1 inline-flex rounded-full bg-[#d3ecdc] px-2.5 py-1 text-[10px] font-bold uppercase tracking-wider text-[#246453]">{my ? 'အကြံပြုထားသည်' : 'Best value'}</span>}
                                            </div>
                                        </div>
                                        <div><p className="text-[10px] font-bold uppercase tracking-[.16em] text-[#8a9a91] sm:hidden">{my ? 'သက်တမ်း' : 'Duration'}</p><p className="mt-1 text-sm font-medium text-[#405a50]">{plan.duration_months} {my ? 'လ' : plan.duration_months === 1 ? 'month' : 'months'}</p></div>
                                        <div><p className="text-[10px] font-bold uppercase tracking-[.16em] text-[#8a9a91] sm:hidden">{my ? 'ပါဝင်မှု' : 'Includes'}</p><p className="mt-1 flex items-center gap-2 text-sm text-[#405a50]"><Icon name="check" className="size-4 shrink-0 text-[#367d6f]" />{my ? `Profile ${plan.max_profiles} ခုအထိ` : `Up to ${plan.max_profiles} profiles`}</p></div>
                                        <div className="flex items-center justify-between gap-4 border-t border-[#edf2ed] pt-4 sm:block sm:border-0 sm:pt-0 sm:text-right">
                                            <p className="text-xl font-semibold tracking-tight text-[#123e39]">{formatAmount(plan.amount, plan.currency)}</p>
                                            <Link href={startHref} className="inline-flex items-center gap-2 rounded-full bg-[#123e39] px-5 py-3 text-sm font-semibold text-white transition hover:bg-[#246453]">{my ? 'ရွေးချယ်ရန်' : 'Choose plan'}<Icon name="arrow" className="size-4" /></Link>
                                        </div>
                                    </article>
                                );
                            })}
                        </div>
                    </div>
                )}
            </section>
            <footer className="bg-[#0a2528] text-white">
                <div className="mx-auto flex max-w-7xl flex-col gap-6 px-5 py-10 sm:flex-row sm:items-center sm:justify-between sm:px-8">
                    <div>
                        <Brand light />
                        <p className="mt-3 text-sm text-[#a6c0b7]">
                            {my ? 'သင့်အတွက် ပိုမိုလွတ်လပ်သော အင်တာနက်။' : 'A little more freedom online.'}
                        </p>
                    </div>
                    <div className="flex flex-wrap items-center gap-5 text-xs text-[#a6c0b7]">
                        <a href="#how-it-works" className="hover:text-white">
                            {my ? 'အသုံးပြုပုံ' : 'How it works'}
                        </a>
                        <a href="#plans" className="hover:text-white">
                            {my ? 'Plan များ' : 'Plans'}
                        </a>
                        <span>© {new Date().getFullYear()} Veilnet</span>
                    </div>
                </div>
            </footer>
        </div>
    );
}

function formatAmount(amount: number, currency: string) {
    return `${new Intl.NumberFormat('en', { maximumFractionDigits: 0 }).format(amount)} ${currency}`;
}
