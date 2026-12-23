# Node Agent Protocol (Control Plane ↔ VPN Node Agent)

ဤစာရွက်စာတမ်းသည် VPN node ပေါ်တွင် run မည့် node agent နှင့် control plane ကြား
လက်ရှိ code က မျှော်လင့်ထားသော contract ကို ဖော်ပြသည်။

> **အခြေအနေ** — control plane ဘက်ရှိ routes/provisioning logic သည် ရှိပြီးဖြစ်သည်။
> Node agent binary/service ကို ဤ repository တွင် မရေးရသေးပါ။ Agent ကို သီးခြား Go service အဖြစ်
> ရေးပြီး VPN node တိုင်းတွင် deploy ရမည်။

## 1. ဆက်သွယ်မှုဦးတည်ချက်

လက်ရှိ implementation တွင် နှစ်ဖက်စလုံး ရှိသည် —

1. **Control plane → Agent**: `POST {agent_url}/commands`
   - Control plane က `vpn_nodes.agent_url` ကို အသုံးပြုပြီး signed command ကို ပို့သည်။
   - ဥပမာ `agent_url = https://node1.internal:8443/agent` ဖြစ်လျှင် target သည်
     `https://node1.internal:8443/agent/commands` ဖြစ်ပြီး signature သည် path `/agent/commands` ကို cover လုပ်သည်။
   - ထို့ကြောင့် agent သည် HTTPS endpoint တစ်ခု expose လုပ်ရမည်။
   - **လုံခြုံရေး**: ဤ port ကို public internet မှာ မဖွင့်ထားပါနှင့်။ Cloud firewall/private network ဖြင့်
     control plane IP ကိုသာ ခွင့်ပြုပါ။ TLS certificate မှန်ကန်ရမည်။

2. **Agent → Control plane**: HTTPS requests
   - `POST /api/node/v1/heartbeat`
   - `POST /api/node/v1/commands/{command_id}/result`
   - `GET  /api/node/v1/nodes/{node_id}/desired-state`

Agent သည် control plane ၏ `APP_URL` (ဥပမာ `https://vpn.example.com`) ကို base URL အဖြစ်သုံးပြီး
TLS verification ကို မပိတ်ရ။

## 2. Signing (HMAC-SHA256)

Control plane နှင့် agent နှစ်ဖက်လုံးသည် `NODE_AGENT_SECRET` ကို သိရသည် (လက်ရှိတွင် shared secret တစ်ခုတည်း)။
Canonical string သည် အောက်ပါအတိုင်း ဖြစ်သည် —

```text
{node_key}
{METHOD}
{path}
{timestamp}
{sha256_hex(body)}
```

- `METHOD`: uppercase (`POST`, `GET` ...)
- `path`: request path (query string မပါ) — ဥပမာ `/api/node/v1/heartbeat` သို့မဟုတ် `/agent/commands`
- `timestamp`: Unix seconds (string)
- `body`: raw body bytes (GET/empty body ဆိုလျှင် empty string ၏ SHA-256)
- Signature = `hex(HMAC_SHA256(secret, canonical))`

Header များ —

| Header | အကြောင်းအရာ |
| --- | --- |
| `X-Node-Id` | Node key (တူညီသော `vpn_nodes.node_key`) |
| `X-Node-Timestamp` | Unix seconds |
| `X-Node-Signature` | HMAC hex |
| `X-Command-Id` | (control plane → agent) command ID |
| `Idempotency-Key` | (control plane → agent) idempotency key |
| `X-Command-Type` | `peer.add`, `peer.remove`, `peer.revoke`, `peer.block`, ... |
| `X-Command-Expires` | RFC3339 expiry |
| `X-Schema-Version` | လက်ရှိတွင် `1` |

Timestamp သည် `WEBHOOK_TOLERANCE_SECONDS` (default 300s) ထက် မကွာရ။ ထို့ကြောင့် **NTP/clock sync မဖြစ်မနေလိုသည်**။

## 3. Control Plane → Agent: `POST {agent_url}/commands`

Request body ဥပမာ —

```json
{
  "command_id": "32-char-hex",
  "node_id": "sg-wg-1",
  "command_type": "peer.add",
  "schema_version": 1,
  "issued_at": "2026-12-23T10:00:00Z",
  "expires_at": "2026-12-23T10:05:00Z",
  "idempotency_key": "peer.add:profile:123",
  "payload": {
    "profile_id": 123,
    "peer_id": 456,
    "client_public_key": "base64-32-byte-public-key",
    "assigned_tunnel_ip": "10.80.10.2",
    "allowed_routes": ["0.0.0.0/0"],
    "interface_name": "wg0",
    "persistent_keepalive": 25
  }
}
```

### Agent လုပ်ရမည့်အချက်များ

1. Request size ကန့်သတ်ပါ (control plane ≤ 64 KB)။
2. `X-Node-Id` သည် မိမိ node key နှင့် ကိုက်ကြောင်း၊ timestamp ကာလအတွင်းဖြစ်ကြောင်း၊ signature မှန်ကြောင်း စစ်ပါ။
3. `schema_version` = 1 မဟုတ်လျှင် ငြင်းပယ်ပါ။ `command_type` မသိလျှင် ငြင်းပယ်ပါ။
4. Expired command ကို ငြင်းပယ်ပါ။
5. **`command_id` အလိုက် local receipt** ကို durable storage (SQLite/JSON file, permission 0600) တွင် သိမ်းပါ။
   တူညီသော `command_id` ပြန်လာလျှင် အလုပ်ပြန်မလုပ်ဘဲ မူလ result ကို ပြန်ပေးပါ။
6. Payload ထဲက public key သည် WireGuard base64 32 bytes ဖြစ်ကြောင်း၊ tunnel IP သည် node ၏ CIDR အတွင်း
   ဖြစ်ကြောင်း စစ်ပါ။ shell string/path လက်မခံပါနှင့်။
7. `wg` ကို **argument array** ဖြင့်သာ run ပါ — shell interpolation မလုပ်ပါနှင့်။
   - `peer.add` / `peer.update`: `wg set <iface> peer <client_public_key> allowed-ips <tunnel_ip>/32`
   - `peer.remove` / `peer.revoke` / `peer.block`: `wg set <iface> peer <client_public_key> remove`
   - Command payload ထဲတွင် client private key သို့မဟုတ် server private key လုံးဝမပါ။ Agent သည်
     server private key ကို မဖတ်ရ။
8. အောင်မြင်လျှင် `200 OK` (သို့မဟုတ် `202 Accepted`) ပြန်ပြီး result ကို control plane သို့ ပို့ပါ။
   Dispatch code သည် 2xx ကို delivery success အဖြစ်ယူပြီး command ကို `awaiting_result` ပြောင်းသည်။
   4xx/5xx ပြန်လျှင် delivery failure ဖြစ်ပြီး reconcile လုပ်မည်။
9. Log များတွင် secret/private key/full config မရေးပါနှင့်။ Public key နှင့် command ID ကိုသာ ရေးပါ။
10. Local state ကို `desired-state` API နှင့် reconcile လုပ်ပါ (အောက်ပါအတိုင်း)။

## 4. Agent → Control Plane: Result

Command apply ပြီးနောက် (သို့မဟုတ် failure ဖြစ်လျှင်) —

```http
POST /api/node/v1/commands/{command_id}/result
X-Node-Id: <node_key>
X-Node-Timestamp: <unix>
X-Node-Signature: <hmac>
Content-Type: application/json
```

```json
{
  "command_id": "32-char-hex",
  "node_id": "sg-wg-1",
  "status": "applied",
  "message": "wireguard peer installed"
}
```

- `status`: `applied` / `already_applied` / `failed` / `rejected` / `error`
- Failure ဖြစ်လျှင် `error_code` နှင့် `message` ထည့်ပါ။
- `observed_peer` ကို optional အဖြစ် ထည့်နိုင်သည် —

```json
{
  "observed_peer": {
    "client_public_key": "...",
    "assigned_tunnel_ip": "10.80.10.2",
    "present": true
  }
}
```

Response သည် `{"status":"ok","command_id":"...","command_state":"applied","duplicate":false}`
ဖြစ်မည်။ တူညီသော result ကို ထပ်ပို့လျှင် `duplicate: true` ပြန်မည်။
Expired command အတွက် `410 Gone` ရနိုင်သည် — ထိုအခြေအနေတွင် agent သည် local reconcile လုပ်ပါ။

## 5. Heartbeat

`POST /api/node/v1/heartbeat` (signed)

```json
{
  "node_id": "sg-wg-1",
  "agent_version": "1.0.0",
  "status": "healthy",
  "interface_healthy": true,
  "peer_count": 42,
  "capacity": 100,
  "latency_ms": 25
}
```

- `status`: `healthy` / `degraded` / `offline`
- Agent သည် 30–60 စက္ကန့်တစ်ကြိမ် ပို့ပါ။
- `node.status` သည် `draining`/`maintenance` ဖြစ်နေလျှင် control plane က မဖုံးပါ။
- `latency_ms` ကို ပေးပို့လျှင် admin UI တွင် ပြမည်။
- Response သည် `Cache-Control: no-store` ပါသည်။

## 6. Desired State Reconciliation

`GET /api/node/v1/nodes/{node_key}/desired-state` (signed; `node_key` သို့မဟုတ် numeric node ID)

Response ဥပမာ —

```json
{
  "node_id": "sg-wg-1",
  "interface_name": "wg0",
  "listen_port": 51820,
  "server_public_key": "...",
  "schema_version": 1,
  "peers": [
    {
      "peer_id": 456,
      "profile_id": 123,
      "client_public_key": "...",
      "assigned_tunnel_ip": "10.80.10.2",
      "allowed_ip": "10.80.10.2/32",
      "status": "active"
    }
  ]
}
```

- `peers` တွင် `reserved`, `active`, `revoking` peers များ ပါသည်။ `removed`/`failed` မပါပါ။
- Agent သည် local `wg show <iface> allowed-all` (သို့မဟုတ် `wg show <iface> peers`) နှင့် နှိုင်းယှဉ်ပြီး
  desired list မှာ မပါသော peer များကို remove လုပ်ခြင်း၊ လိုနေသော peer များကို add လုပ်ခြင်းဖြင့်
  convergence လုပ်နိုင်သည်။
- `revoking` peer များကို ဖယ်ရှားပြီးနောက် control plane က `peer.remove` result ကို စောင့်သည်။
  Agent သည် result မပို့ရသေးလျှင် reconcile pass တွင် pending command များကို ပြန်စစ်ပါ။
- ဤ endpoint သည် key material မပေးပါ။

## 7. Security Checklist

- [ ] Agent port ကို control plane IP မှသာ ဝင်နိုင်သည်
- [ ] HTTPS/TLS certificate မှန်ကန်သည် (self-signed ဖြစ်လျှင် control plane က ယုံကြည်အောင် CA ထည့်ရမည်)
- [ ] `NODE_AGENT_SECRET` ကို file permission 0600 / secret manager တွင် ထားသည်
- [ ] Clock sync (chrony/systemd-timesyncd) အလုပ်လုပ်သည်
- [ ] Agent သည် non-root user + `CAP_NET_ADMIN` ဖြင့် run သည်
- [ ] Server private key ကို agent မဖတ်နိုင်ပါ
- [ ] Local receipt directory permission 0700/0600
- [ ] Logs တွင် secret/private key/config မပါ
- [ ] နောက်ပိုင်း per-node secret/mTLS သို့ ရွှေ့ရန် စီစဉ်ထားသည်
- [ ] `PROVISIONING_COMMAND_TTL_SECONDS`, `PROVISIONING_MAX_ATTEMPTS` ကို လုပ်ငန်းလိုအပ်ချက်နှင့် ချိန်ထားသည်
