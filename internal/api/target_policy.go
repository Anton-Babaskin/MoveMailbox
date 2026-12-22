package api

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strings"
)

var errPublicTargetDenied = errors.New("public mode permits only publicly routed IMAP endpoints on approved ports")

// Globally allocated IPv6 unicast space. Everything outside it is special
// purpose, including NAT64 (64:ff9b::/96) and IPv4-compatible (::/96) addresses
// whose last 32 bits can name an internal IPv4 host.
var globalIPv6Unicast = netip.MustParsePrefix("2000::/3")

var reservedPublicPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"), // 6to4 relay anycast
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001::/23"), // protocol assignments, including Teredo
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"), // 6to4 embeds an IPv4 address
	netip.MustParsePrefix("3fff::/20"),
}

type endpointTargetPolicy struct {
	ports    map[int]struct{}
	resolver interface {
		LookupIPAddr(context.Context, string) ([]net.IPAddr, error)
	}
}

func newEndpointTargetPolicy(ports []int) endpointTargetPolicy {
	allowed := make(map[int]struct{}, len(ports))
	for _, port := range ports {
		allowed[port] = struct{}{}
	}
	return endpointTargetPolicy{ports: allowed, resolver: net.DefaultResolver}
}

func (policy endpointTargetPolicy) validate(ctx context.Context, host string, port int) error {
	if _, ok := policy.ports[port]; !ok {
		return errPublicTargetDenied
	}
	host = strings.Trim(strings.TrimSpace(host), "[]")
	if address, err := netip.ParseAddr(host); err == nil {
		if !publiclyRoutable(address) {
			return errPublicTargetDenied
		}
		return nil
	}
	addresses, err := policy.resolver.LookupIPAddr(ctx, host)
	if err != nil || len(addresses) == 0 {
		return errPublicTargetDenied
	}
	for _, resolved := range addresses {
		address, ok := netip.AddrFromSlice(resolved.IP)
		if !ok || resolved.Zone != "" || !publiclyRoutable(address) {
			return errPublicTargetDenied
		}
	}
	return nil
}

func publiclyRoutable(address netip.Addr) bool {
	// A zone is only meaningful for local scopes, and netip.Prefix.Contains never
	// matches a zoned address, so it would skip the reserved list below.
	if address.Zone() != "" {
		return false
	}
	address = address.Unmap()
	if address.Is6() && !globalIPv6Unicast.Contains(address) {
		return false
	}
	if !address.IsValid() || !address.IsGlobalUnicast() || address.IsPrivate() || address.IsLoopback() || address.IsLinkLocalUnicast() || address.IsUnspecified() {
		return false
	}
	for _, prefix := range reservedPublicPrefixes {
		if prefix.Contains(address) {
			return false
		}
	}
	return true
}
