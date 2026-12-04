// Package safeurl keeps server-side requests to customer-supplied URLs (webhooks) from reaching
// internal services. A webhook URL such as http://postgres:5432, http://169.254.169.254/ or
// http://localhost:8080/ would make this server call its own network on the caller's behalf.
package safeurl

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"syscall"
	"time"
)

// ErrUnsafeURL is returned for a URL that must not be called.
var ErrUnsafeURL = errors.New("lending-engine-core: unsafe URL")

// AllowPrivateEnv turns the private-address check off, for local development against a receiver on
// localhost. It must not be set in production.
const AllowPrivateEnv = "WEBHOOK_ALLOW_PRIVATE_TARGETS"

func allowPrivate() bool {
	return strings.EqualFold(os.Getenv(AllowPrivateEnv), "true") && !strings.EqualFold(os.Getenv("APP_ENV"), "production")
}

var blockedNetworks = mustCIDRs(
	"0.0.0.0/8",     // "this" network
	"100.64.0.0/10", // carrier-grade NAT
	"192.0.0.0/24",  // IETF protocol assignments
	"198.18.0.0/15", // benchmarking
	"240.0.0.0/4",   // reserved
	"64:ff9b::/96",  // NAT64
	"2001:db8::/32", // documentation
)

func mustCIDRs(cidrs ...string) []*net.IPNet {
	out := make([]*net.IPNet, 0, len(cidrs))
	for _, c := range cidrs {
		_, n, err := net.ParseCIDR(c)
		if err != nil {
			panic(err)
		}
		out = append(out, n)
	}
	return out
}

// IsBlockedIP reports whether a server must not connect to ip: loopback, private (RFC 1918 and
// unique local), link-local (which includes the 169.254.169.254 cloud metadata address),
// unspecified, multicast, and a few reserved ranges.
func IsBlockedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if v4 := ip.To4(); v4 != nil {
		ip = v4
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return true
	}
	for _, n := range blockedNetworks {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

// Resolver looks up the addresses of a host. net.DefaultResolver satisfies it.
type Resolver interface {
	LookupIPAddr(ctx context.Context, host string) ([]net.IPAddr, error)
}

// ValidateWebhookURL checks a URL at registration time: http or https, a host, no embedded
// credentials, and every address the host resolves to must be public.
func ValidateWebhookURL(ctx context.Context, raw string) error {
	return validate(ctx, raw, net.DefaultResolver)
}

func validate(ctx context.Context, raw string, resolver Resolver) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return fmt.Errorf("%w: cannot parse %q", ErrUnsafeURL, raw)
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return fmt.Errorf("%w: scheme must be http or https", ErrUnsafeURL)
	}
	if u.User != nil {
		return fmt.Errorf("%w: credentials in the URL are not allowed", ErrUnsafeURL)
	}
	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("%w: missing host", ErrUnsafeURL)
	}
	if allowPrivate() {
		return nil
	}
	if ip := net.ParseIP(host); ip != nil {
		if IsBlockedIP(ip) {
			return fmt.Errorf("%w: %s is not a public address", ErrUnsafeURL, host)
		}
		return nil
	}
	addrs, err := resolver.LookupIPAddr(ctx, host)
	if err != nil || len(addrs) == 0 {
		return fmt.Errorf("%w: cannot resolve %q", ErrUnsafeURL, host)
	}
	for _, a := range addrs {
		if IsBlockedIP(a.IP) {
			return fmt.Errorf("%w: %s resolves to %s, which is not a public address", ErrUnsafeURL, host, a.IP)
		}
	}
	return nil
}

// NewHTTPClient returns a client for calling webhooks. The address is checked at the moment of
// connecting, on the address actually dialled, so a name that resolved to a public address at
// registration cannot later be pointed at an internal one (DNS rebinding). Redirects are not
// followed, since a public URL could redirect to an internal one.
func NewHTTPClient(timeout time.Duration) *http.Client {
	dialer := &net.Dialer{
		Timeout: 5 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			if allowPrivate() {
				return nil
			}
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return fmt.Errorf("%w: bad address %q", ErrUnsafeURL, address)
			}
			if IsBlockedIP(net.ParseIP(host)) {
				return fmt.Errorf("%w: refusing to connect to %s", ErrUnsafeURL, host)
			}
			return nil
		},
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: &http.Transport{DialContext: dialer.DialContext, Proxy: nil, TLSHandshakeTimeout: 5 * time.Second},
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}
