import { Form } from "@inertiajs/react";
import AdminPagination, {
  type Paginated,
} from "../../../components/AdminPagination";
import AdminLayout from "../../../layouts/AdminLayout";

interface Node {
  id: number;
  node_key: string;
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
  last_heartbeat_at: string | null;
  listen_port: number;
  server_public_key: string | null;
  interface_name: string;
  tunnel_cidr: string | null;
  dns_servers: string;
  allowed_routes: string;
  persistent_keepalive: number;
  agent_url: string | null;
}
interface User {
  name: string;
}
interface Filters {
  protocol: string;
  region: string;
  status: string;
}
interface Props {
  nodes: Paginated<Node>;
  filters: Filters;
  user: User;
}

const field =
  "h-9 w-full rounded-md border border-slate-200 bg-white px-2.5 text-xs";

export default function Nodes({ nodes, filters, user }: Props) {
  return (
    <AdminLayout title="VPN nodes" section="VPN nodes" user={user}>
      <p className="text-sm text-slate-500">
        Only healthy nodes with free capacity are selected for profile
        reservations. WireGuard nodes need a valid server public key, tunnel
        CIDR, unique client address pool, and signed node agent URL before
        profiles can be provisioned.
      </p>
      <Form
        action="/admin/nodes"
        method="get"
        className="grid gap-3 rounded-xl border border-slate-200 bg-white p-4 sm:grid-cols-4"
      >
        <select
          name="protocol"
          defaultValue={filters.protocol}
          className={field}
        >
          <option value="">All protocols</option>
          <option value="outline">Outline</option>
          <option value="wireguard">WireGuard</option>
          <option value="openvpn">OpenVPN</option>
        </select>
        <select name="region" defaultValue={filters.region} className={field}>
          <option value="">All regions</option>
          <option value="SG">Singapore</option>
          <option value="JP">Japan</option>
          <option value="TH">Thailand</option>
          <option value="US">United States</option>
        </select>
        <select name="status" defaultValue={filters.status} className={field}>
          <option value="">All statuses</option>
          <option value="healthy">Healthy</option>
          <option value="degraded">Degraded</option>
          <option value="draining">Draining</option>
          <option value="maintenance">Maintenance</option>
          <option value="offline">Offline</option>
        </select>
        <button className="rounded-md bg-emerald-700 px-4 text-xs font-medium text-white">
          Filter nodes
        </button>
      </Form>
      <Form
        action="/admin/nodes"
        method="post"
        className="grid gap-3 rounded-xl border border-slate-200 bg-white p-4 sm:grid-cols-2 lg:grid-cols-5"
      >
        <NodeFields />
        <button className="self-end rounded-md bg-emerald-700 px-4 py-2 text-xs font-medium text-white">
          Add node
        </button>
      </Form>
      <section className="divide-y divide-slate-100 overflow-hidden rounded-xl border border-slate-200 bg-white">
        {nodes.data.length === 0 ? (
          <p className="p-8 text-center text-sm text-slate-500">
            No nodes configured yet.
          </p>
        ) : (
          nodes.data.map((node) => (
            <Form
              key={node.id}
              action={`/admin/nodes/${node.id}`}
              method="put"
              className="grid gap-3 p-4 sm:grid-cols-2 lg:grid-cols-5"
            >
              <p className="text-xs leading-5 text-slate-500">
                Last heartbeat:{" "}
                {node.last_heartbeat_at
                  ? new Date(node.last_heartbeat_at).toLocaleString()
                  : "Not reported"}{" "}
                · Latency checked:{" "}
                {node.latency_checked_at
                  ? new Date(node.latency_checked_at).toLocaleString()
                  : "Not measured"}
              </p>
              <NodeFields node={node} />
              <p className="self-center text-xs text-slate-500">
                {node.allocated}/{node.capacity} profiles ·{" "}
                {node.latency_ms === null
                  ? "latency unmeasured"
                  : `${node.latency_ms} ms`}
              </p>
              <button className="self-end rounded-md border border-slate-300 px-3 py-2 text-xs font-medium">
                Save node
              </button>
            </Form>
          ))
        )}
      </section>
      <AdminPagination
        links={nodes.links}
        from={nodes.from}
        to={nodes.to}
        total={nodes.total}
      />
    </AdminLayout>
  );
}

function NodeFields({ node }: { node?: Node }) {
  return (
    <>
      <label className="text-[10px] font-medium text-slate-600">
        Stable node key
        <input
          name="node_key"
          defaultValue={node?.node_key}
          required
          className={`${field} mt-1`}
        />
      </label>
      <label className="text-[10px] font-medium text-slate-600">
        Name
        <input
          name="name"
          defaultValue={node?.name}
          required
          className={`${field} mt-1`}
        />
      </label>
      <label className="text-[10px] font-medium text-slate-600">
        Protocol
        <select
          name="protocol"
          defaultValue={node?.protocol ?? "outline"}
          className={`${field} mt-1`}
        >
          <option value="outline">Outline</option>
          <option value="wireguard">WireGuard</option>
          <option value="openvpn">OpenVPN</option>
        </select>
      </label>
      <label className="text-[10px] font-medium text-slate-600">
        Region
        <select
          name="region_code"
          defaultValue={node?.region_code ?? "SG"}
          className={`${field} mt-1`}
        >
          <option value="SG">Singapore (SG)</option>
          <option value="JP">Japan (JP)</option>
          <option value="TH">Thailand (TH)</option>
          <option value="US">United States (US)</option>
        </select>
      </label>
      <label className="text-[10px] font-medium text-slate-600">
        Country
        <input
          name="country"
          defaultValue={node?.country}
          required
          placeholder="Singapore"
          className={`${field} mt-1`}
        />
      </label>
      <label className="text-[10px] font-medium text-slate-600">
        City
        <input
          name="city"
          defaultValue={node?.city}
          placeholder="City, if verified"
          className={`${field} mt-1`}
        />
        <span className="mt-1 flex items-center gap-1">
          <input
            type="checkbox"
            name="city_verified"
            value="true"
            defaultChecked={node?.city_verified}
          />
          City verified
        </span>
      </label>
      <label className="text-[10px] font-medium text-slate-600">
        Endpoint
        <input
          name="endpoint"
          defaultValue={node?.endpoint}
          required
          placeholder="host:port or host"
          className={`${field} mt-1`}
        />
      </label>
      <label className="text-[10px] font-medium text-slate-600">
        Status
        <select
          name="status"
          defaultValue={node?.status ?? "offline"}
          className={`${field} mt-1`}
        >
          <option value="healthy">Healthy</option>
          <option value="degraded">Degraded</option>
          <option value="draining">Draining</option>
          <option value="maintenance">Maintenance</option>
          <option value="offline">Offline</option>
        </select>
      </label>
      <label className="text-[10px] font-medium text-slate-600">
        Capacity
        <input
          name="capacity"
          type="number"
          min="1"
          max="100000"
          defaultValue={node?.capacity ?? 100}
          required
          className={`${field} mt-1`}
        />
      </label>
      <label className="text-[10px] font-medium text-slate-600">
        Maintenance note
        <input
          name="maintenance_note"
          defaultValue={node?.maintenance_note ?? ""}
          maxLength={1000}
          className={`${field} mt-1`}
        />
      </label>
      <label className="text-[10px] font-medium text-slate-600">
        WireGuard listen port
        <input
          name="listen_port"
          type="number"
          min="1"
          max="65535"
          defaultValue={node?.listen_port ?? 51820}
          className={`${field} mt-1`}
        />
      </label>
      <label className="text-[10px] font-medium text-slate-600">
        Server public key
        <input
          name="server_public_key"
          defaultValue={node?.server_public_key ?? ""}
          maxLength={64}
          placeholder="32-byte base64 public key"
          className={`${field} mt-1`}
        />
      </label>
      <label className="text-[10px] font-medium text-slate-600">
        Interface name
        <input
          name="interface_name"
          defaultValue={node?.interface_name ?? "wg0"}
          maxLength={15}
          className={`${field} mt-1`}
        />
      </label>
      <label className="text-[10px] font-medium text-slate-600">
        Tunnel CIDR
        <input
          name="tunnel_cidr"
          defaultValue={node?.tunnel_cidr ?? ""}
          placeholder="10.80.10.0/24"
          maxLength={64}
          className={`${field} mt-1`}
        />
      </label>
      <label className="text-[10px] font-medium text-slate-600">
        DNS servers
        <input
          name="dns_servers"
          defaultValue={node?.dns_servers ?? "1.1.1.1"}
          maxLength={500}
          className={`${field} mt-1`}
        />
      </label>
      <label className="text-[10px] font-medium text-slate-600">
        Allowed routes
        <input
          name="allowed_routes"
          defaultValue={node?.allowed_routes ?? "0.0.0.0/0"}
          maxLength={500}
          className={`${field} mt-1`}
        />
      </label>
      <label className="text-[10px] font-medium text-slate-600">
        Persistent keepalive
        <input
          name="persistent_keepalive"
          type="number"
          min="0"
          max="3600"
          defaultValue={node?.persistent_keepalive ?? 25}
          className={`${field} mt-1`}
        />
      </label>
      <label className="text-[10px] font-medium text-slate-600">
        Node agent URL
        <input
          name="agent_url"
          defaultValue={node?.agent_url ?? ""}
          maxLength={500}
          placeholder="https://node.example/agent"
          className={`${field} mt-1`}
        />
      </label>
      <label className="text-[10px] font-medium text-slate-600">
        Credential reference
        <input
          name="credential_ref"
          type="password"
          autoComplete="off"
          maxLength={255}
          placeholder="Secret manager reference (optional)"
          className={`${field} mt-1`}
        />
      </label>
    </>
  );
}
