# လက်ရှိ Implementation ၏ လုပ်ငန်းအဆင်သင့်ဖြစ်မှု Assessment

## အတိုချုပ်

လက်ရှိ code သည် **control plane ဘက်တွင် ငွေပေးချေမှု/approval၊ subscription၊ entitlement၊ profile slot၊
WireGuard peer allocation နှင့် signed provisioning API** များကို အခြေခံကျစွာ ရေးထားပြီးဖြစ်သည်။
သို့သော် **VPN ဝန်ဆောင်မှုကို အမှန်တကယ်ရောင်းချ၍ customer က key ရယူသုံးနိုင်ရန်**
အောက်ပါအချက်များ လိုနေသေးသည်။

| အပိုင်း | လက်ရှိအခြေအနေ | လုပ်ငန်းသုံးရန် လိုအပ်ချက် |
| --- | --- | --- |
| Customer register/login | ✅ ရှိပြီး | MFA (admin) နှင့် rate limit ထပ်တိုးရန် |
| Plan / entitlement | ✅ ရှိပြီး | Region/currency များ code ထဲတွင် SG/JP/TH/US, MMK ဟု hardcode ထားသဖြင့် လိုအပ်သလို ချဲ့ရန် |
| Manual payment + admin approve | ✅ အလုပ်လုပ်သည် | လက်ရှိအတိုင်း launch လုပ်နိုင်သည် |
| Provider checkout + signed webhook | ✅ Backend ရှိပြီး | တကယ့် payment provider (KPay/WavePay စသည်) adapter, UI/QR checkout နှင့် provider-specific signature mapping လိုသည် |
| Subscription activate/renew/expire/grace | ✅ ရှိပြီး | Scheduler အမြဲ run ရမည်။ Auto-renew payment charge မရှိသေးပါ |
| Profile slot / entitlement / region check | ✅ ရှိပြီး | — |
| WireGuard control plane | ✅ ရှိပြီး | — |
| WireGuard node agent | ❌ **မရှိသေးပါ** | VPS ပေါ်တွင် signed command လက်ခံပြီး `wg` ကို safe အနေဖြင့် run မည့် agent binary/service ရေးရန်။ ၎င်းမရှိလျှင် WireGuard profile များ `pending` တွင်သာ ကျန်နေမည် |
| WireGuard node auth | ⚠️ Shared secret တစ်ခုတည်း | `NODE_AGENT_SECRET` တစ်ခုတည်းကို node အားလုံးသုံးနေသည်။ `credential_ref` ကို မသုံးရသေးပါ။ Per-node secret/key rotation သို့မဟုတ် mTLS လိုသည် |
| Agent ဆက်သွယ်မှုဦးတည်ချက် | ⚠️ Control plane က node ရဲ့ `agent_url/commands` သို့ POST လုပ်သည် | Agent port ကို public internet မှာ ဖွင့်မထားရ။ Cloud firewall/private network ဖြင့် control plane IP ကိုသာ ခွင့်ပြုရန် သို့မဟုတ် outbound long-poll ပုံစံသို့ ပြောင်းရန် |
| Outline | ⚠️ Manual သာ | လက်ရှိတွင် admin က Outline key ဖန်တီးပြီး `outline_key_id` + `access_url` ကို manual ထည့်ရသည်။ Outline Management API ဖြင့် auto create/delete/usage sync လုပ်ရန် |
| Xray | ❌ မရှိသေးပါ | Model, node fields, plan protocol, agent commands, config endpoint, revocation, usage sync အားလုံး အသစ်ထည့်ရန် |
| Admin node management | ✅ အခြေခံရှိပြီး | Inventory (status/capacity/WireGuard metadata/heartbeat display) သာ ဖြစ်သည်။ VPS create/SSH/install/restart/metrics/backup/alert မပါသေးပါ |
| Stale heartbeat detection | ❌ မရှိသေးပါ | Heartbeat ရပ်သွားသော node ကို `offline/degraded` ပြောင်းပြီး alert ပို့သည့် scheduled job လိုသည်။ မရှိလျှင် ပျက်နေသော node ကို profile ဆက်ပေးနေနိုင်သည် |
| Provisioning ops UI | ⚠️ အကန့်အသတ်ရှိ | Admin history တွင် profile events မြင်ရသော်လည်း command/attempt/error/retry ကို ကြည့်ရှု/retry လုပ်သည့် UI မရှိသေးပါ |
| Traffic quota/accounting | ❌ မရှိသေးပါ | `bytes_used` ကို agent က မပေးပို့သဖြင့် plan quota ကို မတွက်နိုင်/မကန့်သတ်နိုင်ပါ |
| Customer WireGuard UX | ⚠️ Metadata သာ | UI က JSON metadata ပြသည်။ Browser/client ဘက်တွင် key pair ဖန်တီးပြီး `.conf`/QR ကို local တွင် compose ပေးသည့် UX ထပ်ကောင်းအောင်လုပ်ရန်။ Private key ကို server သို့ လုံးဝမပို့ရ |
| OpenVPN | ⚠️ Placeholder | Node form/validation တွင် `openvpn` ပါသော်လည်း profile creation တွင် ပိတ်ထားသည်။ မလုပ်မချင်း UI/validation မှ ဖယ်ရန် |
| Deployment/Ops | ⚠️ စာရွက်စာတမ်းလိုသည် | Queue worker, scheduler cron, HTTPS reverse proxy, trusted proxy setting, backup, monitoring လိုသည် |

## အဓိကနားလည်ထားရမည့် အချက်များ

### 1. Payment approve ပြီးနောက် ဘာဖြစ်သွားသလဲ

Manual payment ကို admin approve လုပ်လိုက်သည်နှင့် subscription သည် `active` ဖြစ်သွားပြီး
customer က plan ထဲပါဝင်သော protocol/region အတွက် profile တောင်းနိုင်ပြီဖြစ်သည်။
သို့သော် profile သည် ချက်ချင်း key ရသွားသည်မဟုတ်ဘဲ protocol အလိုက် ကွာခြားသည် —

- **WireGuard**: profile သည် `pending` ဖြစ်ပြီး signed command ကို node agent ဆီ ပို့သည်။ Agent က peer ကို
  install လုပ်ပြီး `applied` ပြန်ပို့မှ profile `active` ဖြစ်၍ config metadata ရနိုင်မည်။
- **Outline**: profile သည် `pending` ဖြစ်ပြီး admin က Outline server ပေါ်တွင် key ဖန်တီး၍
  admin panel မှာ key ID/access URL ထည့်ပြီး `active` လုပ်ပေးရသည်။
- **Xray**: လက်ရှိတွင် မရှိသေးပါ။

### 2. "Admin ဘက်က VPS server management လုပ်လို့ရမည်" ဆိုသည်မှာ

လက်ရှိ `/admin/nodes` သည် **VPN node inventory/control-plane management** သာ ဖြစ်သည်။
Node key, name, protocol, region, endpoint, status, capacity, WireGuard public key/CIDR/port/agent URL,
heartbeat/latency display တို့ကို စီမံနိုင်သည်။

VPS ကို အဝေးမှ ဝယ်ယူခြင်း၊ SSH ဖြင့် setup လုပ်ခြင်း၊ WireGuard/Outline/Xray install လုပ်ခြင်း၊
service restart လုပ်ခြင်း၊ CPU/RAM/bandwidth metrics ကြည့်ခြင်း၊ snapshot/backup လုပ်ခြင်း၊
alert ပို့ခြင်းတို့ကို ဤ app က မလုပ်ပေးပါ။ လိုအပ်လျှင် အောက်ပါနည်းလမ်းတစ်ခုခုကို ရွေးရမည် —

1. Cloud provider console + Ansible/Terraform ဖြင့် VPS များကို စီမံပြီး ဤ app ကို control plane အဖြစ်သာ သုံးခြင်း (အကြံပြု)
2. ဤ app တွင် VPS provider API/SSH orchestration feature များ ထပ်ရေးခြင်း (ပိုကြီးသော project)

### 3. ဘယ်အရာတွေကို ဦးစားပေး လုပ်ရမလဲ

#### P0 — လုပ်ငန်းမစမီ မဖြစ်မနေလိုသည်

1. **WireGuard node agent** ရေးပြီး VPS ပေါ်တွင် deploy ရန်
   - Signed command စစ်ဆေးခြင်း၊ local receipt/idempotency သိမ်းခြင်း၊ `wg set` ကို argument array ဖြင့်သာ run ခြင်း
   - Heartbeat ပို့ခြင်း၊ result ပြန်ပို့ခြင်း၊ desired-state reconcile လုပ်ခြင်း
2. **Queue worker + scheduler** ကို systemd/cron ဖြင့် အမြဲ run စေခြင်း
   - မရှိလျှင် provisioning command များ မထွက်ပါ၊ expiry/reconcile မလုပ်ပါ
3. **Node agent security**
   - Agent port ကို control plane IP မှသာ ဝင်ခွင့်ပြုခြင်း၊ HTTPS/TLS မဖြစ်မနေသုံးခြင်း
   - Shared secret တစ်ခုတည်းမဟုတ်ဘဲ per-node credential သို့မဟုတ် mTLS သို့ ရွှေ့ခြင်း
4. **Heartbeat staleness job + alert**
   - သတ်မှတ်အချိန်ထက် heartbeat မလာသော node ကို `offline/degraded` ပြောင်းခြင်း
5. **Backup/restore + secret management + production deployment**
6. **Staging တွင် end-to-end စမ်းခြင်း** — payment approve → profile create → agent add → config →
   revoke → node offline reconciliation

#### P1 — Launch ပြီးနောက် လုပ်ငန်းအဆင်ပြေစေရန်

1. **Payment provider တစ်ခုခုနှင့် တကယ့် integration**
   - လက်ရှိ generic signed webhook ကို provider-specific payload/signature/checkout URL/QR နှင့် ချိတ်ရန်
   - Checkout UI ကို Customer Dashboard တွင် ထည့်ရန် (လက်ရှိ UI က manual transfer form သာ ပြသည်)
2. **Outline Management API automation**
   - Key create/delete/usage sync ကို auto လုပ်ရန်၊ credential ကို encrypted secret ဖြင့် သိမ်းရန်
3. **Customer WireGuard config UX**
   - Client ဘက်တွင် keypair ဖန်တီး၍ `.conf`/QR ကို local တွင်သာ ထုတ်ပေးခြင်း (private key ကို server မပို့)
4. **Admin provisioning ops UI**
   - Command list, attempt/error, retry/reconcile, node status, stale heartbeat alert ကြည့်ရန်
5. **Traffic accounting/quota enforcement**
   - Agent မှ per-peer usage ပို့ရန်၊ plan quota နှင့် နှိုင်းယှဉ်ကန့်သတ်ရန်
6. **Security hardening**
   - Admin MFA, login/profile-create rate limit, IP allowlist, secret rotation, audit review
7. **Region/currency generalization**
   - SG/JP/TH/US နှင့် MMK ကို config/table သို့ ရွှေ့ရန်

#### P2 — ချဲ့ထွင်ရန်

1. **Xray support** (VLESS + REALITY + Vision အကြံပြု) — setup doc ကို ကြည့်ပါ
2. VPS provisioning automation (Terraform/Ansible သို့မဟုတ် provider API)
3. Reseller, multi-currency, OpenVPN (လုပ်မည်ဆိုလျှင်) သို့မဟုတ် OpenVPN placeholder ဖယ်ရှားခြင်း
4. Monitoring dashboards, incident runbooks, OS patch management

## ဥပဒေနှင့် လုပ်ငန်းဆိုင်ရာ သတိပေးချက်

VPN ဝန်ဆောင်မှုရောင်းချခြင်းသည် နိုင်ငံအလိုက် ဆက်သွယ်ရေး/ဆိုက်ဘာလုံခြုံရေး/ကိုယ်ရေးအချက်အလက်/
ငွေပေးချေမှု ဥပဒေများ သက်ရောက်နိုင်သည်။ Launch မလုပ်မီ သက်ဆိုင်ရာ ဥပဒေအကြံပေးနှင့်
hosting/payment provider စည်းမျဉ်းများကို စစ်ဆေးပါ။ "no logs" ဟု မကြေညာမီ architecture၊
သိမ်းဆည်းမှုကာလနှင့် တရားဝင်အခြေခံကို သေချာစစ်ဆေးပါ။
