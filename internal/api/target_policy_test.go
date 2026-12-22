package api

import (
	"context"
	"errors"
	"net"
	"testing"
)

type fixedResolver struct {
	addresses []net.IPAddr
	err       error
}

func (resolver fixedResolver) LookupIPAddr(context.Context, string) ([]net.IPAddr, error) {
	return resolver.addresses, resolver.err
}

func TestEndpointTargetPolicyAllowsPublicIMAPAndRejectsInternalTargets(t *testing.T) {
	policy := newEndpointTargetPolicy([]int{143, 993})
	for _, target := range []struct {
		host string
		port int
	}{
		{host: "8.8.8.8", port: 993},
		{host: "2606:4700:4700::1111", port: 143},
	} {
		if err := policy.validate(context.Background(), target.host, target.port); err != nil {
			t.Errorf("public target %s:%d rejected: %v", target.host, target.port, err)
		}
	}

	for _, target := range []struct {
		host string
		port int
	}{
		{host: "127.0.0.1", port: 993},
		{host: "10.0.0.1", port: 993},
		{host: "100.64.0.1", port: 993},
		{host: "169.254.169.254", port: 993},
		{host: "192.0.2.1", port: 993},
		{host: "8.8.8.8", port: 22},
		{host: "::1", port: 993},
		{host: "fd00::1", port: 993},
		{host: "2001:db8::1", port: 993},
	} {
		if err := policy.validate(context.Background(), target.host, target.port); err == nil {
			t.Errorf("internal/reserved target %s:%d was accepted", target.host, target.port)
		}
	}
}

func TestEndpointTargetPolicyRejectsHostnameIfAnyAddressIsPrivate(t *testing.T) {
	policy := newEndpointTargetPolicy([]int{993})
	policy.resolver = fixedResolver{addresses: []net.IPAddr{
		{IP: net.ParseIP("8.8.8.8")},
		{IP: net.ParseIP("10.0.0.2")},
	}}
	if err := policy.validate(context.Background(), "imap.example", 993); err == nil {
		t.Fatal("hostname with a private DNS answer was accepted")
	}
}

// These checks cover the policy decision only. All addresses are literals or
// come from a fake resolver, so nothing is looked up or connected to.
func TestEndpointTargetPolicyRejectsSpecialPurposeRanges(t *testing.T) {
	policy := newEndpointTargetPolicy([]int{993})
	for _, target := range []struct{ name, host string }{
		{"this network", "0.0.0.1"},
		{"this network upper bound", "0.255.255.255"},
		{"6to4 relay anycast", "192.88.99.1"},
		{"IPv4-mapped loopback", "::ffff:127.0.0.1"},
		{"IPv4-mapped this network", "::ffff:0.0.0.1"},
		{"IPv4-compatible loopback", "::127.0.0.1"},
		{"NAT64 loopback", "64:ff9b::7f00:1"},
		{"NAT64 cloud metadata", "64:ff9b::a9fe:a9fe"},
		{"local-use NAT64", "64:ff9b:1::1"},
		{"6to4 loopback", "2002:7f00:1::1"},
		{"6to4 private network", "2002:a00:1::1"},
		{"Teredo", "2001::1"},
		{"benchmarking", "2001:2::1"},
		{"protocol assignments upper bound", "2001:1ff:ffff::1"},
		{"documentation", "3fff::1"},
		{"discard only", "100::1"},
		{"segment routing", "5f00::1"},
		{"documentation with zone", "2001:db8::1%eth0"},
		{"NAT64 loopback with zone", "64:ff9b::7f00:1%eth0"},
		{"public address with zone", "2606:4700:4700::1111%eth0"},
	} {
		t.Run(target.name, func(t *testing.T) {
			for _, host := range []string{target.host, "[" + target.host + "]"} {
				if err := policy.validate(context.Background(), host, 993); !errors.Is(err, errPublicTargetDenied) {
					t.Errorf("literal %s: error = %v, want errPublicTargetDenied", host, err)
				}
			}
			address, err := net.ResolveIPAddr("ip", target.host)
			if err != nil {
				t.Fatal(err)
			}
			// A public answer in the same response must not hide the denied one.
			resolved := policy
			resolved.resolver = fixedResolver{addresses: []net.IPAddr{{IP: net.ParseIP("8.8.8.8")}, *address}}
			if err := resolved.validate(context.Background(), "imap.example", 993); !errors.Is(err, errPublicTargetDenied) {
				t.Errorf("DNS answer %s: error = %v, want errPublicTargetDenied", target.host, err)
			}
		})
	}
}

func TestEndpointTargetPolicyKeepsPublicNeighboursOfDeniedRanges(t *testing.T) {
	policy := newEndpointTargetPolicy([]int{993})
	for _, host := range []string{
		"1.0.0.1", "192.88.98.1", "192.88.100.1", "::ffff:8.8.8.8",
		"2001:200::1", "2001:4860:4860::8888", "2003::1", "2a00:1450:4001::1", "2606:4700:4700::1111",
	} {
		if err := policy.validate(context.Background(), host, 993); err != nil {
			t.Errorf("public literal %s rejected: %v", host, err)
		}
		resolved := policy
		resolved.resolver = fixedResolver{addresses: []net.IPAddr{{IP: net.ParseIP(host)}}}
		if err := resolved.validate(context.Background(), "imap.example", 993); err != nil {
			t.Errorf("public DNS answer %s rejected: %v", host, err)
		}
	}
}
