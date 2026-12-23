package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addWireGuardProvisioning(ctx context.Context) error {
	if err := schema.Alter(ctx, "vpn_nodes", func(table *schema.Blueprint) {
		table.Integer("listen_port").Default(51820)
		table.String("server_public_key").Nullable()
		table.String("interface_name").Default("wg0")
		table.String("tunnel_cidr").Nullable()
		table.String("dns_servers").Default("1.1.1.1")
		table.String("allowed_routes").Default("0.0.0.0/0")
		table.Integer("persistent_keepalive").Default(25)
		table.String("agent_url").Nullable()
		table.String("credential_ref").Nullable()
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "access_keys", func(table *schema.Blueprint) {
		table.Timestamp("provisioned_at").Nullable()
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "vpn_peers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("access_key_id").References("access_keys").CascadeOnDelete()
		table.ForeignID("node_id").References("vpn_nodes").RestrictOnDelete()
		table.String("client_public_key").Nullable()
		table.String("assigned_tunnel_ip").Nullable()
		table.String("status").Default("reserved")
		table.Timestamp("activated_at").Nullable()
		table.Timestamp("removed_at").Nullable()
		table.Timestamps()
		table.Unique("access_key_id")
		table.Unique("node_id", "client_public_key")
		table.Unique("node_id", "assigned_tunnel_ip")
		table.Index("node_id", "status")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "provisioning_commands", func(table *schema.Blueprint) {
		table.ID()
		table.String("command_id").Unique()
		table.String("idempotency_key").Unique()
		table.ForeignID("access_key_id").References("access_keys").CascadeOnDelete()
		table.ForeignID("vpn_peer_id").References("vpn_peers").CascadeOnDelete()
		table.ForeignID("node_id").References("vpn_nodes").RestrictOnDelete()
		table.String("type")
		table.String("state").Default("pending")
		table.Integer("attempt_count").Default(0)
		table.String("last_error_code").Nullable()
		table.Text("last_error").Nullable()
		table.Timestamp("expires_at")
		table.Timestamp("dispatched_at").Nullable()
		table.Timestamp("completed_at").Nullable()
		table.Timestamps()
		table.Index("access_key_id", "state")
		table.Index("node_id", "state")
		table.Index("state", "updated_at")
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "provisioning_attempts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("provisioning_command_id").References("provisioning_commands").CascadeOnDelete()
		table.Integer("attempt_number")
		table.String("outcome")
		table.Integer("http_status").Nullable()
		table.String("error_code").Nullable()
		table.Text("error_message").Nullable()
		table.Timestamp("created_at")
		table.Index("provisioning_command_id", "created_at")
	})
}
