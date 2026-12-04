package httpserver_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/yama6a/gokit/v2/httpserver"
)

func TestClientIP(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		header     string
		remoteAddr string
		want       string
	}{
		{name: "cloudflare header", header: "203.0.113.7", remoteAddr: "10.0.0.1:5000", want: "203.0.113.7"},
		{name: "cloudflare IPv6", header: "2001:db8::1", remoteAddr: "10.0.0.1:5000", want: "2001:db8::1"},
		{name: "invalid header falls back", header: "not-an-ip", remoteAddr: "10.0.0.1:5000", want: "10.0.0.1"},
		{name: "no header", remoteAddr: "10.0.0.1:5000", want: "10.0.0.1"},
		{name: "remote addr without port", remoteAddr: "10.0.0.1", want: "10.0.0.1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := newRequest(t, http.MethodGet, "/x")
			req.RemoteAddr = tt.remoteAddr
			if tt.header != "" {
				req.Header.Set("Cf-Connecting-Ip", tt.header)
			}

			require.Equal(t, tt.want, httpserver.ClientIP(req))
		})
	}
}
