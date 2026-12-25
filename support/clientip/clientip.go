// Package clientip resolves the visitor's IP address behind a reverse proxy
// without believing headers a client can forge.
package clientip

import (
	"fmt"
	"net/netip"
	"strings"
	"sync/atomic"

	"go.laravel.com/web"
)

// trusted holds the proxies configured at startup. Empty means no proxy is
// trusted, so forwarded headers are ignored and the peer address is used.
var trusted atomic.Pointer[[]netip.Prefix]

// SetTrusted installs the proxies whose X-Forwarded-For and X-Real-IP headers
// the application believes. Call it once at startup with the result of
// [ParseTrustedProxies].
func SetTrusted(prefixes []netip.Prefix) {
	trusted.Store(&prefixes)
}

// ParseTrustedProxies turns TRUSTED_PROXIES entries into the prefixes a peer
// address is checked against. An entry is a CIDR network or a bare proxy
// address, so 172.18.0.1 and 172.18.0.1/32 say the same thing.
//
// A network covering every address (0.0.0.0/0, ::/0, or "*") is refused:
// trusting everyone lets any client choose the IP the audit trail records by
// sending its own X-Forwarded-For. List the proxy's own address, such as the
// Docker bridge gateway 172.18.0.1/32, rather than a whole private range like
// 172.16.0.0/12 that also holds the clients behind it.
func ParseTrustedProxies(cidrs []string) ([]netip.Prefix, error) {
	prefixes := make([]netip.Prefix, 0, len(cidrs))
	for _, cidr := range cidrs {
		cidr = strings.TrimSpace(cidr)
		if cidr == "" {
			continue
		}

		prefix, err := parsePrefix(cidr)
		if err != nil {
			return nil, err
		}
		if prefix.Bits() == 0 {
			return nil, fmt.Errorf("%q trusts every address; list the proxy's own address, such as 172.18.0.1/32", cidr)
		}

		prefixes = append(prefixes, prefix)
	}

	return prefixes, nil
}

// parsePrefix reads a CIDR network, or a bare address as a single-host prefix.
func parsePrefix(text string) (netip.Prefix, error) {
	if prefix, err := netip.ParsePrefix(text); err == nil {
		if prefix.Addr().Is4In6() && prefix.Bits() >= 96 {
			return netip.PrefixFrom(prefix.Addr().Unmap(), prefix.Bits()-96).Masked(), nil
		}

		return prefix.Masked(), nil
	}
	if address, err := netip.ParseAddr(text); err == nil {
		address = address.Unmap()

		return netip.PrefixFrom(address, address.BitLen()), nil
	}

	return netip.Prefix{}, fmt.Errorf("%q isn't a CIDR network or IP address, such as 172.18.0.1/32", text)
}

// ResolveClientIP returns the visitor's address for a request. remoteAddr is
// the peer that connected, the other two are the values of X-Real-IP and
// X-Forwarded-For, and trusted lists the proxies allowed to speak for the
// client.
//
// A peer missing from trusted is answered with its own address whatever the
// headers claim, so a client cannot forge the IP it is logged under. For a
// trusted peer the X-Forwarded-For chain is read right to left, because each
// proxy appends the hop it saw: the first address that is not itself a trusted
// proxy is the visitor, and anything to its left was supplied by the visitor.
// X-Real-IP is the fallback for proxies that send that header alone. Both
// families are normalised, so ::ffff:192.168.102.15 reads as 192.168.102.15.
func ResolveClientIP(remoteAddr, xRealIP, xForwardedFor string, trusted []netip.Prefix) string {
	peer, ok := parseAddr(remoteAddr)
	if !ok {
		return ""
	}
	if !isTrusted(peer, trusted) {
		return peer.String()
	}
	if client, ok := forwardedClient(xForwardedFor, trusted); ok {
		return client.String()
	}
	if client, ok := parseAddr(xRealIP); ok {
		return client.String()
	}

	return peer.String()
}

// FromRequest resolves the caller's address using the proxies installed with
// [SetTrusted]. With no configured proxy it reports [web.Request.IP], which
// Laravel already keeps to the peer address by dropping forwarded headers.
func FromRequest(r *web.Request) string {
	prefixes := configured()
	if len(prefixes) == 0 {
		return r.IP()
	}

	return ResolveClientIP(r.RemoteAddr, r.Header.Get("X-Real-IP"), r.Header.Get("X-Forwarded-For"), prefixes)
}

// configured returns the installed proxies, or nil when the application trusts
// none.
func configured() []netip.Prefix {
	if prefixes := trusted.Load(); prefixes != nil {
		return *prefixes
	}

	return nil
}

// forwardedClient walks X-Forwarded-For from the last hop back towards the
// client and returns the first address no trusted proxy wrote. An entry that is
// not an address ends the walk: the chain is malformed, so the header is
// ignored rather than read further back into what the client sent.
func forwardedClient(header string, trusted []netip.Prefix) (netip.Addr, bool) {
	hops := strings.Split(header, ",")
	for i := len(hops) - 1; i >= 0; i-- {
		hop := strings.TrimSpace(hops[i])
		if hop == "" {
			continue
		}

		address, ok := parseAddr(hop)
		if !ok {
			return netip.Addr{}, false
		}
		if !isTrusted(address, trusted) {
			return address, true
		}
	}

	return netip.Addr{}, false
}

func isTrusted(address netip.Addr, trusted []netip.Prefix) bool {
	for _, prefix := range trusted {
		if prefix.Contains(address) {
			return true
		}
	}

	return false
}

// parseAddr reads an address that may carry a port or brackets, as RemoteAddr
// does, and unmaps IPv4-mapped IPv6 so both families compare equal.
func parseAddr(text string) (netip.Addr, bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return netip.Addr{}, false
	}
	if address, err := netip.ParseAddr(text); err == nil && address.Zone() == "" {
		return address.Unmap(), true
	}
	if address, err := netip.ParseAddrPort(text); err == nil && address.Addr().Zone() == "" {
		return address.Addr().Unmap(), true
	}

	return netip.Addr{}, false
}
