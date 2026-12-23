package provisioning

import (
	"context"
	"encoding/binary"
	"fmt"
	"net/netip"
	"strings"

	"app/models"
	"go.laravel.com/model"
)

var ErrTunnelPoolUnavailable = fmt.Errorf("tunnel address pool is unavailable")

// AllocateTunnelIP chooses the first unused client host address in the node's
// tunnel CIDR. Callers hold a lock on the node row so allocations for one node
// serialize; the database unique constraint remains the final guard.
func AllocateTunnelIP(ctx context.Context, node *models.VPNNode) (string, error) {
	if node == nil || node.TunnelCIDR == nil || strings.TrimSpace(*node.TunnelCIDR) == "" {
		return "", fmt.Errorf("%w: node has no tunnel CIDR", ErrTunnelPoolUnavailable)
	}
	prefix, err := netip.ParsePrefix(strings.TrimSpace(*node.TunnelCIDR))
	if err != nil || !prefix.Addr().Is4() {
		return "", fmt.Errorf("%w: invalid tunnel CIDR", ErrTunnelPoolUnavailable)
	}
	prefix = prefix.Masked()
	bits := prefix.Bits()
	if bits > 30 {
		return "", fmt.Errorf("%w: tunnel CIDR is too small", ErrTunnelPoolUnavailable)
	}
	peers, err := model.Query[models.VPNPeer]().
		WhereEq("node_id", node.ID).
		WhereNotNull("assigned_tunnel_ip").
		Get(ctx)
	if err != nil {
		return "", err
	}
	used := make(map[string]bool, len(peers))
	for _, peer := range peers {
		if peer.AssignedTunnelIP == nil {
			continue
		}
		value := strings.TrimSpace(*peer.AssignedTunnelIP)
		if addr, err := netip.ParseAddr(value); err == nil {
			used[addr.String()] = true
			continue
		}
		if addrPort, err := netip.ParseAddrPort(value); err == nil {
			used[addrPort.Addr().String()] = true
			continue
		}
		if candidate, err := netip.ParsePrefix(value); err == nil {
			used[candidate.Addr().String()] = true
		}
	}
	base := binary.BigEndian.Uint32(prefix.Addr().AsSlice())
	hostCount := uint32(1) << (32 - bits)
	// Reserve the network address (.0) and the server interface address (.1);
	// client peers start at .2 and stop before the broadcast address.
	for offset := uint32(2); offset < hostCount-1; offset++ {
		raw := make([]byte, 4)
		binary.BigEndian.PutUint32(raw, base+offset)
		addr := netip.AddrFrom4([4]byte{raw[0], raw[1], raw[2], raw[3]})
		ip := addr.String()
		if !used[ip] {
			return ip, nil
		}
	}
	return "", ErrTunnelPoolUnavailable
}

// TunnelAddress formats a stored tunnel IP as the /32 client address used in
// WireGuard configuration metadata.
func TunnelAddress(ip string) string {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return ""
	}
	if strings.Contains(ip, "/") {
		return ip
	}
	return ip + "/32"
}
