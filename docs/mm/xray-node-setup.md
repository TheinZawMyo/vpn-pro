# Xray (VLESS + REALITY) VPS Setup လမ်းညွှန်

> **အရေးကြီး — လက်ရှိ platform တွင် Xray support မရှိသေးပါ။**
> Plan/Node validation နှင့် profile creation တွင် `outline`, `wireguard` သာ လက်ရှိအလုပ်လုပ်သည်။
> `openvpn` သည် placeholder သာ ဖြစ်ပြီး customer က မတောင်းနိုင်ပါ။ `xray` ကို model, handler,
> plan, UI, provisioning code များတွင် ထည့်ရန် လိုအပ်သည်။
> ဤစာရွက်စာတမ်းသည် Xray server ကို ကိုယ်တိုင် setup/စမ်းသပ်ရန်နှင့် နောက်ပိုင်း platform နှင့်
> ချိတ်ဆက်ရန် လိုအပ်ချက်များကို ဖော်ပြသည်။

## 1. ဘယ် Xray protocol ကို ရွေးမလဲ

အကြံပြုချက် — **VLESS + REALITY + Vision (TCP 443)**။

- TLS certificate မလိုအပ်ဘဲ TLS 1.3 disguise ရသည်
- Client တစ်ဦးစီအတွက် UUID ဖြင့် ခွဲခြားနိုင်သည်
- Server သည် REALITY private key ကို သိမ်းသည်; client က public key ကိုသာ ရသည်
- Revocation လုပ်ရန် UUID ကို server မှ ဖယ်ရှားရသည်
- Traffic stats/usage အတွက် Xray stats API ကို ဖွင့်ထားနိုင်သည်

အခြားရွေးချယ်စရာများ — VLESS + WebSocket + TLS (CDN နောက်တွင်), Trojan + TLS။
ရွေးထားသော protocol အပေါ်မူတည်၍ client config fields နှင့် agent logic ကွဲပြားမည်။

## 2. VPS ရွေးချယ်ခြင်း

- Ubuntu 24.04 LTS
- Public IPv4
- Bandwidth ကို အဓိကထားရွေးပါ
- VLESS + REALITY တွင် TLS terminate မလိုသဖြင့် CPU/RAM သက်သာသည်
- 1 vCPU / 1 GB RAM / 20 GB disk ဖြင့် စတင်နိုင်သည် (user အရေအတွက်နှင့် bandwidth ပေါ်မူတည်သည်)
- Control plane နှင့် သီးခြား VPS ဖြစ်ရမည်

## 3. OS အခြေခံပြင်ဆင်ခြင်း

```sh
sudo apt update && sudo apt upgrade -y
sudo apt install -y curl ca-certificates unzip ufw
sudo timedatectl set-timezone UTC
```

SSH key ဖြင့်သာ login လုပ်ပါ။ Password/root login ပိတ်ပါ။

## 4. Xray-core တပ်ဆင်ခြင်း

Xray-core ၏ official GitHub release မှ Linux 64-bit archive ကို download လုပ်ပြီး checksum စစ်ပါ။

```sh
# Version ကို pin လုပ်ပါ (ဥပမာ v25.x — လက်ရှိ stable version ကို စစ်ပါ)
XRAY_VERSION=v25.10.15

curl -fLO "https://github.com/XTLS/Xray-core/releases/download/${XRAY_VERSION}/Xray-linux-64.zip"
curl -fLO "https://github.com/XTLS/Xray-core/releases/download/${XRAY_VERSION}/Xray-linux-64.zip.dgst"
# .dgst ထဲက SHA2-256 ကို shasum -a 256 နှင့် နှိုင်းယှဉ်ပါ
shasum -a 256 Xray-linux-64.zip
unzip -o Xray-linux-64.zip -d /tmp/xray
sudo install -m 0755 /tmp/xray/xray /usr/local/bin/xray
/usr/local/bin/xray version
```

(`XRAY_VERSION` နှင့် download URL သည် release အလိုက် ကွဲပြားနိုင်သည်။ Download မလုပ်မီ
release page မှ version နှင့် filename ကို စစ်ဆေးပါ။)

## 5. Key နှင့် UUID ဖန်တီးခြင်း

REALITY keypair —

```sh
xray x25519
```

Private key ကို server config တွင်သာ ထားပါ။ Public key ကို client config အတွက် သိမ်းပါ။

Client UUID တစ်ဦးစီအတွက် —

```sh
xray uuid
```

နောက်ပိုင်း platform က customer profile တစ်ခုစီအတွက် UUID ဖန်တီးပြီး server သို့ ထည့်မည်။
လက်ရှိစမ်းသပ်ရန် UUID တစ်ခု/နှစ်ခု ဖန်တီးထားနိုင်သည်။

## 6. Server Config

`/usr/local/etc/xray/config.json` ဥပမာ —

```json
{
  "log": {
    "loglevel": "warning"
  },
  "inbounds": [
    {
      "tag": "vless-reality",
      "listen": "0.0.0.0",
      "port": 443,
      "protocol": "vless",
      "settings": {
        "clients": [
          {
            "id": "REPLACE_WITH_CLIENT_UUID",
            "flow": "xtls-rprx-vision",
            "email": "test-user"
          }
        ],
        "decryption": "none"
      },
      "streamSettings": {
        "network": "tcp",
        "security": "reality",
        "realitySettings": {
          "show": false,
          "dest": "www.example.com:443",
          "xver": 0,
          "serverNames": ["www.example.com"],
          "privateKey": "REPLACE_WITH_REALITY_PRIVATE_KEY",
          "shortIds": ["0123456789abcdef"]
        }
      },
      "sniffing": {
        "enabled": true,
        "destOverride": ["http", "tls", "quic"],
        "routeOnly": true
      }
    }
  ],
  "outbounds": [
    {
      "protocol": "freedom",
      "tag": "direct"
    },
    {
      "protocol": "blackhole",
      "tag": "block"
    }
  ],
  "routing": {
    "rules": [
      {
        "type": "field",
        "ip": ["geoip:private"],
        "outboundTag": "block"
      }
    ]
  }
}
```

သတိထားရန် —

- `dest`/`serverNames` သည် သင်၏ target region မှ ရောက်နိုင်ပြီး ယုံကြည်ရသော TLS 1.3 site ဖြစ်ရမည်။
  သင့် VPS မှ `curl -I https://www.example.com` ဖြင့် စမ်းပါ။
- `privateKey` ကို server ပေါ်တွင်သာ ထားပါ။ Client က `publicKey` ကိုသာ ရမည်။
- `shortIds` ကို random hex ဖြင့် သတ်မှတ်ပါ။
- `geoip:private` block rule သည် VPS ၏ internal/private network သို့ client များ မရောက်အောင် ကာကွယ်သည်။
- `clients` ကို manual edit လုပ်ပြီး restart လုပ်ခြင်းထက် နောက်ပိုင်းတွင် Xray API (HandlerService) ဖြင့်
  user add/remove လုပ်ရန် စီစဉ်ပါ။

Config စစ်ဆေးခြင်း —

```sh
sudo useradd --system --home-dir /nonexistent --shell /usr/sbin/nologin xray || true
sudo mkdir -p /usr/local/etc/xray
sudo chown root:xray /usr/local/etc/xray
sudo chmod 750 /usr/local/etc/xray
sudo chown root:xray /usr/local/etc/xray/config.json
sudo chmod 640 /usr/local/etc/xray/config.json
xray run -test -config /usr/local/etc/xray/config.json
```

### systemd service

`/etc/systemd/system/xray.service` —

```ini
[Unit]
Description=Xray Service
After=network-online.target
Wants=network-online.target

[Service]
User=xray
Group=xray
ExecStart=/usr/local/bin/xray run -config /usr/local/etc/xray/config.json
Restart=always
RestartSec=3
LimitNOFILE=65535
CapabilityBoundingSet=CAP_NET_BIND_SERVICE
AmbientCapabilities=CAP_NET_BIND_SERVICE
NoNewPrivileges=true

[Install]
WantedBy=multi-user.target
```

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now xray
sudo systemctl status xray --no-pager
```

## 7. Firewall

VLESS + REALITY (TCP) အတွက် TCP 443 ကိုသာ ဖွင့်ရမည် —

```sh
sudo ufw default deny incoming
sudo ufw default allow outgoing
sudo ufw allow OpenSSH
sudo ufw allow 443/tcp
sudo ufw enable
```

Cloud provider security group တွင်လည်း TCP 443 ဖွင့်ပါ။
SSH ကို သင်၏ IP မှသာ ခွင့်ပြုပါ။
Xray API management port (ဥပမာ `127.0.0.1:10085`) ကို localhost မှသာ ဖွင့်ပါ — public မဖွင့်ပါနှင့်။

## 8. Client Config (စမ်းသပ်ရန်)

Client တွင် အောက်ပါ metadata လိုသည် —

- Address: VPS public IP
- Port: 443
- UUID: `REPLACE_WITH_CLIENT_UUID`
- Flow: `xtls-rprx-vision`
- Security: `reality`
- SNI/serverName: `www.example.com`
- Fingerprint: `chrome` (သို့မဟုတ် client ရွေးချယ်မှု)
- Public key: `xray x25519` မှ public key
- Short ID: `0123456789abcdef`
- SpiderX: `/` (optional)

v2rayN / Nekoray / Xray client များတွင် ထည့်ပြီး internet ရကြောင်း စမ်းပါ။
UUID နှင့် REALITY public key/shortId သည် credential ဖြစ်သည် — customer ကိုသာ ပြရမည်။

## 9. Platform ဘက်တွင် ထပ်လုပ်ရမည့်အလုပ်များ

Xray ကို platform တွင် အပြည့်အစုံ support လုပ်ရန် —

1. **Models / migrations**
   - `vpn_nodes` တွင် Xray fields — `endpoint`, `port`, `reality_public_key`, `reality_short_ids`,
     `server_names`, `dest`, `fingerprint`, `flow`, stats/API config reference (private key ကို DB မထည့်ပါ)
   - `vpn_peers` (သို့မဟုတ် profile secret metadata) တွင် `client_uuid` (customer profile နှင့် unique),
     `email`/label, `status`
   - Profile config များကို encrypted-at-rest သို့မဟုတ် derive-on-read လုပ်ပါ; private key မသိမ်းပါ
2. **Protocol validation / UI**
   - `handlers/plans/plans.go`, `handlers/nodes/nodes.go`, `handlers/profiles/profiles.go`,
     `handlers/customer/customer.go` တို့တွင် `xray` ထည့်ခြင်း
   - Admin node form တွင် Xray fields ထည့်ခြင်း
   - Customer dashboard တွင် `xray` protocol option နှင့် config display/download ထည့်ခြင်း
3. **Provisioning**
   - Node agent (သို့မဟုတ် control-plane adapter) က Xray API ဖြင့် UUID add/remove လုပ်နိုင်ရမည်
   - Command types — `xray.user.add`, `xray.user.remove` သို့မဟုတ် generic `peer.add`/`peer.remove`
     payload ကို protocol-aware လုပ်ခြင်း
   - Idempotency, expiry, retry, desired-state reconcile ကို WireGuard ကဲ့သို့ အတူတူ လုပ်ရမည်
4. **Revocation / expiry / refund**
   - Profile revoke/expiry/refund တွင် Xray user ကို ချက်ချင်း disable/remove လုပ်ပြီး
     အတည်ပြုမှသာ `revoked` လုပ်ခြင်း
5. **Usage / quota**
   - Xray stats API မှ per-user uplink/downlink ကို ပုံမှန် sync လုပ်ပြီး `bytes_used` နှင့် plan quota enforce
6. **Config response**
   - `GET /dashboard/profiles/{id}/config` တွင် Xray client JSON/URI ပြန်ပေးခြင်း
   - `Cache-Control: no-store, private`, `Pragma: no-cache`, `Referrer-Policy: no-referrer`
   - Private key မပါ၊ credential များကို log မရေးပါ
7. **Security**
   - Xray API port ကို localhost/private network သာ
   - REALITY private key ကို node ပေါ်တွင်သာ
   - Agent↔control plane signing (per-node credential/mTLS)
   - Route rules ဖြင့် private/internal network ပိတ်ခြင်း
8. **Testing**
   - Add/remove/duplicate command, expired command, node timeout reconciliation,
     revocation blocking, ownership, no-store headers, no secret persistence/logging
   - Client connectivity test ကို staging တွင် လက်တွေ့စမ်းခြင်း

## 10. ဥပဒေနှင့် လုံခြုံရေးသတိပေးချက်

- REALITY `dest`/`serverNames` ရွေးချယ်ရာတွင် သက်ဆိုင်ရာ site ၏ terms နှင့် ဒေသဆိုင်ရာ ဥပဒေကို လေးစားပါ။
- VPN ဝန်ဆောင်မှုရောင်းချခြင်းဆိုင်ရာ ဥပဒေအကြံပေးချက်ကို မစမီ ရယူပါ။
- "no logs" ဟု မကြေညာမီ log သိမ်းဆည်းမှုမူဝါဒနှင့် retention ကို ရှင်းလင်းစွာ သတ်မှတ်ပါ။
- Xray-core version ကို pin လုပ်ပြီး security update များကို ပုံမှန် apply လုပ်ပါ။
