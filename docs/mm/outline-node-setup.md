# Outline VPN Node Setup လမ်းညွှန်

> **လက်ရှိအခြေအနေ**: Outline သည် platform တွင် အခြေခံအားဖြင့် **manual provisioning** ဖြစ်သည်။
> Customer က active subscription ရှိပြီး `outline` protocol ပါသော plan ဖြင့် profile တောင်းလျှင်
> profile သည် `pending` ဖြစ်လာမည်။ Admin က Outline server ပေါ်တွင် access key ဖန်တီးပြီး
> admin panel တွင် `outline_key_id` နှင့် `access_url` ထည့်ကာ status ကို `active` လုပ်ပေးရမည်။
> Outline Management API ဖြင့် automated create/delete/usage sync ကို မရေးရသေးပါ။

## 1. VPS ရွေးချယ်ခြင်း

- Ubuntu 24.04 LTS
- Public IPv4
- Bandwidth ကို အဓိကထားရွေးပါ
- 1 vCPU / 1 GB RAM / 20 GB disk ဖြင့် စတင်နိုင်သည် (Outline server သည် Docker သုံးသည်)
- Control plane နှင့် သီးခြား VPS ဖြစ်ရမည်
- Cloud firewall/security group ရှိသော provider ကို ရွေးပါ

## 2. OS အခြေခံပြင်ဆင်ခြင်း

```sh
sudo apt update && sudo apt upgrade -y
sudo apt install -y curl ca-certificates ufw
sudo timedatectl set-timezone UTC
```

SSH key ဖြင့်သာ login လုပ်ပါ။ Password/root login ပိတ်ပါ။

## 3. Outline Server တပ်ဆင်ခြင်း

Outline ကို official Outline Server installer သို့မဟုတ် Docker ဖြင့် install နိုင်သည်။
Official installer သည် Docker နှင့် Outline server ကို install လုပ်ပြီး
**Management API URL (secret path ပါသော URL)** နှင့် certificate fingerprint ကို ထုတ်ပေးသည်။

```sh
# Official Outline Server installer — မတပ်မီ script ကို ဖတ်စစ်ပြီး version/pin ကို စစ်ပါ
curl -fsSL https://raw.githubusercontent.com/Jigsaw-Code/outline-server/master/src/server_manager/install_scripts/install_server.sh -o /tmp/install_outline.sh
less /tmp/install_outline.sh
sudo bash /tmp/install_outline.sh
```

Installer ပြီးလျှင် output ထဲက အောက်ပါတို့ကို **လုံခြုံစွာ** သိမ်းပါ —

- Management API URL (ဥပမာ `https://1.2.3.4:34567/AbCdEf...`)
- Certificate SHA-256 fingerprint
- Data port (ဥပမာ 443 သို့မဟုတ် random port)

> Management API URL သည် server ကို ထိန်းချုပ်နိုင်သော secret ဖြစ်သည်။
> Git, chat, screenshot, ticket များတွင် မထည့်ပါနှင့်။ ဤ URL ပေါ်ရောက်သူသည် access key များ
> ဖန်တီး/ဖျက်နိုင်သည်။

### Firewall

- Data port (Outline client ချိတ်ဆက်မည့် TCP/UDP port) ကို public internet မှ ဖွင့်ပါ။
- Management API port ကို သင်၏ admin IP နှင့် control plane IP မှသာ ခွင့်ပြုပါ။ Public internet မှ မဖွင့်ပါနှင့်။
- SSH ကို သင်၏ IP မှသာ ခွင့်ပြုပါ။

```sh
sudo ufw default deny incoming
sudo ufw default allow outgoing
sudo ufw allow OpenSSH
sudo ufw allow <DATA_PORT>/tcp
sudo ufw allow <DATA_PORT>/udp
# Management API port ကို control plane/admin IP မှသာ:
sudo ufw allow from <CONTROL_PLANE_IP> to any port <API_PORT> proto tcp
sudo ufw allow from <ADMIN_IP> to any port <API_PORT> proto tcp
sudo ufw enable
```

(Cloud provider security group ကိုလည်း အလားတူ ချိန်ပါ။)

## 4. Access Key ဖန်တီး/ဖျက်ခြင်း (Manual)

Outline Manager app သို့မဟုတ် Management API ဖြင့် လုပ်နိုင်သည်။ API ဥပမာ —

```sh
export OUTLINE_API_URL='https://1.2.3.4:34567/REPLACE_WITH_API_SECRET'
# self-signed cert ဖြစ်လျှင် fingerprint ကို စစ်ပြီး curl ကို --cert-status/--cacert ဖြင့်သုံးပါ
# (ဥပမာအားဖြင့်သာ; production တွင် TLS verification ကို မပိတ်ပါနှင့်)
```

Access key စာရင်းကြည့်ရန် —

```sh
curl -fsS "$OUTLINE_API_URL/access-keys"
```

Access key အသစ်ဖန်တီးရန် —

```sh
curl -fsS -X POST "$OUTLINE_API_URL/access-keys"
```

Response တွင် `id`, `accessUrl` တို့ ပါမည်။ ထို `id` ကို admin panel ၏ **Outline key ID** တွင်၊
`accessUrl` ကို **Access URL** တွင် ထည့်ပါ။

Access key ဖျက်ရန် —

```sh
curl -fsS -X DELETE "$OUTLINE_API_URL/access-keys/<KEY_ID>"
```

> Outline access URL (ဥပမာ `ss://...`) သည် credential ဖြစ်သည်။ Customer ကိုသာ ပြရမည်။
> Log/analytics/support ticket များတွင် မထည့်ပါနှင့်။

## 5. Platform Admin Panel တွင် မှတ်ပုံတင်ခြင်း

`/admin/nodes` တွင် Outline node တစ်ခု ဖန်တီးပါ —

| Field | ဥပမာ / ရှင်းလင်းချက် |
| --- | --- |
| Stable node key | `sg-outline-1` |
| Name | `Singapore Outline 1` |
| Protocol | `outline` |
| Region | `SG` (လက်ရှိ code တွင် SG/JP/TH/US) |
| Country / City | `Singapore` / `Singapore` |
| Endpoint | Outline server public IP/DNS |
| Status | `healthy` (စမ်းသပ်ပြီးမှ) |
| Capacity | ထားမည့် key အများဆုံးအရေအတွက် |
| WireGuard fields | Outline node အတွက် မလိုပါ (ဗလာထားနိုင်သည်) |

## 6. Customer Profile Flow (Manual)

1. Customer က active subscription ရှိပြီး plan ၏ `allowed_protocols` တွင် `outline` ပါရမည်။
2. Customer Dashboard တွင် Protocol = `outline`, Region = ခွင့်ပြုထားသော region ဖြင့် profile တောင်းသည်။
3. Backend က subscription/entitlement/region/capacity/profile slot စစ်ပြီး profile ကို `pending` ဖြင့် ဖန်တီးသည်။
   ထို profile သည် Outline node တစ်ခုသို့ `assigned_node_id` ဖြင့် ချိတ်ထားပြီး node ၏ `allocated` တိုးသည်။
4. Admin က Outline server တွင် access key ဖန်တီးပြီး `/admin/profiles` တွင် —
   - `Outline key ID`: Outline key ၏ id
   - `Access URL`: Outline access URL
   - `Status`: `active`
   - `Reason`: ဥပမာ `Provisioned Outline key`
   ထည့်ပြီး Save လုပ်သည်။
5. Customer က Dashboard တွင် "Show access key" နှိပ်ပြီး access URL ရယူနိုင်သည်။
   Config response တွင် `Cache-Control: no-store` ပါသည်။

## 7. Revocation Flow (Manual)

1. Customer သို့မဟုတ် admin က profile ကို revoke လုပ်သည်။ Profile သည် `revoking` ဖြစ်သွားပြီး
   config ရယူခြင်း ချက်ချင်းပိတ်သွားသည်။
2. **လက်ရှိတွင် Outline node သို့ အလိုအလျောက် delete command မပို့ပါ**။ Operator က Outline server ပေါ်တွင်
   access key ကို ဖျက်ရမည် —
   ```sh
   curl -fsS -X DELETE "$OUTLINE_API_URL/access-keys/<KEY_ID>"
   ```
3. Admin panel တွင် profile status ကို `revoked` လုပ်ပြီး reason ထည့်သည်။
   ထိုအခါ profile slot နှင့် node ၏ `allocated` ပြန်လွှတ်သည်။
4. Customer ကို revocation အကြောင်း အကြောင်းကြားပါ။

> **သတိ**: Outline key ကို Outline server ပေါ်တွင် မဖျက်ဘဲ profile ကို `revoked` လုပ်လျှင်
> customer သည် access URL ဖြင့် ဆက်သုံးနိုင်နေဦးမည်။ ထို့ကြောင့် key ဖျက်ပြီးမှသာ `revoked` လုပ်ပါ။

## 8. Automation လုပ်ရန် လိုအပ်ချက်များ (နောက်ပိုင်း)

Outline ကို WireGuard ကဲ့သို့ auto လုပ်ရန် —

1. Node တစ်ခုချင်းစီ၏ Outline Management API URL/secret ကို encrypted secret store တွင် သိမ်းရန်
   (`credential_ref` ကို အသုံးပြုနိုင်သည်; လက်ရှိတွင် အလုပ်မလုပ်ရသေးပါ)
2. Protocol အလိုက် provisioning adapter/service ရေးရန် —
   - Profile create/reserve လျှင် `POST /access-keys` ခေါ်၍ `outline_key_id` နှင့် `access_url` သိမ်းခြင်း
   - Revocation/expiry/refund လျှင် `DELETE /access-keys/{id}` ခေါ်ခြင်း
   - Retry/idempotency (local mapping key ID ကို မသိမီ duplicate key မဖန်တီးရန်)
   - Management API သို့ ချိတ်ဆက်ရာတွင် TLS verification နှင့် IP allowlist
3. Usage/data limit sync —
   - `GET /metrics` သို့မဟုတ် access key data usage ကို ပုံမှန် sync လုပ်ပြီး `bytes_used` နှင့် quota enforce
   - `PUT /access-keys/{id}/data-limit` ဖြင့် limit သတ်မှတ်ခြင်း
4. Node health check — Management API `GET /server` သို့မဟုတ် health probe ဖြင့် node status အလိုအလျောက်
   `degraded/offline` ပြောင်းခြင်း
5. Admin UI တွင် sync/error/retry status ပြခြင်း

## 9. စမ်းသပ်ခြင်း

- Outline client (desktop/mobile) ထဲသို့ access URL ထည့်ပြီး internet ရကြောင်း စစ်ပါ
- Customer အခြားတစ်ဦးက ထို profile ကို မမြင်နိုင်/မရယူနိုင်ကြောင်း စစ်ပါ
- Revoke လုပ်ပြီး key ဖျက်ထားကြောင်း Outline client တွင် ချိတ်မရတော့ကြောင်း စစ်ပါ
- Config response header တွင် `Cache-Control: no-store` ရှိကြောင်း စစ်ပါ
- Server reboot ပြီးနောက် Outline service နှင့် keys မပျောက်ကြောင်း စစ်ပါ
