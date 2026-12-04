package safeurl

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type fakeResolver map[string][]string

func (f fakeResolver) LookupIPAddr(_ context.Context, host string) ([]net.IPAddr, error) {
	ips, ok := f[host]
	if !ok {
		return nil, errors.New("no such host")
	}
	var out []net.IPAddr
	for _, s := range ips {
		out = append(out, net.IPAddr{IP: net.ParseIP(s)})
	}
	return out, nil
}

func TestIsBlockedIP(t *testing.T) {
	blocked := []string{
		"127.0.0.1", "127.1.2.3", "::1", "10.0.0.5", "172.16.0.1", "172.31.255.255", "192.168.1.1",
		"169.254.169.254", "169.254.0.1", "fe80::1", "fc00::1", "fd12:3456::1", "0.0.0.0", "::",
		"100.64.0.1", "224.0.0.1", "ff02::1", "198.18.0.1", "240.0.0.1", "::ffff:127.0.0.1", "::ffff:10.0.0.1",
	}
	for _, s := range blocked {
		if !IsBlockedIP(net.ParseIP(s)) {
			t.Errorf("%s must be blocked", s)
		}
	}
	allowed := []string{"8.8.8.8", "1.1.1.1", "203.0.113.10", "93.184.216.34", "2606:4700:4700::1111", "172.32.0.1", "11.0.0.1"}
	for _, s := range allowed {
		if IsBlockedIP(net.ParseIP(s)) {
			t.Errorf("%s must be allowed", s)
		}
	}
	if !IsBlockedIP(nil) {
		t.Error("an unparseable address must be blocked")
	}
}

func TestValidateWebhookURL(t *testing.T) {
	t.Setenv(AllowPrivateEnv, "")
	t.Setenv("APP_ENV", "production")
	resolver := fakeResolver{
		"hooks.example.com": {"203.0.113.10"},
		"internal.example":  {"10.1.2.3"},
		"mixed.example":     {"203.0.113.10", "127.0.0.1"},
		"rebind.example":    {"169.254.169.254"},
	}
	tests := []struct {
		url string
		ok  bool
	}{
		{"https://hooks.example.com/webhook", true},
		{"http://hooks.example.com:8080/x", true},
		{"https://203.0.113.10/x", true},
		{"http://localhost:8080/x", false}, // resolver has no entry, so it cannot be resolved either
		{"http://127.0.0.1/x", false},
		{"http://[::1]/x", false},
		{"http://169.254.169.254/latest/meta-data/", false},
		{"http://10.0.0.1/x", false},
		{"http://postgres:5432/", false},
		{"https://internal.example/x", false},
		{"https://mixed.example/x", false}, // one bad address is enough
		{"https://rebind.example/x", false},
		{"ftp://hooks.example.com/x", false},
		{"file:///etc/passwd", false},
		{"gopher://hooks.example.com/", false},
		{"https://user:pass@hooks.example.com/x", false},
		{"https:///nohost", false},
		{"", false},
		{"not a url", false},
	}
	for _, tt := range tests {
		err := validate(context.Background(), tt.url, resolver)
		if tt.ok && err != nil {
			t.Errorf("%q should be accepted: %v", tt.url, err)
		}
		if !tt.ok && err == nil {
			t.Errorf("%q should be refused", tt.url)
		}
		if err != nil && !errors.Is(err, ErrUnsafeURL) {
			t.Errorf("%q: error must wrap ErrUnsafeURL, got %v", tt.url, err)
		}
	}
}

func TestAllowPrivateOnlyOutsideProduction(t *testing.T) {
	t.Setenv(AllowPrivateEnv, "true")
	t.Setenv("APP_ENV", "development")
	if err := validate(context.Background(), "http://127.0.0.1:9000/hook", fakeResolver{}); err != nil {
		t.Fatalf("explicit opt-out in development should allow it: %v", err)
	}
	t.Setenv("APP_ENV", "production")
	if err := validate(context.Background(), "http://127.0.0.1:9000/hook", fakeResolver{}); err == nil {
		t.Fatal("the opt-out must be ignored in production")
	}
}

// The check also runs when connecting, so it holds even if registration was bypassed or the name
// changed what it resolves to.
func TestHTTPClient_RefusesToConnectToPrivateAddresses(t *testing.T) {
	t.Setenv(AllowPrivateEnv, "")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	defer srv.Close() // listens on 127.0.0.1

	_, err := NewHTTPClient(2 * time.Second).Get(srv.URL)
	if err == nil {
		t.Fatal("a connection to loopback must be refused")
	}
	if !errors.Is(err, ErrUnsafeURL) {
		t.Fatalf("expected the refusal to wrap ErrUnsafeURL, got %v", err)
	}
}

func TestHTTPClient_AllowsLoopbackWhenOptedIn(t *testing.T) {
	t.Setenv(AllowPrivateEnv, "true")
	t.Setenv("APP_ENV", "development")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	defer srv.Close()

	resp, err := NewHTTPClient(2 * time.Second).Get(srv.URL)
	if err != nil {
		t.Fatalf("opt-in should allow loopback: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != 204 {
		t.Fatalf("unexpected status %d", resp.StatusCode)
	}
}

func TestHTTPClient_DoesNotFollowRedirects(t *testing.T) {
	t.Setenv(AllowPrivateEnv, "true")
	t.Setenv("APP_ENV", "development")
	hits := 0
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits++ }))
	defer target.Close()
	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusFound)
	}))
	defer redirector.Close()

	resp, err := NewHTTPClient(2 * time.Second).Get(redirector.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusFound || hits != 0 {
		t.Fatalf("redirect must not be followed: status=%d, target hits=%d", resp.StatusCode, hits)
	}
}
