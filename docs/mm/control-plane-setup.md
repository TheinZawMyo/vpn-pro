# Control Plane VPS Setup လမ်းညွှန်

ဤလမ်းညွှန်သည် VPN platform ၏ **control plane** (ဝဘ်ဆိုက်၊ admin panel၊ database၊ queue worker၊ scheduler)
ကို Linux VPS ပေါ်တွင် deploy လုပ်နည်းဖြစ်သည်။ VPN traffic များကို ဤ server မှ မဖြတ်သန်းပါ။
VPN traffic အတွက် [wireguard-node-setup.md](wireguard-node-setup.md) /
[outline-node-setup.md](outline-node-setup.md) / [xray-node-setup.md](xray-node-setup.md) များကို သီးခြား VPS များတွင် setup လုပ်ပါ။

## 1. Architecture

```text
Customer browser
      │ HTTPS 443
      ▼
Reverse proxy (Caddy/Nginx) ──► app binary (127.0.0.1:8000)
                                     │
                                     ├── PostgreSQL (database)
                                     ├── Queue worker (./app queue:work)
                                     └── Scheduler cron (./app schedule:run)
                                              │
                                              │ signed HTTPS command (agent_url/commands)
                                              ▼
                                      VPN node + node agent
                                              │ signed HTTPS API
                                              └──► /api/node/v1/*
```

- Control plane VPS: 2 vCPU / 4 GB RAM / 40 GB SSD ဖြင့် စတင်နိုင်သည်။ ပိုများလာလျှင် 4 vCPU / 8 GB သို့ တိုးပါ။
- Database ကို managed PostgreSQL သုံးနိုင်လျှင် ပိုကောင်းသည်။ မဟုတ်လျှင် app server ပေါ်တွင် PostgreSQL run ပါ။
- VPN node များသည် control plane နှင့် သီးခြား VPS များဖြစ်ရမည်။

## 2. Operating System အခြေခံပြင်ဆင်ခြင်း

Ubuntu 24.04 LTS ကို အကြံပြုသည်။

```sh
sudo apt update && sudo apt upgrade -y
sudo apt install -y build-essential git curl ca-certificates ufw nftables
sudo timedatectl set-timezone UTC
```

HMAC signature များတွင် timestamp ပါသဖြင့် **clock မှန်ရမည်**။ `systemd-timesyncd` သို့မဟုတ် `chrony` အလုပ်လုပ်နေကြောင်း စစ်ပါ။

```sh
timedatectl status
```

### SSH လုံခြုံရေး

- SSH key ဖြင့်သာ login လုပ်ပါ။ Password login ပိတ်ပါ။
- `root` login ပိတ်ပြီး sudo ရသော user တစ်ဦးသုံးပါ။
- Cloud provider firewall တွင် SSH (22) ကို သင်၏ IP မှသာ ခွင့်ပြုပါ။
- လိုအပ်လျှင် `fail2ban` ထည့်ပါ။

## 3. PostgreSQL

Managed PostgreSQL မရှိလျှင် local တွင် install လုပ်ပါ။

```sh
sudo apt install -y postgresql
sudo systemctl enable --now postgresql

sudo -u postgres psql <<'SQL'
CREATE USER vpn_app WITH PASSWORD 'REPLACE_WITH_STRONG_PASSWORD';
CREATE DATABASE vpn_manager OWNER vpn_app;
SQL
```

`DATABASE_URL` ဥပမာ —

```text
postgres://vpn_app:REPLACE_WITH_STRONG_PASSWORD@127.0.0.1:5432/vpn_manager?sslmode=disable
```

(POSTGRES ကို တစ်ခုတည်းသော server ပေါ်တွင် run လျှင် local socket/loopback သာ ဖွင့်ထားပါ။
အခြား server မှ ချိတ်လျှင် TLS `sslmode=require` သုံးပါ။)

## 4. Go / Node.js / Build

`go.mod` တွင် Go 1.27 ဟု ရှိသည်။ Go version မှန်ကန်အောင် install ပါ။

```sh
# ဥပမာ — Go install (version ကို go.mod နှင့် ကိုက်အောင် စစ်ပါ)
go version
node --version
npm --version
```

App source ကို server ပေါ်တွင် build သို့မဟုတ် သင်၏ build machine တွင် Linux binary ကို build ပြီး upload လုပ်ပါ။

```sh
cd /path/to/vpn-manager
npm ci
npm run build
go build -o app .
```

အခြား OS/CPU အတွက် build လုပ်လျှင် —

```sh
GOOS=linux GOARCH=amd64 go build -o app .
```

Production server ပေါ်တွင် လိုအပ်သောဖိုင်များ —

```text
/opt/vpn-manager/
  app              # compiled binary
  .env             # production configuration (chmod 600)
  public/          # includes public/build from npm run build
  storage/         # writable by service user
```

## 5. Environment Configuration

`APP_KEY` ကို production အတွက် အသစ်ဖန်တီးပါ —

```sh
cd /opt/vpn-manager
./app key:generate --show
```

`.env` တွင် အနည်းဆုံး အောက်ပါတို့ကို သတ်မှတ်ပါ —

```ini
APP_NAME=YourVPN
APP_ENV=production
APP_DEBUG=false
APP_KEY=base64:REPLACE_WITH_GENERATED_KEY
APP_URL=https://vpn.example.com

DATABASE_URL=postgres://vpn_app:REPLACE_WITH_STRONG_PASSWORD@127.0.0.1:5432/vpn_manager?sslmode=disable

SESSION_DRIVER=database
CACHE_STORE=database
QUEUE_CONNECTION=database

MAIL_MAILER=smtp
MAIL_FROM_ADDRESS=noreply@example.com
MAIL_FROM_NAME="YourVPN"
# SMTP settings ကို framework configuration guide အတိုင်း ထည့်ပါ

SERVER_HOST=127.0.0.1
SERVER_PORT=8000

PAYMENT_WEBHOOK_SECRET=REPLACE_WITH_LONG_RANDOM_SECRET
# Provider တစ်ခုချင်းအတွက် သီးခြား secret ထည့်နိုင်သည် (ဥပမာ KPay)
# PAYMENT_PROVIDER_KPAY_SECRET=REPLACE_WITH_PROVIDER_SECRET

NODE_AGENT_SECRET=REPLACE_WITH_LONG_RANDOM_SECRET
PROVISIONING_COMMAND_TTL_SECONDS=300
PROVISIONING_MAX_ATTEMPTS=5
WEBHOOK_TOLERANCE_SECONDS=300
```

Secret များကို ဥပမာ command ဖြင့် ဖန်တီးပါ —

```sh
openssl rand -hex 32
```

> **သတိ**
> - `NODE_AGENT_SECRET` သည် လက်ရှိတွင် node အားလုံးအတွက် shared secret ဖြစ်သည်။ နောက်ပိုင်း per-node secret/mTLS သို့
>   ပြောင်းရန် လိုအပ်သည်။ Secret ကို git, chat, screenshot, ticket များတွင် မထည့်ပါနှင့်။
> - `APP_DEBUG=true` မထားပါနှင့်။
> - `.env` ကို `chmod 600` ထားပါ။

### Reverse proxy နောက်တွင် run လျှင်

App သည် default အားဖြင့် `127.0.0.1:8000` တွင် listen လုပ်သည်။ Caddy/Nginx က HTTPS ကို ကိုင်တွယ်ပြီး
`127.0.0.1:8000` သို့ proxy လုပ်ပါ။

လက်ရှိ `bootstrap/app.go` တွင် trusted proxies မသတ်မှတ်ထားပါ။ Reverse proxy နောက်တွင် run မည်ဆိုလျှင်
framework ၏ middleware guide အတိုင်း `m.Proxies` ကို proxy ၏ IP/CIDR (ဥပမာ `127.0.0.1`) ဖြင့် သတ်မှတ်ရန်
လိုအပ်နိုင်သည်။ မသတ်မှတ်လျှင် client IP နှင့် URL scheme မှားနိုင်သည်။

Caddy ဥပမာ (`/etc/caddy/Caddyfile`) —

```caddyfile
vpn.example.com {
    reverse_proxy 127.0.0.1:8000
}
```

```sh
sudo apt install -y caddy
sudo systemctl reload caddy
```

DNS A/AAAA record ကို control plane VPS IP သို့ ညွှန်ပြီး TLS certificate အလိုအလျောက်ရအောင် လုပ်ပါ။

## 6. Database Migration

Deploy တိုင်းတွင် app အသစ်မစတင်မီ migration ကို တစ်ကြိမ်သာ run ပါ။

```sh
cd /opt/vpn-manager
./app migrate --force
./app migrate:status
```

> `migrate:fresh` ကို production တွင် လုံးဝမသုံးပါနှင့်။

## 7. Processes — App, Queue Worker, Scheduler

Process သုံးမျိုး လိုသည် —

1. HTTP server — `./app`
2. Queue worker — `./app queue:work`
3. Scheduler — cron မှ `./app schedule:run` ကို မိနစ်တိုင်း run

Scheduler သည် `subscriptions:expire` နှင့် `provisioning:reconcile` ကို ၅ မိနစ်တိုင်း run သည်။
**Scheduler မရှိလျှင် subscription မကုန်ပါ၊ stale provisioning command များ မပြန်စစ်ပါ။**
**Queue worker မရှိလျှင် WireGuard profile command များ node ဆီ မထွက်ပါ။**

### systemd — App

`/etc/systemd/system/vpn-manager.service` —

```ini
[Unit]
Description=VPN Manager control plane
After=network.target postgresql.service

[Service]
User=vpn
Group=vpn
WorkingDirectory=/opt/vpn-manager
ExecStart=/opt/vpn-manager/app
Restart=always
RestartSec=3
TimeoutStopSec=35
NoNewPrivileges=true
PrivateTmp=true

[Install]
WantedBy=multi-user.target
```

### systemd — Queue Worker

`/etc/systemd/system/vpn-manager-worker.service` —

```ini
[Unit]
Description=VPN Manager queue worker
After=network.target postgresql.service

[Service]
User=vpn
Group=vpn
WorkingDirectory=/opt/vpn-manager
ExecStart=/opt/vpn-manager/app queue:work
Restart=always
RestartSec=3
StopWaitSecs=60
NoNewPrivileges=true
PrivateTmp=true

[Install]
WantedBy=multi-user.target
```

Enable/start —

```sh
sudo useradd --system --home /opt/vpn-manager --shell /usr/sbin/nologin vpn || true
sudo chown -R vpn:vpn /opt/vpn-manager
sudo chmod 600 /opt/vpn-manager/.env
sudo systemctl daemon-reload
sudo systemctl enable --now vpn-manager vpn-manager-worker
sudo systemctl status vpn-manager vpn-manager-worker --no-pager
```

### Scheduler cron

```sh
sudo crontab -u vpn -e
```

ထည့်ပါ —

```cron
* * * * * cd /opt/vpn-manager && ./app schedule:run >> /var/log/vpn-manager-schedule.log 2>&1
```

စစ်ဆေးရန် —

```sh
cd /opt/vpn-manager
./app schedule:list
```

### Deploy အသစ်တင်တိုင်း

```sh
cd /opt/vpn-manager
./app migrate --force
# binary အသစ်ကို replace လုပ်ပြီး
sudo systemctl restart vpn-manager
./app queue:restart
sudo systemctl restart vpn-manager-worker
```

## 8. Firewall နှင့် Health Check

```sh
sudo ufw default deny incoming
sudo ufw default allow outgoing
sudo ufw allow OpenSSH
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw enable
```

(Cloud provider security group ကိုလည်း အလားတူ ချိန်ပါ။)

Health check —

```sh
curl -fsS https://vpn.example.com/up
curl -fsS https://vpn.example.com/api/version
```

`/up` သည် `200` ပြန်လျှင် app အလုပ်လုပ်နေသည်။ Load balancer/uptime monitor ကို ဤ URL သို့ ညွှန်ပါ။

## 9. ပထမဆုံး Admin အကောင့်

Default admin seeder (`admin@example.com` / `password1234`) သည် `APP_ENV=production` တွင် run ရန် ပိတ်ထားသည်။
Production တွင် သင့်ကိုယ်ပိုင် admin အကောင့်ကို ဖန်တီးပါ —

- လုံခြုံသော one-off Go script/SQL ဖြင့် `users` table ထဲသို့ `platform_owner` role ဖြင့် user ထည့်ပါ။
- Password ကို bcrypt hash ဖြင့်သာ သိမ်းပါ။
- ဖန်တီးပြီးနောက် ချက်ချင်း password ပြောင်းပါ။
- ဖြစ်နိုင်လျှင် admin panel ကို IP allowlist/VPN နောက်တွင်သာ ထားပါ။

## 10. Backup နှင့် Restore

အနည်းဆုံး အောက်ပါတို့ကို နေ့စဉ် backup လုပ်ပါ —

1. PostgreSQL database (`pg_dump` ကို encrypted/offsite storage သို့)
2. `.env` နှင့် secret များ (သီးခြား secret manager/encrypted backup)
3. VPN node များ၏ configuration နှင့် server key များ (node ပေါ်တွင် encrypted local backup)

ဥပမာ database backup —

```sh
pg_dump "$DATABASE_URL" --format=custom --file=/var/backups/vpn-manager-$(date +%F).dump
```

သိမ်းထားသော backup ကို ပြန်လည် restore လုပ်ကြည့်ခြင်းကို ပုံမှန်စမ်းပါ။ Backup ရှိရုံနှင့် မလုံလောက်ပါ။

## 11. Monitoring / Logs

- App logs: `journalctl -u vpn-manager -u vpn-manager-worker -f`
- Failed jobs: `cd /opt/vpn-manager && ./app queue:failed`
- Scheduler log: `/var/log/vpn-manager-schedule.log`
- Uptime: `/up`
- Disk usage, PostgreSQL connections, TLS expiry
- Node heartbeat ပျက်ခြင်း/command failure များအတွက် alert (လက်ရှိတွင် stale heartbeat job မရှိသေးပါ — ထပ်ရေးရန်)

## 12. Customer Onboarding / Plan ပြင်ဆင်ခြင်း

1. Admin အကောင့်ဖြင့် login ပါ။
2. Plans page တွင် plan ဖန်တီးပါ — `allowed_protocols` တွင် `outline`, `wireguard`
   (Xray support မပြီးမချင်း `xray` မထည့်ပါနှင့်)၊ `allowed_regions` နှင့် `max_profiles` သတ်မှတ်ပါ။
3. Nodes page တွင် VPN node များ မှတ်ပုံတင်ပါ။
4. Customer က payment တင်သည် → admin approve လုပ်သည် → subscription active ဖြစ်သည်။
5. Customer က profile တောင်းသည် → protocol အလိုက် provisioning ဖြစ်သည်။

Payment provider auto-checkout ကို UI တွင် မဖွင့်ရသေးပါ။ လက်ရှိ Dashboard UI သည်
manual bank transfer/mobile wallet submission ကိုသာ ပြသည်။
