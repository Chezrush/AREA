package egress

import (
	"net/netip"
	"slices"
)

// globalIPv6 is the only IPv6 block of the public Internet. Everything outside
// it is refused, which covers the forms that carry an IPv4 address (::a.b.c.d,
// NAT64) without listing them.
var globalIPv6 = netip.MustParsePrefix("2000::/3")

// reserved lists the blocks of the IANA special-purpose registries that the
// predicates of netip let through.
var reserved = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),       // "this network"
	netip.MustParsePrefix("100.64.0.0/10"),   // carrier-grade NAT, VPN overlays
	netip.MustParsePrefix("192.0.0.0/24"),    // protocol assignments
	netip.MustParsePrefix("192.0.2.0/24"),    // documentation
	netip.MustParsePrefix("192.88.99.0/24"),  // 6to4 relays
	netip.MustParsePrefix("198.18.0.0/15"),   // benchmarking
	netip.MustParsePrefix("198.51.100.0/24"), // documentation
	netip.MustParsePrefix("203.0.113.0/24"),  // documentation
	netip.MustParsePrefix("240.0.0.0/4"),     // reserved
	netip.MustParsePrefix("2001::/23"),       // protocol assignments, Teredo
	netip.MustParsePrefix("2001:db8::/32"),   // documentation
	netip.MustParsePrefix("2002::/16"),       // 6to4, which carries an IPv4 address
	netip.MustParsePrefix("3fff::/20"),       // documentation
}

// public tells whether ip belongs to the public Internet. An IPv4-mapped IPv6
// address is judged as the IPv4 address it connects to.
func public(ip netip.Addr) bool {
	ip = ip.Unmap()
	// IsGlobalUnicast rejects the unspecified, loopback, link-local, multicast
	// and broadcast addresses, but accepts the private ones.
	if !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	if ip.Is6() && !globalIPv6.Contains(ip) {
		return false
	}
	return !slices.ContainsFunc(reserved, func(block netip.Prefix) bool { return block.Contains(ip) })
}
