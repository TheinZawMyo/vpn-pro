# WireGuard VPN Node Setup လမ်းညွှန်

ဤလမ်းညွှန်သည် WireGuard server VPS တစ်ခုကို setup လုပ်ပြီး VPN platform ၏ control plane နှင့်
ချိတ်ဆက်နည်းကို ရှင်းပြသည်။

> **လိုအပ်ချက်**: Control plane ဘက်ရှိ WireGuard lifecycle သည် ရှိပြီးဖြစ်သည်။
> သို့သော် **node agent binary/service ကို ဤ repository တွင် မရေးရသေးပါ**။
> အောက်ပါအဆင့်များတွင် WireGuard server ကို setup လုပ်ခြင်းနှင့် agent အတွက် လိုအပ်သော
> system requirements/contract များကို ဖော်ပြထားသည်။ Agent မရှိသေးမီ WireGuard profile များ
> `pending` တွင်သာ ကျန်နေမည်။

## 1. VPS ရွေးချယ်ခြင်း

- Ubuntu 24.04 LTS
- Public IPv4 (နှင့် လိုအပ်လျှင် IPv6)
- Bandwidth ကို အဓိကထားရွေးပါ — WireGuard သည် CPU/RAM ထက် bandwidth ပိုအရေးကြီးသည်
- ဥပမာ — 1 vCPU / 1 GB RAM / 20 GB disk ဖြင့် user 30–80 ဦးခန့် စတင်နိုင်သည် (bandwidth ပေါ်မူတည်သည်)
- Control plane နှင့် သီးခြား VPS ဖြစ်ရမည်
- Cloud firewall/security group ရှိသော provider ကို ရွေးပါ

## 2. OS အခြေခံပြင်ဆင်ခြင်း

```sh
sudo apt update && sudo apt upgrade -y
sudo apt install -y wireguard wireguard-tools nftables curl ca-certificates
```

### SSH လုံခြုံရေး

- SSH key ဖြင့်သာ login လုပ်ပါ။ Password login ပိတ်ပါ။
- SSH (22) ကို သင်၏ IP မှသာ ခွင့်ပြုပါ။
- Time sync အလုပ်လုပ်နေကြောင်း စစ်ပါ (signed command timestamp အတွက် လိုသည်) —

```sh
timedatectl status
```

### IPv4 forwarding

```sh
sudo tee /etc/sysctl.d/90-vpn-forwarding.conf >/dev/null <<'EOF'
net.ipv4.ip_forward=1
EOF
sudo sysctl --system
```

IPv6 ကို route လုပ်မည်ဆိုလျှင် `net.ipv6.conf.all.forwarding=1` ကိုလည်း ထည့်ပါ။
မလုပ်လျှင် client config ရဲ့ allowed routes ကို IPv4 သာ ထားပါ။

## 3. WireGuard Server Key နှင့် Interface

Private key ကို node ပေါ်တွင်သာ ထားပါ။ Control plane သို့ မပို့ပါနှင့်။

```sh
sudo install -d -m 0700 /etc/wireguard
sudo sh -c 'umask 077; wg genkey > /etc/wireguard/wg0.key; wg pubkey < /etc/wireguard/wg0.key > /etc/wireguard/wg0.pub'
sudo chmod 0600 /etc/wireguard/wg0.key
sudo chmod 0644 /etc/wireguard/wg0.pub
sudo cat /etc/wireguard/wg0.pub
```

ထွက်လာသော public key ကို admin panel တွင် ထည့်ရမည်။ Private key ကို backup လုပ်လိုလျှင်
encrypted backup သို့မဟုတ် provider snapshot ဖြင့်သာ လုပ်ပါ။

Node တစ်ခုစီအတွက် **မထပ်သော tunnel CIDR** ရွေးပါ။ ဥပမာ —

- Node 1: `10.80.10.0/24` (server `.1`, client များ `.2` မှစ)
- Node 2: `10.80.11.0/24`

`/etc/wireguard/wg0.conf` —

```ini
[Interface]
Address = 10.80.10.1/24
ListenPort = 51820
PrivateKey = <contents of /etc/wireguard/wg0.key>
SaveConfig = false
```

`SaveConfig = false` ထားပါ — agent က `wg set` ဖြင့် peer များကို ထည့်/ဖျက်မည်ဖြစ်၍
`wg0.conf` ကို agent က ပြင်ရန် မလိုပါ။ Server restart လျှင် agent က desired-state မှ peer များကို
ပြန်ထည့်နိုင်သည်။

```sh
sudo chown root:root /etc/wireguard/wg0.conf
sudo chmod 0600 /etc/wireguard/wg0.conf
sudo systemctl enable --now wg-quick@wg0
sudo wg show wg0
```

## 4. NAT နှင့် Firewall

External interface ကို ရှာပါ —

```sh
ip route show default
```

ဥပမာ output တွင် `dev ens3` ပါလျှင် `ens3` ကို အောက်ပါ rule များတွင် ထည့်ပါ။

`/etc/nftables.conf` ဥပမာ (လက်ရှိ firewall ရှိလျှင် ၎င်းနှင့် ပေါင်းစပ်ပါ၊ competing firewall manager များ မထားပါနှင့်) —

```nft
#!/usr/sbin/nft -f

flush ruleset

table inet vpn_filter {
  chain input {
    type filter hook input priority filter; policy drop;
    iifname "lo" accept
    ct state established,related accept
    ip saddr <YOUR_ADMIN_IP>/32 tcp dport 22 accept
    tcp dport 80 accept
    tcp dport 443 accept
    # Node agent port — control plane IP မှသာ ခွင့်ပြုပါ
    ip saddr <CONTROL_PLANE_IP>/32 tcp dport 8443 accept
    udp dport 51820 accept
  }

  chain forward {
    type filter hook forward priority filter; policy drop;
    iifname "wg0" oifname "ens3" accept
    iifname "ens3" oifname "wg0" ct state established,related accept
  }
}

table ip vpn_nat {
  chain postrouting {
    type nat hook postrouting priority srcnat; policy accept;
    oifname "ens3" ip saddr 10.80.10.0/24 masquerade
  }
}
```

```sh
sudo nft -c -f /etc/nftables.conf   # syntax စစ်ပါ
sudo systemctl enable --now nftables
sudo nft -f /etc/nftables.conf
```

> **သတိ**: firewall ကို အဝေးမှ ပြင်လျှင် SSH မပိတ်မိအောင် အရင်စမ်းပါ။
> Cloud provider security group တွင်လည်း UDP 51820 (သို့မဟုတ် ရွေးထားသော port) ကို ဖွင့်ပါ။
> Agent port 8443 ကို control plane IP မှသာ ခွင့်ပြုပါ။

## 5. Node Agent (လိုအပ်ချက်)

Agent သည် VPN node ပေါ်တွင် run မည့် သီးခြား service ဖြစ်သည်။
အသေးစိတ် contract ကို [node-agent-protocol.md](node-agent-protocol.md) တွင် ကြည့်ပါ။

Agent လုပ်ရမည့်အဓိကတာဝန်များ —

1. `POST {agent_url}/commands` ကို HTTPS ဖြင့် ဖွင့်ပြီး control plane ၏ HMAC signature ကို စစ်ဆေးခြင်း
2. Command ID အလိုက် local receipt သိမ်းပြီး retry/duplicate ကို idempotent ဖြစ်စေခြင်း
3. `peer.add`/`peer.update` အတွက် `wg set wg0 peer <public-key> allowed-ips <ip>/32`
   ကို shell မပါဘဲ argument array ဖြင့် run ခြင်း
4. `peer.remove`/`peer.revoke`/`peer.block` အတွက် `wg set wg0 peer <public-key> remove`
5. ရလဒ်ကို `/api/node/v1/commands/{command_id}/result` သို့ signed request ဖြင့် ပို့ခြင်း
6. 30–60 စက္ကန့်တစ်ကြိမ် `/api/node/v1/heartbeat` ပို့ခြင်း
7. ပုံမှန် `/api/node/v1/nodes/{node_key}/desired-state` ကို ခေါ်ပြီး local peer များနှင့် reconcile လုပ်ခြင်း
8. Server private key ကို မဖတ်ခြင်း၊ log များတွင် secret/private key မရေးခြင်း

### Agent အတွက် systemd ဥပမာ

Agent binary ကို `/usr/local/bin/vpn-node-agent` တွင် ထားပြီး config ကို
`/etc/vpn-node-agent/config.env` (permission 0600) တွင် ထားသည်ဟု ယူဆပါ —

```ini
NODE_KEY=sg-wg-1
CONTROL_PLANE_URL=https://vpn.example.com
NODE_AGENT_SECRET=REPLACE_WITH_SECRET
AGENT_LISTEN=0.0.0.0:8443
AGENT_STATE_DIR=/var/lib/vpn-node-agent
```

`/etc/systemd/system/vpn-node-agent.service` —

```ini
[Unit]
Description=VPN Node Agent
After=network-online.target wg-quick@wg0.service
Wants=network-online.target

[Service]
User=vpn-agent
Group=vpn-agent
EnvironmentFile=/etc/vpn-node-agent/config.env
ExecStart=/usr/local/bin/vpn-node-agent
Restart=always
RestartSec=3
AmbientCapabilities=CAP_NET_ADMIN CAP_NET_BIND_SERVICE
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ReadWritePaths=/var/lib/vpn-node-agent
ProtectKernelTunables=true
ProtectControlGroups=true

[Install]
WantedBy=multi-user.target
```

> Agent binary သည် ဤ repository တွင် မပါသေးပါ။ သင်၏ developer က protocol doc အတိုင်း
> ရေးပြီး ဤနေရာတွင် deploy ရမည်။

### Agent HTTPS/TLS

- Agent port ကို public internet မှာ မဖွင့်ပါနှင့်။ Control plane IP ကိုသာ firewall ဖြင့် ခွင့်ပြုပါ။
- အနည်းဆုံး internal TLS certificate (private CA သို့မဟုတ် Let's Encrypt DNS challenge) သုံးပါ။
- Control plane က agent URL ကို `https://...` ဖြင့်သာ သတ်မှတ်ပါ။
- နောက်ပိုင်းတွင် mTLS သို့မဟုတ် per-node secret သို့ ရွှေ့ရန် စီစဉ်ပါ။

## 6. Admin Panel တွင် Node မှတ်ပုံတင်ခြင်း

`/admin/nodes` တွင် အောက်ပါအတိုင်း ဖြည့်ပါ —

| Field | ဥပမာ / ရှင်းလင်းချက် |
| --- | --- |
| Stable node key | `sg-wg-1` (ပြောင်းလဲခြင်းမရှိသော key; agent config နှင့် ကိုက်ရမည်) |
| Name | `Singapore WireGuard 1` |
| Protocol | `wireguard` |
| Region | `SG` (လက်ရှိ code တွင် SG/JP/TH/US) |
| Country / City | `Singapore` / `Singapore` (city verified ကို သိမှသာ အမှန်ခြစ်ပါ) |
| Endpoint | Public IP သို့မဟုတ် DNS (ဥပမာ `sg1.example.com`); port ကို Listen port မှ ပေါင်းထည့်မည် |
| Status | `healthy` (agent heartbeat မရသေးမီ healthy မထားပါနှင့် — သို့မဟုတ် ပထမ `offline` ထားပြီး heartbeat ရမှ healthy လုပ်ပါ) |
| Capacity | ဤ node တွင် ထားမည့် peer အများဆုံးအရေအတွက် |
| Listen port | `51820` |
| Server public key | `wg pubkey` မှ ရသော public key |
| Interface name | `wg0` |
| Tunnel CIDR | `10.80.10.0/24` (node တစ်ခုစီ မတူရ) |
| DNS servers | `1.1.1.1` သို့မဟုတ် `1.1.1.1,8.8.8.8` |
| Allowed routes | `0.0.0.0/0` (split tunnel လိုလျှင် သက်ဆိုင်ရာ CIDR များ) |
| Persistent keepalive | `25` |
| Node agent URL | `https://<node-private-or-public>:8443/agent` — control plane က နောက်ဆုံးတွင် `/commands` ထည့်မည် |
| Credential reference | လက်ရှိတွင် metadata သာ; secret manager reference အတွက် (အလုပ်မလုပ်ရသေးပါ) |

သတိထားရမည့်အချက် — profile များ allocated ရှိနေစဉ် node key, protocol, region, tunnel CIDR, server public key
များကို ပြောင်းလဲ၍ မရပါ။

## 7. Plan နှင့် Customer Flow စမ်းသပ်ခြင်း

1. Admin → Plans တွင် plan ဖန်တီးပါ —
   - `Allowed protocols`: `outline,wireguard`
   - `Allowed regions`: သက်ဆိုင်ရာ region (ဥပမာ `SG`)
   - `Max profiles`: 1–5
2. Customer အကောင့်ဖြင့် payment တင်၍ admin approve လုပ်ပါ (သို့မဟုတ် provider webhook ဖြင့် paid ဖြစ်စေပါ)။
3. Customer Dashboard တွင် profile တောင်းပါ —
   - Protocol: `wireguard`
   - Region: `SG`
   - Public key: client device တွင် ဖန်တီးထားသော WireGuard public key ကို ထည့်ပါ
4. ဖြစ်သင့်သည့်အစဉ် —
   - Profile သည် `pending` ဖြစ်သည်
   - Queue worker က `DispatchProvisioningCommand` job ကို run သည်
   - Control plane က agent ၏ `/agent/commands` သို့ signed POST ပို့သည်
   - Agent က `wg set` လုပ်ပြီး result ပို့သည်
   - Control plane က profile ကို `active` လုပ်သည်
   - Customer က config metadata ရယူသည် (server endpoint, server public key, tunnel address, DNS, routes,
     keepalive) — `Cache-Control: no-store` ပါသည်
5. စမ်းသပ်ရန် —
   - Customer က server metadata + local private key ဖြင့် WireGuard ကို configure လုပ်သည်
   - Handshake ဖြစ်ကြောင်း `sudo wg show wg0` တွင် peer latest handshake ဖြင့် စစ်ပါ
   - Internet traffic ထွက်ကြောင်း စစ်ပါ
6. Customer က revoke လုပ်ပါ — profile သည် `revoking` ဖြစ်ပြီး `peer.remove` command ပို့သည်။
   Agent က peer ဖျက်ပြီး result ပြန်မှ profile `revoked` ဖြစ်ပြီး slot/IP ပြန်လွှတ်သည်။

## 8. Troubleshooting

| ပြဿနာ | စစ်ဆေးရန် |
| --- | --- |
| Profile `pending` တွင်ကျန်နေသည် | Queue worker run နေသလား (`systemctl status vpn-manager-worker`), `agent_url` မှန်သလား, `NODE_AGENT_SECRET` နှစ်ဖက်ကိုက်သလား |
| Agent က 401 ပြန်သည် | Node နှင့် control plane clock ကွာနေသလား (`timedatectl`), canonical path (`/agent/commands`) ကိုက်သလား, secret မှန်သလား |
| `agent_unconfigured` / `delivery_failed` | Admin node တွင် agent URL ထည့်ထားသလား, firewall က control plane IP ကို ခွင့်ပြုသလား, agent service run နေသလား |
| Command expire ဖြစ်သည် | `PROVISIONING_COMMAND_TTL_SECONDS`, `provisioning:reconcile` scheduler run နေသလား |
| Config မရ (404) | Subscription active နှင့် entitlement ရှိသလား, profile status `active` လား, peer `active` လား |
| Tunnel ချိတ်မရ / internet မထွက် | Cloud firewall UDP 51820 ဖွင့်ထားသလား, `ip_forward=1` ဖြစ်သလား, nftables NAT/forward rule မှန်သလား, DNS မှန်သလား |
| Client နှစ်ဦး IP တူနေသည် | Tunnel CIDR မထပ်အောင် စစ်ပါ; DB unique constraint ကာကွယ်ထားသော်လည်း node CIDR မှားလျှင် ပြဿနာရှိနိုင်သည် |

## 9. Security Checklist

- [ ] Server private key ကို node ပေါ်တွင်သာ ထားသည်၊ backup encrypted ဖြစ်သည်
- [ ] Client private key ကို server သို့ မပို့ပါ၊ DB/log/config တွင် မသိမ်းပါ
- [ ] Agent port ကို control plane IP မှသာ ခွင့်ပြုသည်
- [ ] TLS verification ကို မပိတ်ထားပါ
- [ ] Agent သည် non-root + `CAP_NET_ADMIN` ဖြင့် run သည်
- [ ] `wg` command များကို shell interpolation မပါဘဲ argument array ဖြင့် run သည်
- [ ] OS/kernel/WireGuard update ကို ပုံမှန် run သည်
- [ ] Heartbeat/alert/monitoring ရှိသည်
- [ ] Node key/secret rotation လုပ်နည်း သတ်မှတ်ထားသည်
