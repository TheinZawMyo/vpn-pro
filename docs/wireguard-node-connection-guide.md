# WireGuard node connection guide

This guide describes the WireGuard node architecture and security requirements. The Laravel for Go control plane now includes the WireGuard node model, signed provisioning command outbox, signed node API (`/api/node/v1/*`), peer allocation, reconciliation, and customer config metadata. The node agent service itself is still not included in this repository and must be implemented and deployed on each VPN node before enabling WireGuard in a production plan.

For current Burmese setup and operations documentation, see `docs/mm/README.md` (especially `docs/mm/wireguard-node-setup.md` and `docs/mm/node-agent-protocol.md`).

## Target architecture

```text
Customer browser                         Control plane                         VPN node
----------------                         ------------                          --------
Generate client key pair locally
POST public key + region  ----------->  Reserve slot, select healthy node
                                        Allocate tunnel IP
                                        Save pending peer + operation
                                        Queue signed/idempotent command ----->  Agent adds peer with `wg`
                                        <-------------------------------------  Agent confirms applied state
GET profile config metadata --------->  Return endpoint, server public key,
                                        tunnel address, DNS and routes
Assemble `.conf` locally
Import into official WireGuard client
```

The client private key must stay in the browser/device. The control plane stores only the client public key. The node's private key stays on that node. Never include either private key in database rows, logs, operation payloads, analytics, or support tickets.

The node agent should make outbound HTTPS connections to the control plane. Do not expose a privileged agent port on the public internet. Authenticate each node with mTLS or a unique, rotatable node credential held in a secret manager. Verify the node identity, request signature, command ID, expiry, and operation scope on every command.

## 1. Provision a Linux node

Use a supported Ubuntu LTS host with a public IP, a reserved private management path to the control plane if available, and enough capacity for the expected peer count. Keep SSH restricted to an administrative allowlist. Apply OS security updates and use a dedicated non-root service account for the agent.

Install WireGuard tools:

```sh
sudo apt update
sudo apt install -y wireguard wireguard-tools nftables
```

Enable IPv4 forwarding (enable IPv6 only if the service will route IPv6 too):

```sh
sudo tee /etc/sysctl.d/90-vpn-forwarding.conf >/dev/null <<'EOF'
net.ipv4.ip_forward=1
EOF
sudo sysctl --system
```

Create the server key on the node. Do not copy the private key to the control plane:

```sh
sudo install -d -m 0700 /etc/wireguard
sudo sh -c 'umask 077; wg genkey > /etc/wireguard/wg0.key; wg pubkey < /etc/wireguard/wg0.key > /etc/wireguard/wg0.pub'
sudo chmod 0600 /etc/wireguard/wg0.key
sudo chmod 0644 /etc/wireguard/wg0.pub
sudo cat /etc/wireguard/wg0.pub
```

Register the public key, public endpoint, region, interface name, tunnel CIDR, DNS policy, maximum peers, and supported protocols in the control plane. Treat the public key as public metadata. Keep the private key local and back it up only through the node's approved encrypted backup process.

## 2. Configure the WireGuard interface

Choose a non-overlapping tunnel range for each node. For example, reserve `10.80.10.0/24` for one node and assign one `/32` per peer. Do not reuse a peer IP on that node. Avoid ranges that commonly overlap customer LANs; publish the chosen ranges in the client config only when policy requires access to them.

Create `/etc/wireguard/wg0.conf` with the node's interface private key and a UDP listen port. Replace the placeholders locally; do not commit this file:

```ini
[Interface]
Address = 10.80.10.1/24
ListenPort = 51820
PrivateKey = <contents of /etc/wireguard/wg0.key>
SaveConfig = false
```

Protect it and start the interface:

```sh
sudo chown root:root /etc/wireguard/wg0.conf
sudo chmod 0600 /etc/wireguard/wg0.conf
sudo systemctl enable --now wg-quick@wg0
sudo wg show wg0
```

Allow UDP `51820` (or the selected port) from the internet in both the cloud firewall/security group and the host firewall. The interface must be able to forward customer traffic to the internet. Configure forwarding and NAT in the host's managed nftables rules. Example only; replace `ens3` with the real external interface and merge with the host firewall policy:

```nft
table inet vpn_filter {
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

Persist nftables using the distribution's nftables service. Validate rules with the existing firewall owner before applying them remotely so an error cannot lock out SSH. If the server already has a firewall manager, configure the equivalent rules there rather than running competing managers.

## 3. Add control-plane data and constraints

Add a `vpn_nodes` model/table with at least:

- `id`, stable node identifier, name, region, protocol, public endpoint, listen port, server public key, interface name, tunnel CIDR, DNS settings, and allowed routes.
- `status` (`provisioning`, `healthy`, `degraded`, `draining`, `offline`, `maintenance`) and `last_heartbeat_at`.
- Capacity values (`max_peers`, `allocated_peers`) with an atomic allocation policy.
- Node credential reference or certificate identity. Do not put raw long-lived credentials in normal model JSON or Inertia props.

Add peer allocation data to profiles (or a dedicated `vpn_peers` table): node ID, client public key, assigned tunnel IP, operation state, and timestamps. Add database uniqueness constraints for `(node_id, client_public_key)` and `(node_id, assigned_tunnel_ip)`. Add an operation table with a unique idempotency key, profile ID, node ID, command type, state, attempt count, last error code, and timestamps. Do not store raw private keys or full configs in these tables.

Keep profile slot reservation, healthy-node selection, capacity reservation, and tunnel IP allocation in one transaction. Lock the chosen node and subscription rows in a consistent order. Enforce uniqueness in the database too; on a collision, retry allocation within a bounded limit. Never pick a node that is unhealthy, draining, offline, or in maintenance.

## 4. Implement the node agent and command protocol

Run a small agent service on every node. It should:

1. Poll or maintain an outbound authenticated connection to fetch commands for its node.
2. Validate the command's node ID, signature, expiry, idempotency key, and supported command type.
3. Apply peer changes using a WireGuard API/library or carefully invoked `wg` commands with argument arrays. Never interpolate user-controlled values into a shell command.
4. Persist a local command receipt so repeated command IDs return the original result instead of duplicating work.
5. Report `applied`, `already_applied`, or a safe error code plus observed peer state. Do not report or log key material.
6. Send heartbeats with agent version, interface state, peer count, capacity, and health. Do not send customer traffic contents.

Use commands such as `peer.add`, `peer.remove`, `peer.block`, and `peer.inspect`. Commands should carry a command ID, profile ID, node ID, client public key, assigned `/32`, allowed routes, and expiry. They must not carry a client or server private key. A peer add must set the public key and allowed IP only; a peer remove must identify the same public key and be safe to repeat.

The control plane should acknowledge an operation only after the agent confirms it. If an agent times out, keep the profile pending/revoking and reconcile by command ID and public key before retrying. Do not create a second peer or release its tunnel IP until the node confirms removal or a defined offline-node policy completes.

## 5. Keep client key generation on the device

Use a tested WireGuard implementation to create the client's key pair on the client device. A browser implementation is acceptable only after validating X25519 support and WireGuard key encoding in every supported browser. A private key must remain in memory only long enough to assemble the profile config; clear UI state on hide, logout, or page navigation. Do not put private keys in local storage, session storage, URL parameters, form logs, or error reports.

Submit the client public key to the authenticated profile-create endpoint. The server validates its encoding and uniqueness, reserves the subscription slot and tunnel IP, then asks the selected node to add that public key. Once confirmed, return only the configuration metadata needed by the client:

- node endpoint and server public key;
- assigned client tunnel address;
- DNS setting and allowed routes;
- keepalive value if required by the supported network environment.

Assemble the WireGuard config on the device using the locally held private key. The resulting file has this shape:

```ini
[Interface]
PrivateKey = <local client private key>
Address = <assigned client tunnel address>
DNS = <configured DNS servers>

[Peer]
PublicKey = <node public key>
Endpoint = <node host>:<UDP port>
AllowedIPs = <routes approved by the plan>
PersistentKeepalive = 25
```

Do not substitute placeholder metadata in production. Do not return a config until the peer add is confirmed. If private-key handling in the browser cannot meet these requirements, provide a desktop/mobile setup flow where the official WireGuard client generates the key pair and the customer submits only its public key.

Treat a QR code or downloaded config as a credential because it contains the client's private key. Generate the QR in the customer device/browser from the in-memory config; do not send it to an external QR service. Serve metadata and config-related responses with `Cache-Control: no-store`, `Pragma: no-cache`, and `Referrer-Policy: no-referrer`. Never include config content in analytics or support screenshots. Hide and clear the config after import, and give customers explicit revoke-and-regenerate instructions.

## 6. Connect the repository routes and services

Follow the current repository layout (`models/`, `handlers/`, `services/`, `jobs/`, `routes/api.go`, and `database/migrations/`). Add authenticated customer endpoints for:

- create a WireGuard profile from a public key and requested region;
- retrieve configuration metadata for an active, owned profile;
- request profile revocation;
- inspect status without returning secret fields.

Add internal node endpoints for heartbeat, command fetch/acknowledgement, and reconciliation. Internal endpoints must not use customer session authentication. Authenticate each node independently and scope every operation to the authenticated node ID. Rate limit customer profile creation and protect internal endpoints against replay.

Wire this behavior through an application service or focused actions, not through handlers that issue remote shell commands. Use an outbox/queue pattern so a committed pending operation cannot be lost between the database transaction and command dispatch. Keep node HTTP credentials in application configuration/secret management and use TLS verification; never disable certificate checks in production.

The current `AccessKey` model is Outline-oriented (`OutlineKeyID` and `AccessURL`). Before enabling WireGuard, add protocol-specific peer/node fields and update profile serialization so secrets remain excluded. Keep Outline key retrieval separate from WireGuard config metadata so a WireGuard request can never return an Outline key or vice versa.

## 7. Test and operate before enabling plans

Add feature and agent tests for:

- two simultaneous requests competing for the last profile slot;
- duplicate create requests with the same idempotency key;
- duplicate public key and tunnel-IP allocation conflicts;
- a node that is draining or over capacity;
- repeated add/remove command delivery;
- agent timeout followed by safe reconciliation;
- revocation blocking configuration immediately;
- ownership checks preventing another customer from reading metadata;
- no private key in database records, logs, job payloads, or JSON props;
- config and QR responses carrying no-store/referrer headers.

Before production, exercise the full path on a staging node, verify traffic and DNS from supported client platforms, test firewall and MTU behavior, confirm reconnect after node restart, and test revocation while the agent is offline. Add heartbeat alerting, capacity dashboards, key rotation procedures, OS patching, encrypted node backups, and an incident procedure for a compromised node.

Do not add `wireguard` to a production plan's `allowed_protocols` until node selection, peer provisioning, configuration delivery, revocation, and reconciliation work end to end.
