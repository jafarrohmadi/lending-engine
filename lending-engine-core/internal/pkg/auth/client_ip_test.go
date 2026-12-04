package auth

import (
	"net/http/httptest"
	"testing"
)

func TestClientIP(t *testing.T) {
	tests := []struct {
		name   string
		remote string
		header string
		cidrs  string
		want   string
	}{
		{"direct public client cannot choose its address", "203.0.113.9:5555", "1.2.3.4", "", "203.0.113.9"},
		{"proxy on the private network is believed", "172.18.0.5:4000", "198.51.100.7", "", "198.51.100.7"},
		{"loopback proxy is believed", "127.0.0.1:4000", "198.51.100.7", "", "198.51.100.7"},
		{"trusted proxy without the header falls back to its own address", "10.0.0.2:4000", "", "", "10.0.0.2"},
		{"public proxy listed in TRUSTED_PROXY_CIDRS is believed", "203.0.113.9:5555", "198.51.100.7", "203.0.113.0/24", "198.51.100.7"},
		{"public peer outside the list is not", "198.51.100.200:5555", "1.2.3.4", "203.0.113.0/24", "198.51.100.200"},
		{"remote without a port", "203.0.113.9", "1.2.3.4", "", "203.0.113.9"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("TRUSTED_PROXY_CIDRS", tt.cidrs)
			req := httptest.NewRequest("POST", "/api/v1/auth/login", nil)
			req.RemoteAddr = tt.remote
			if tt.header != "" {
				req.Header.Set("X-Real-IP", tt.header)
			}
			if got := clientIP(req); got != tt.want {
				t.Fatalf("clientIP = %q, want %q", got, tt.want)
			}
		})
	}
}
