package clientip_test

import (
	"net/netip"
	"testing"

	"app/support/clientip"
)

func mustProxies(t *testing.T, cidrs ...string) []netip.Prefix {
	t.Helper()

	prefixes, err := clientip.ParseTrustedProxies(cidrs)
	if err != nil {
		t.Fatalf("ParseTrustedProxies(%v) error = %v", cidrs, err)
	}

	return prefixes
}

// TestResolveClientIP picks the address the audit trail records for each shape
// a request arrives in: a direct client, a client whose headers were forged,
// and a client behind the Docker bridge gateway.
func TestResolveClientIP(t *testing.T) {
	gateway := mustProxies(t, "172.18.0.1/32")

	cases := []struct {
		name          string
		remoteAddr    string
		xRealIP       string
		xForwardedFor string
		trusted       []netip.Prefix
		want          string
	}{
		{
			name:       "no headers uses the peer",
			remoteAddr: "192.168.102.15:51234",
			want:       "192.168.102.15",
		},
		{
			name:          "untrusted peer cannot spoof with X-Forwarded-For",
			remoteAddr:    "192.168.102.15:51234",
			xForwardedFor: "8.8.8.8",
			want:          "192.168.102.15",
		},
		{
			name:          "untrusted peer cannot spoof with X-Real-IP",
			remoteAddr:    "192.168.102.15:51234",
			xRealIP:       "8.8.8.8",
			xForwardedFor: "8.8.8.8",
			want:          "192.168.102.15",
		},
		{
			name:          "trusted peer reads the chain right to left",
			remoteAddr:    "172.18.0.1:40000",
			xForwardedFor: "8.8.8.8, 192.168.102.15, 172.18.0.1",
			trusted:       gateway,
			want:          "192.168.102.15",
		},
		{
			name:          "trusted peer ignores a spoofed leftmost hop",
			remoteAddr:    "172.18.0.1:40000",
			xForwardedFor: "8.8.8.8, 192.168.102.15",
			trusted:       gateway,
			want:          "192.168.102.15",
		},
		{
			name:       "trusted peer with an empty chain keeps the peer",
			remoteAddr: "172.18.0.1:40000",
			trusted:    gateway,
			want:       "172.18.0.1",
		},
		{
			name:       "IPv4-mapped peer is unmapped",
			remoteAddr: "[::ffff:192.168.102.15]:51234",
			want:       "192.168.102.15",
		},
		{
			name:          "IPv4-mapped hop is unmapped",
			remoteAddr:    "172.18.0.1:40000",
			xForwardedFor: "::ffff:192.168.102.15, 172.18.0.1",
			trusted:       gateway,
			want:          "192.168.102.15",
		},
		{
			name:          "invalid chain falls back to X-Real-IP",
			remoteAddr:    "172.18.0.1:40000",
			xRealIP:       "203.0.113.5",
			xForwardedFor: "not-an-address",
			trusted:       gateway,
			want:          "203.0.113.5",
		},
		{
			name:          "invalid rightmost hop is not read further left",
			remoteAddr:    "172.18.0.1:40000",
			xRealIP:       "203.0.113.5",
			xForwardedFor: "8.8.8.8, 172.18.0.1:40000, rubbish",
			trusted:       gateway,
			want:          "203.0.113.5",
		},
		{
			name:       "X-Real-IP alone is the fallback",
			remoteAddr: "172.18.0.1:40000",
			xRealIP:    "203.0.113.5",
			trusted:    gateway,
			want:       "203.0.113.5",
		},
		{
			name:          "chain of trusted hops only falls back",
			remoteAddr:    "172.18.0.1:40000",
			xRealIP:       "203.0.113.5",
			xForwardedFor: "172.18.0.1, 172.18.0.1",
			trusted:       gateway,
			want:          "203.0.113.5",
		},
		{
			name:          "malformed and blank headers do not panic",
			remoteAddr:    "172.18.0.1:40000",
			xRealIP:       "   ",
			xForwardedFor: " , ,",
			trusted:       gateway,
			want:          "172.18.0.1",
		},
		{
			name:          "zoned peer yields no address",
			remoteAddr:    "fe80::1%eth0",
			xForwardedFor: "8.8.8.8",
			trusted:       gateway,
			want:          "",
		},
		{
			name:       "unreadable peer yields no address",
			remoteAddr: "",
			trusted:    gateway,
			want:       "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := clientip.ResolveClientIP(tc.remoteAddr, tc.xRealIP, tc.xForwardedFor, tc.trusted); got != tc.want {
				t.Fatalf("ResolveClientIP(%q, %q, %q) = %q, want %q", tc.remoteAddr, tc.xRealIP, tc.xForwardedFor, got, tc.want)
			}
		})
	}
}

// TestParseTrustedProxies keeps the trust list to real proxy addresses: a
// wildcard would let every client pick the IP it is logged under.
func TestParseTrustedProxies(t *testing.T) {
	prefixes, err := clientip.ParseTrustedProxies([]string{" 127.0.0.1/32 ", "172.18.0.1", ""})
	if err != nil {
		t.Fatalf("ParseTrustedProxies error = %v", err)
	}
	if len(prefixes) != 2 {
		t.Fatalf("expected 2 prefixes, got %d (%v)", len(prefixes), prefixes)
	}
	if !prefixes[1].Contains(netip.MustParseAddr("172.18.0.1")) || prefixes[1].Bits() != 32 {
		t.Fatalf("bare address should become a /32, got %v", prefixes[1])
	}

	invalid := []string{"0.0.0.0/0", "::/0", "::ffff:0.0.0.0/96", "*", "not-an-address", "172.18.0.1/64"}
	for _, cidr := range invalid {
		if got, err := clientip.ParseTrustedProxies([]string{cidr}); err == nil {
			t.Fatalf("ParseTrustedProxies(%q) = %v, want an error", cidr, got)
		}
	}

	if empty, err := clientip.ParseTrustedProxies(nil); err != nil || len(empty) != 0 {
		t.Fatalf("ParseTrustedProxies(nil) = %v, %v; want no proxies", empty, err)
	}
}
