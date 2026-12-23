import { useState } from "react";
import { Form, Head, Link } from "@inertiajs/react";
import LanguageSwitcher from "../../components/LanguageSwitcher";

interface User {
  name: string;
  email: string;
  locale?: string;
}
interface Subscription {
  plan: string;
  status: string;
  starts_at: string;
  ends_at: string | null;
  amount: number;
  currency: string;
  billing_period: string;
  max_profiles: number;
  grace_period_days: number;
  cancel_at_period_end: boolean;
}
interface Profile {
  id: number;
  name: string;
  protocol: string;
  region_code: string;
  status: string;
  bytes_used: number;
  revoked_at: string | null;
  created_at: string;
  last_config_retrieved_at: string | null;
  last_activity_at: string | null;
  assigned_node_id: string | null;
}
interface LimitRequest {
  id: number;
  requested_limit: number;
  reason: string;
  status: string;
  created_at: string;
}
interface RegionNode {
  id: number;
  name: string;
  protocol: string;
  region_code: string;
  country: string;
  city: string;
  city_verified: boolean;
  endpoint: string;
  status: string;
  maintenance_note: string | null;
  capacity: number;
  allocated: number;
  latency_ms: number | null;
  latency_checked_at: string | null;
}
interface Plan {
  id: number;
  name: string;
  billing_period: string;
  amount: number;
  currency: string;
  max_profiles: number;
}
interface Payment {
  id: number;
  plan_name: string;
  amount: number;
  currency: string;
  method: string;
  transaction_reference: string;
  status: string;
  review_reason: string | null;
  refund_status: string | null;
  refund_request_reason: string | null;
  refund_review_reason: string | null;
  created_at: string;
}
interface Announcement {
  id: number;
  title: string;
  body: string;
  severity: string;
}
interface WireGuardConfig {
  protocol: string;
  profile_id: number;
  profile_name: string;
  interface_name: string;
  address: string;
  dns_servers: string[];
  allowed_routes: string[];
  client_public_key: string;
  peer: {
    public_key: string;
    endpoint: string;
    allowed_ips: string[];
    persistent_keepalive: number;
  };
}
interface Props {
  user: User;
  subscription: Subscription | null;
  profiles: Profile[];
  activeProfiles: number;
  availableProfiles: number;
  allowedProtocols: string[];
  allowedRegions: string[];
  regionNodes: RegionNode[];
  profileRequestKey: string;
  limitRequests: LimitRequest[];
  plans: Plan[];
  payments: Payment[];
  paymentRequestKey: string;
  announcements: Announcement[];
  flash?: { status?: string };
}

export default function Dashboard({
  user,
  subscription,
  profiles,
  activeProfiles,
  availableProfiles,
  allowedProtocols,
  allowedRegions,
  regionNodes,
  profileRequestKey,
  limitRequests,
  plans,
  payments,
  paymentRequestKey,
  announcements,
  flash,
}: Props) {
  const my = user.locale === "my";
  const activeSubscription = subscription?.status === "active";

  return (
    <div className="min-h-screen bg-slate-50 text-slate-900">
      <Head title={my ? "သင်၏ VPN · Veilnet" : "Your VPN · Veilnet"} />
      <header className="border-b border-slate-200 bg-white">
        <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-3 px-5 py-4">
          <Link href="/dashboard" className="font-semibold text-emerald-800">
            Veilnet
          </Link>
          <div className="flex flex-wrap items-center gap-3">
            <span className="hidden text-sm text-slate-500 sm:inline">
              {user.name}
            </span>
            <Link
              href="/dashboard/guide"
              className="text-sm font-medium text-emerald-800"
            >
              {my ? "အသုံးပြုနည်း" : "Guide"}
            </Link>
            <Link href="/account/settings" className="text-sm text-emerald-800">
              {my ? "ဆက်တင်များ" : "Settings"}
            </Link>
            <Link href="/support" className="text-sm text-emerald-800">
              Support
            </Link>
            <LanguageSwitcher locale={user.locale} />
            <Form action="/logout" method="post">
              <button className="rounded-lg border border-slate-200 px-3 py-2 text-sm text-slate-600 hover:bg-slate-50">
                {my ? "ထွက်ရန်" : "Sign out"}
              </button>
            </Form>
          </div>
        </div>
      </header>
      <main className="mx-auto max-w-6xl space-y-4 px-5 py-9">
        {announcements.map((item) => (
          <article
            key={item.id}
            className="rounded-xl border border-sky-200 bg-sky-50 p-4"
          >
            <h2 className="font-semibold">{item.title}</h2>
            <p className="mt-1 whitespace-pre-wrap text-sm">{item.body}</p>
          </article>
        ))}
        <div>
          <p className="text-sm font-medium text-emerald-800">
            {my ? "ဖောက်သည်စာမျက်နှာ" : "Customer portal"}
          </p>
          <h1 className="mt-2 text-3xl font-semibold tracking-tight">
            {my
              ? `မင်္ဂလာပါ၊ ${user.name.split(" ")[0]}`
              : `Welcome, ${user.name.split(" ")[0]}`}
          </h1>
          <p className="mt-2 text-slate-500">
            {my
              ? "သင်၏ subscription နှင့် VPN profile များကို စီမံပါ။"
              : "Manage your subscription and VPN access profiles."}
          </p>
        </div>
        {flash?.status && (
          <p
            role="status"
            className="mt-5 rounded-lg bg-emerald-50 p-3 text-sm text-emerald-800"
          >
            {flash.status}
          </p>
        )}
        <div className="mt-7 grid gap-4 md:grid-cols-3">
          <Card
            title={my ? "Subscription" : "Subscription"}
            value={
              subscription?.plan ?? (my ? "လက်ရှိ plan မရှိပါ" : "No active plan")
            }
            detail={
              subscription
                ? `${subscription.status} · ${formatDate(subscription.starts_at)} မှစ · ${subscription.ends_at ? `${formatDate(subscription.ends_at)} အထိ` : "သက်တမ်းကုန်ဆုံးရက် မရှိ"} · ${formatAmount(subscription.amount, subscription.currency)}`
                : my
                  ? "စတင်ရန် plan တစ်ခုရွေးပါ"
                  : "Choose a plan to get started"
            }
          />
          <Card
            title={my ? "Profile အရေအတွက်" : "Profile slots"}
            value={
              subscription
                ? `${activeProfiles} / ${subscription.max_profiles}`
                : `${activeProfiles} / —`
            }
            detail={
              subscription
                ? `${availableProfiles} နေရာလွတ်`
                : my
                  ? "ရနိုင်သောနေရာကိုကြည့်ရန် plan limit လိုအပ်သည်"
                  : "A plan limit is required to show available slots"
            }
          />
          <Card
            title={my ? "အီးမေးလ်" : "Email"}
            value={user.email}
            detail={my ? "အကောင့်အီးမေးလ်" : "Account email"}
          />
        </div>
        {subscription?.cancel_at_period_end && (
          <p className="mt-5 rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900">
            This subscription is set to end on{" "}
            {subscription.ends_at
              ? formatDate(subscription.ends_at)
              : "its current term end"}
            .
          </p>
        )}
        {subscription?.status === "active" &&
          !subscription.cancel_at_period_end && (
            <Form
              action="/dashboard/subscription/cancellation"
              method="post"
              className="mt-5"
            >
              <button className="rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-600 hover:border-red-300 hover:text-red-700">
                {my ? "သက်တမ်းကုန်ချိန်တွင် ပယ်ဖျက်ရန်" : "Cancel at end of term"}
              </button>
            </Form>
          )}
        <section className="mt-6 overflow-hidden rounded-xl border border-slate-200 bg-white">
          <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 px-5 py-4">
            <div>
              <h2 className="font-semibold">
                {my ? "VPN အသုံးပြုခွင့် profile များ" : "VPN access profiles"}
              </h2>
              <p className="mt-1 text-sm text-slate-500">
                {my
                  ? "Profile status သည် စနစ်ပြင်ဆင်မှုအခြေအနေဖြစ်ပြီး device ချိတ်ဆက်မှုကို မပြပါ။"
                  : "Profile status shows provisioning state, not whether a device is connected."}
              </p>
            </div>
            <span className="rounded-full bg-slate-100 px-3 py-1 text-xs text-slate-600">
              {profiles.length} {my ? "ခု" : "total"}
            </span>
          </div>
          <CreateProfileForm
            my={my}
            enabled={activeSubscription && availableProfiles > 0}
            protocols={allowedProtocols}
            regions={allowedRegions}
            regionNodes={regionNodes}
            idempotencyKey={profileRequestKey}
          />
          {profiles.length === 0 ? (
            <div className="border-t border-slate-100 px-5 py-10 text-center">
              <p className="font-medium">
                {my ? "Profile မရှိသေးပါ။" : "No profiles yet"}
              </p>
              <p className="mt-2 text-sm text-slate-500">
                {my
                  ? "နေရာတစ်ခုယူရန် profile request တင်ပါ။ Operations အဖွဲ့က ပြင်ဆင်ပြီး status ကိုပြောင်းပေးပါမည်။"
                  : "Create a profile request to reserve a slot. Operations will provision it and update its status."}
              </p>
            </div>
          ) : (
            <div className="divide-y divide-slate-100 border-t border-slate-100">
              {profiles.map((profile) => (
                <article
                  key={profile.id}
                  className="grid gap-4 px-5 py-4 md:grid-cols-[1fr_auto]"
                >
                  <div>
                    <div className="flex flex-wrap items-center gap-2">
                      <h3 className="text-sm font-medium">{profile.name}</h3>
                      <StatusPill status={profile.status} my={my} />
                    </div>
                    <p className="mt-1 text-xs text-slate-500">
                      {profile.protocol} · {profile.region_code} ·{" "}
                      {my ? "ဖန်တီးချိန်" : "created"}{" "}
                      {formatDate(profile.created_at)} ·{" "}
                      {formatBytes(profile.bytes_used)}{" "}
                      {my ? "အသုံးပြုမှု" : "recorded usage"}
                    </p>
                    <p className="mt-1 text-xs text-slate-500">
                      {my ? "နောက်ဆုံး config ရယူချိန်" : "Last config retrieval"}:{" "}
                      {profile.last_config_retrieved_at
                        ? formatDate(profile.last_config_retrieved_at)
                        : my
                          ? "မှတ်တမ်းမရှိ"
                          : "Never recorded"}
                      {profile.last_activity_at
                        ? ` · ${my ? "နောက်ဆုံးအသုံးပြုချိန်" : "Recent activity"}: ${formatDate(profile.last_activity_at)}`
                        : ""}
                    </p>
                    <ProfileConfig profile={profile} my={my} />
                  </div>
                  <div className="flex flex-wrap items-start gap-2">
                    <Form
                      action={`/dashboard/profiles/${profile.id}`}
                      method="patch"
                      className="flex gap-2"
                    >
                      <label
                        className="sr-only"
                        htmlFor={`profile-name-${profile.id}`}
                      >
                        {my ? "Profile အမ" : "Profile name"}
                      </label>
                      <input
                        id={`profile-name-${profile.id}`}
                        name="name"
                        defaultValue={profile.name}
                        maxLength={120}
                        required
                        className="h-9 w-36 rounded-lg border border-slate-200 px-2 text-xs"
                      />
                      <button className="h-9 rounded-lg border border-slate-200 px-3 text-xs">
                        {my ? "အမည်ပြောင်း" : "Rename"}
                      </button>
                    </Form>
                    {profile.status !== "revoked" &&
                      profile.status !== "revoking" && (
                        <Form
                          action={`/dashboard/profiles/${profile.id}`}
                          method="delete"
                          onSubmit={(event) => {
                            if (
                              !window.confirm(
                                `${my ? "ပယ်ဖျက်ရန်တောင်းဆိုမလား" : "Request revocation of"} ${profile.name}?`,
                              )
                            )
                              event.preventDefault();
                          }}
                        >
                          <button className="h-9 rounded-lg border border-red-200 px-3 text-xs text-red-700">
                            {my ? "ပယ်ဖျက်ရန်" : "Revoke"}
                          </button>
                        </Form>
                      )}
                  </div>
                </article>
              ))}
            </div>
          )}
        </section>
        <section className="mt-5 rounded-xl border border-slate-200 bg-white p-5">
          <h2 className="font-semibold">
            {my ? "Profile slot ထပ်လိုပါသလား။" : "Need more profile slots?"}
          </h2>
          <p className="mt-1 text-sm text-slate-500">
            {my
              ? "လိုအပ်သည့်အကြောင်းပြချက်နှင့်အတူ limit တိုးရန် တောင်းဆိုပါ။"
              : "Request a profile limit review and explain what you need."}
          </p>
          {limitRequests.some((request) => request.status === "pending") ? (
            <p className="mt-4 text-sm font-medium text-amber-800">
              {my
                ? "Profile limit တောင်းဆိုမှုကို စစ်ဆေးနေပါသည်။"
                : "Your profile limit request is awaiting review."}
            </p>
          ) : (
            <Form
              action="/dashboard/profile-limit-requests"
              method="post"
              className="mt-4 grid gap-3 sm:grid-cols-[180px_1fr_auto]"
            >
              {({ errors, processing }) => (
                <>
                  <label className="text-xs font-medium text-slate-600">
                    {my ? "တောင်းဆိုသည့်အရေအတွက်" : "Requested slots"}
                    <input
                      name="requested_limit"
                      type="number"
                      min={subscription ? subscription.max_profiles + 1 : 1}
                      max="100"
                      required
                      className="mt-1.5 h-10 w-full rounded-lg border border-slate-200 px-3"
                    />
                    {errors.requested_limit && (
                      <span className="mt-1 block text-red-600">
                        {errors.requested_limit}
                      </span>
                    )}
                  </label>
                  <label className="text-xs font-medium text-slate-600">
                    {my ? "အကြောင်းပြချက်" : "Reason"}
                    <textarea
                      name="reason"
                      minLength={10}
                      maxLength={1000}
                      required
                      className="mt-1.5 min-h-10 w-full rounded-lg border border-slate-200 px-3 py-2"
                    />
                    {errors.reason && (
                      <span className="mt-1 block text-red-600">
                        {errors.reason}
                      </span>
                    )}
                  </label>
                  <button
                    disabled={processing || !subscription}
                    className="self-end rounded-lg bg-emerald-700 px-4 py-2.5 text-sm font-medium text-white disabled:opacity-50"
                  >
                    {my ? "စစ်ဆေးရန်တင်ပါ" : "Request review"}
                  </button>
                </>
              )}
            </Form>
          )}
        </section>
        <section className="mt-6 rounded-xl border border-slate-200 bg-white p-5">
          <h2 className="font-semibold">
            {my ? "VPN server ဒေသများ" : "Server regions"}
          </h2>
          <p className="mt-1 text-sm text-slate-500">
            {my
              ? "သင့် plan တွင်ပါဝင်သောဒေသများကိုသာ ပြထားသည်။ Latency ကို မကြာသေးမီက စစ်ဆေးထားမှ ပြပါမည်။"
              : "Only regions included in your plan are listed. Latency appears only after a recent probe is recorded."}
          </p>
          {regionNodes.length === 0 ? (
            <p className="mt-4 rounded-lg bg-slate-50 p-4 text-sm text-slate-500">
              {my
                ? "ဤ plan အတွက် server မရှိသေးပါ။"
                : "No server inventory is currently configured for this plan."}
            </p>
          ) : (
            <div className="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
              {regionNodes.map((node) => (
                <article
                  key={node.id}
                  className="rounded-lg border border-slate-200 p-3"
                >
                  <div className="flex items-center justify-between">
                    <h3 className="text-sm font-medium">
                      {node.city_verified && node.city ? `${node.city}, ` : ""}
                      {node.country} ({node.region_code})
                    </h3>
                    <StatusPill status={node.status} my={my} />
                  </div>
                  <p className="mt-1 text-xs text-slate-500">
                    {node.protocol} · {node.allocated}/{node.capacity}{" "}
                    {my ? "အသုံးပြုထား" : "allocated"}
                  </p>
                  <p className="mt-1 text-xs text-slate-500">
                    {node.latency_ms !== null &&
                    node.latency_checked_at &&
                    Date.now() - new Date(node.latency_checked_at).getTime() <
                      15 * 60 * 1000
                      ? `${my ? "တိုင်းတာထားသော latency" : "Measured latency"} ${node.latency_ms} ms`
                      : my
                        ? "Latency မတိုင်းတာရသေးပါ"
                        : "Latency not measured recently"}
                  </p>
                  {node.maintenance_note && (
                    <p className="mt-2 text-xs text-amber-800">
                      {node.maintenance_note}
                    </p>
                  )}
                </article>
              ))}
            </div>
          )}
        </section>
        <section className="mt-5 rounded-xl border border-slate-200 bg-white p-5">
          <h2 className="font-semibold">
            {my ? "Plan ဝယ်ယူရန် (MMK)" : "Pay for a plan (MMK)"}
          </h2>
          <p className="mt-1 text-sm text-slate-500">
            {my
              ? "ဝန်ဆောင်မှု admin ပေးထားသော ငွေလွှဲအချက်အလက်ကိုသုံးပြီး transaction reference တင်ပါ။ Admin အတည်ပြုပြီးမှ subscription စတင်ပါမည်။ ကတ်အချက်အလက် မထည့်ပါနှင့်။"
              : "Use the transfer destination provided by the service administrator, then submit the transaction reference. An administrator verifies it before your subscription starts. Do not enter card details."}
          </p>
          {plans.length === 0 ? (
            <p className="mt-4 text-sm text-slate-500">
              {my
                ? "ဝယ်ယူနိုင်သည့် plan မရှိသေးပါ။"
                : "No plans are available for purchase."}
            </p>
          ) : (
            <Form
              action="/payments"
              method="post"
              className="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-5"
            >
              {({ errors, processing }) => (
                <>
                  <input
                    type="hidden"
                    name="idempotency_key"
                    value={paymentRequestKey}
                  />
                  <label className="text-xs font-medium text-slate-600 lg:col-span-1">
                    {my ? "Plan" : "Plan"}
                    <select
                      name="plan_id"
                      required
                      defaultValue=""
                      className="mt-1.5 h-10 w-full rounded-lg border border-slate-200 px-3"
                    >
                      <option value="" disabled>
                        {my ? "Plan ရွေးပါ" : "Choose plan"}
                      </option>
                      {plans.map((plan) => (
                        <option key={plan.id} value={plan.id}>
                          {plan.name} · {plan.amount.toLocaleString()} MMK
                        </option>
                      ))}
                    </select>
                    {errors.plan_id && (
                      <small className="mt-1 block text-red-600">
                        {errors.plan_id}
                      </small>
                    )}
                  </label>
                  <label className="text-xs font-medium text-slate-600">
                    {my ? "ငွေပေးချေမှုနည်းလမ်း" : "Payment method"}
                    <select
                      name="method"
                      required
                      className="mt-1.5 h-10 w-full rounded-lg border border-slate-200 px-3"
                    >
                      <option value="bank_transfer">Bank transfer</option>
                      <option value="mobile_wallet">Mobile wallet</option>
                      <option value="cash">Cash / in person</option>
                    </select>
                  </label>
                  <label className="text-xs font-medium text-slate-600 lg:col-span-2">
                    {my ? "ငွေလွှဲ reference" : "Transfer reference"}
                    <input
                      name="transaction_reference"
                      required
                      minLength={4}
                      maxLength={120}
                      placeholder={
                        my
                          ? "Transaction ID သို့မဟုတ် receipt number"
                          : "Transaction ID or receipt number"
                      }
                      className="mt-1.5 h-10 w-full rounded-lg border border-slate-200 px-3"
                    />
                    {errors.transaction_reference && (
                      <small className="mt-1 block text-red-600">
                        {errors.transaction_reference}
                      </small>
                    )}
                  </label>
                  <label className="text-xs font-medium text-slate-600">
                    {my ? "မှတ်ချက်" : "Note"}
                    <textarea
                      name="customer_note"
                      maxLength={1000}
                      className="mt-1.5 h-10 w-full rounded-lg border border-slate-200 px-3 py-2"
                    />
                  </label>
                  {errors.payment && (
                    <p className="text-sm text-red-700">{errors.payment}</p>
                  )}
                  <button
                    disabled={processing}
                    className="self-end rounded-lg bg-emerald-700 px-4 py-2.5 text-sm font-medium text-white disabled:opacity-50"
                  >
                    {my ? "စစ်ဆေးရန်တင်ပါ" : "Submit for review"}
                  </button>
                </>
              )}
            </Form>
          )}
          <div className="mt-5 divide-y divide-slate-100 border-t border-slate-100">
            {payments.map((payment) => (
              <article
                key={payment.id}
                className="flex flex-wrap items-center justify-between gap-2 py-3 text-xs"
              >
                <div>
                  <p className="font-medium">
                    {payment.plan_name} · {payment.amount.toLocaleString()} MMK
                  </p>
                  <p className="mt-1 text-slate-500">
                    {payment.method.replace("_", " ")} · ref{" "}
                    {payment.transaction_reference} ·{" "}
                    {formatDate(payment.created_at)}
                  </p>
                  {payment.review_reason && (
                    <p className="mt-1 text-slate-500">
                      {my ? "စစ်ဆေးချက်" : "Review"}: {payment.review_reason}
                    </p>
                  )}
                  {payment.refund_request_reason && (
                    <p className="mt-1 text-slate-500">
                      {my ? "Refund တောင်းဆိုချက်" : "Refund request"}:{" "}
                      {payment.refund_request_reason} ·{" "}
                      {payment.refund_review_reason ?? payment.refund_status}
                    </p>
                  )}
                </div>
                <div className="flex items-center gap-2">
                  <StatusPill status={payment.status} />
                  {(payment.status === "paid" ||
                    payment.status === "refunded") && (
                    <Link
                      href={`/payments/${payment.id}/receipt`}
                      className="font-medium text-emerald-800"
                    >
                      {my ? "ပြေစာ" : "Receipt"}
                    </Link>
                  )}
                  {payment.status === "paid" &&
                    payment.refund_status === null && (
                      <Form
                        action={`/payments/${payment.id}/refund`}
                        method="post"
                        className="flex gap-2"
                      >
                        <input
                          name="reason"
                          required
                          minLength={10}
                          maxLength={1000}
                          placeholder={
                            my ? "Refund အကြောင်းပြချက်" : "Refund reason"
                          }
                          className="h-8 w-36 rounded border border-slate-200 px-2"
                        />
                        <button className="rounded border border-red-200 px-2 py-1 text-red-700">
                          {my ? "Refund တောင်းရန်" : "Request refund"}
                        </button>
                      </Form>
                    )}
                </div>
              </article>
            ))}
          </div>
        </section>
        {!activeSubscription && (
          <p className="mt-6 rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900">
            Your account does not currently have an active subscription.
          </p>
        )}
      </main>
    </div>
  );
}

function Card({
  title,
  value,
  detail,
}: {
  title: string;
  value: string;
  detail: string;
}) {
  return (
    <section className="rounded-xl border border-slate-200 bg-white p-5">
      <p className="text-sm font-medium text-slate-500">{title}</p>
      <p className="mt-4 truncate text-xl font-semibold">{value}</p>
      <p className="mt-2 text-xs text-slate-500">{detail}</p>
    </section>
  );
}

function CreateProfileForm({
  enabled,
  protocols,
  regions,
  regionNodes,
  idempotencyKey,
  my,
}: {
  enabled: boolean;
  protocols: string[];
  regions: string[];
  regionNodes: RegionNode[];
  idempotencyKey: string;
  my: boolean;
}) {
  const [protocol, setProtocol] = useState(protocols[0] ?? "outline");
  const permittedRegions = regions.includes("*")
    ? ["SG", "JP", "TH", "US"]
    : regions;
  const selectableRegions = [
    ...new Set(
      regionNodes
        .filter(
          (node) =>
            node.protocol === protocol &&
            node.status === "healthy" &&
            node.allocated < node.capacity &&
            permittedRegions.includes(node.region_code),
        )
        .map((node) => node.region_code),
    ),
  ];
  return (
    <Form
      action="/dashboard/profiles"
      method="post"
      className="grid gap-3 border-t border-slate-100 px-5 py-4 sm:grid-cols-2 lg:grid-cols-5"
    >
      {({ errors, processing }) => (
        <>
          <input type="hidden" name="idempotency_key" value={idempotencyKey} />
          <label className="text-xs font-medium text-slate-600">
            {my ? "Profile အမည်" : "Profile name"}
            <input
              name="name"
              required
              maxLength={120}
              placeholder={my ? "My phone" : "My phone"}
              className="mt-1.5 h-10 w-full rounded-lg border border-slate-200 px-3"
            />
            {errors.name && (
              <span className="mt-1 block text-red-600">{errors.name}</span>
            )}
          </label>
          <label className="text-xs font-medium text-slate-600">
            Protocol
            <select
              name="protocol"
              value={protocol}
              onChange={(event) => setProtocol(event.target.value)}
              required
              disabled={!enabled || protocols.length === 0}
              className="mt-1.5 h-10 w-full rounded-lg border border-slate-200 px-3"
            >
              {protocols.map((item) => (
                <option key={item} value={item}>
                  {item}
                </option>
              ))}
            </select>
            {errors.protocol && (
              <span className="mt-1 block text-red-600">{errors.protocol}</span>
            )}
          </label>
          <label className="text-xs font-medium text-slate-600">
            {my ? "ဒေသ" : "Region"}
            <select
              name="region_code"
              required
              disabled={!enabled || selectableRegions.length === 0}
              className="mt-1.5 h-10 w-full rounded-lg border border-slate-200 px-3"
            >
              {selectableRegions.map((region) => (
                <option key={region} value={region}>
                  {region}
                </option>
              ))}
            </select>
            {errors.region_code && (
              <span className="mt-1 block text-red-600">
                {errors.region_code}
              </span>
            )}
          </label>
          {protocol === "wireguard" && (
            <label className="text-xs font-medium text-slate-600">
              WireGuard public key
              <input
                name="public_key"
                required
                maxLength={64}
                placeholder="Base64 public key generated on your device"
                className="mt-1.5 h-10 w-full rounded-lg border border-slate-200 px-3"
              />
              {errors.public_key && (
                <span className="mt-1 block text-red-600">
                  {errors.public_key}
                </span>
              )}
              <span className="mt-1 block text-[11px] text-slate-500">
                Share only the public key. Never send your private key.
              </span>
            </label>
          )}
          {errors.profile && (
            <p className="text-xs text-red-600">{errors.profile}</p>
          )}
          {errors.subscription && (
            <p className="text-xs text-red-600">{errors.subscription}</p>
          )}
          <button
            disabled={
              !enabled ||
              processing ||
              protocols.length === 0 ||
              selectableRegions.length === 0
            }
            className="self-end rounded-lg bg-emerald-700 px-4 py-2.5 text-sm font-medium text-white disabled:opacity-50"
          >
            {my ? "Profile နေရာယူရန်" : "Reserve profile"}
          </button>
        </>
      )}
    </Form>
  );
}

function StatusPill({ status, my = false }: { status: string; my?: boolean }) {
  const color =
    status === "active"
      ? "bg-emerald-100 text-emerald-800"
      : status === "failed" || status === "revoked"
        ? "bg-slate-100 text-slate-600"
        : status === "suspended"
          ? "bg-red-100 text-red-700"
          : "bg-amber-100 text-amber-800";
  const labels: Record<string, string> = {
    active: "အသုံးပြုနိုင်",
    pending: "စောင့်ဆိုင်း",
    failed: "မအောင်မြင်",
    revoked: "ပယ်ဖျက်ပြီး",
    revoking: "ပယ်ဖျက်နေ",
    suspended: "ရပ်ဆိုင်း",
    healthy: "ကောင်းမွန်",
    maintenance: "ပြုပြင်နေ",
    offline: "ချိတ်ဆက်မရ",
  };
  return (
    <span
      className={`rounded-full px-2.5 py-1 text-[10px] font-semibold uppercase tracking-wide ${color}`}
    >
      {my ? (labels[status] ?? status) : status}
    </span>
  );
}

function ProfileConfig({ profile, my }: { profile: Profile; my: boolean }) {
  const [config, setConfig] = useState("");
  const [wireguard, setWireguard] = useState<WireGuardConfig | null>(null);
  const [error, setError] = useState("");
  const [copied, setCopied] = useState(false);
  const activeProtocol =
    profile.protocol === "wireguard"
      ? "wireguard"
      : profile.protocol === "outline"
        ? "outline"
        : "";
  async function retrieve() {
    setError("");
    try {
      const response = await fetch(`/dashboard/profiles/${profile.id}/config`, {
        cache: "no-store",
        credentials: "same-origin",
      });
      if (!response.ok)
        throw new Error(
          "This profile does not have an active configuration yet.",
        );
      if (activeProtocol === "wireguard") {
        const result = (await response.json()) as WireGuardConfig;
        setWireguard(result);
        setConfig(JSON.stringify(result, null, 2));
      } else {
        const result = (await response.json()) as { config: string };
        setWireguard(null);
        setConfig(result.config);
      }
    } catch (cause) {
      setError(
        cause instanceof Error
          ? cause.message
          : "Could not retrieve configuration.",
      );
    }
  }
  async function copy() {
    try {
      await navigator.clipboard.writeText(config);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      setError(
        "Clipboard access is unavailable. Select and copy the configuration manually.",
      );
    }
  }
  function download() {
    const blob = new Blob([`${config}\n`], {
      type: "text/plain;charset=utf-8",
    });
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = `${profile.name.replace(/[^a-z0-9_-]/gi, "-")}-${activeProtocol}-config.${activeProtocol === "wireguard" ? "json" : "txt"}`;
    link.click();
    URL.revokeObjectURL(url);
  }
  return (
    <div className="mt-3">
      {profile.status === "active" && activeProtocol !== "" && (
        <button
          type="button"
          onClick={retrieve}
          className="text-xs font-medium text-emerald-800"
        >
          {config
            ? my
              ? "Config ပြန်ရယူရန်"
              : "Refresh configuration"
            : my
              ? "Config ကြည့်ရန်"
              : activeProtocol === "wireguard"
                ? "Show WireGuard details"
                : "Show access key"}
        </button>
      )}
      {profile.protocol === "wireguard" && profile.status !== "active" && (
        <p className="mt-2 text-xs text-slate-500">
          {my
            ? "Node က profile ကို အတည်ပြုပြီးမှ WireGuard အချက်အလက်များ ရနိုင်ပါမည်။ Private key ကို သင့်စက်ထဲတွင်သာ သိမ်းထားပါ။"
            : "WireGuard details appear after the node agent confirms provisioning. Your private key must stay on your device."}
        </p>
      )}
      {error && (
        <p role="alert" className="mt-1 text-xs text-red-700">
          {error}
        </p>
      )}
      {config && (
        <div className="mt-2 max-w-xl rounded-lg border border-amber-200 bg-amber-50 p-3">
          <p className="text-xs font-medium text-amber-900">
            {activeProtocol === "wireguard"
              ? my
                ? "ဤအချက်အလက်များဖြင့် သင့်စက်ပေါ်တွင် သင့် private key အပါအဝင် WireGuard tunnel ကို တည်ဆောက်ပါ။ Private key ကို server သို့ မပို့ပါနှင့်။"
                : "Use these server details with the private key that stays on your device to build the WireGuard tunnel. The server never receives your private key."
              : my
                ? "ဤ access key ကို စကားဝှက်ကဲ့သို့ လုံခြုံစွာထိန်းသိမ်းပါ။ ရရှိသူတိုင်း profile ကိုသုံးနိုင်သည်။"
                : "Treat this access key like a password. Anyone who has it can use this profile."}
          </p>
          {wireguard && (
            <>
              <div className="mt-2 flex items-center justify-between">
                <p className="text-xs font-medium text-amber-900">
                  WireGuard metadata
                </p>
                <span className="text-[11px] text-amber-900">
                  {wireguard.protocol} · {wireguard.interface_name} ·{" "}
                  {wireguard.peer.endpoint}
                </span>
              </div>
            </>
          )}
          <code className="mt-2 block break-all whitespace-pre-wrap rounded bg-white/70 p-2 text-xs">
            {config}
          </code>
          <div className="mt-2 flex flex-wrap gap-2">
            <button
              type="button"
              onClick={copy}
              className="rounded border border-amber-300 bg-white px-2.5 py-1.5 text-xs"
            >
              {copied
                ? my
                  ? "ကူးယူပြီး"
                  : "Copied"
                : my
                  ? "ကူးယူရန်"
                  : "Copy configuration"}
            </button>
            <button
              type="button"
              onClick={download}
              className="rounded border border-amber-300 bg-white px-2.5 py-1.5 text-xs"
            >
              {my ? "ဖိုင်ရယူရန်" : "Download file"}
            </button>
            <button
              type="button"
              onClick={() => {
                setConfig("");
                setWireguard(null);
              }}
              className="rounded border border-amber-300 bg-white px-2.5 py-1.5 text-xs"
            >
              {my ? "ဖျောက်ရန်" : "Hide configuration"}
            </button>
          </div>
          <p className="mt-2 text-[11px] leading-5 text-amber-900">
            {activeProtocol === "wireguard"
              ? my
                ? "သင့် WireGuard client တွင် private key ဖန်တီးပြီး public key ကို ဒီ profile ဖန်တီးချိန်တွင် အသုံးပြုခဲ့ပါ။ Private key ပျောက်ဆုံး/ပေါက်ကြားပါက profile ကို revoke လုပ်ပြီး public key အသစ်ဖြင့် profile အသစ်တောင်းပါ။"
                : "Generate your private key in your WireGuard client and reserve this profile with its public key. If the private key is lost or exposed, revoke this profile and create a replacement with a new key pair."
              : my
                ? "ဤ key ကို Outline client ထဲသို့ထည့်ပါ။ ပျောက်ဆုံး/ပေါက်ကြားပါက profile ကို revoke လုပ်ပြီး အသစ်တောင်းပါ။"
                : "Import this key in the Outline client. To replace a lost or exposed key, revoke this profile and create a new one; the old key will be disabled after revocation completes."}
          </p>
        </div>
      )}
    </div>
  );
}
function formatDate(value: string) {
  return new Intl.DateTimeFormat(undefined, { dateStyle: "medium" }).format(
    new Date(value),
  );
}

function formatBytes(value: number) {
  if (value < 1_000_000) return `${Math.round(value / 1_000)} KB`;
  return `${(value / 1_000_000).toFixed(1)} MB`;
}

function formatAmount(amount: number, currency: string) {
  return `${new Intl.NumberFormat("en", { maximumFractionDigits: 0 }).format(amount)} ${currency}`;
}
