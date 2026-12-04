package httpserver

import (
	"net"
	"net/http"
	"net/netip"
)

// ClientIP returns the address in the Cf-Connecting-Ip header, else the host of RemoteAddr.
// Use it only behind Cloudflare. Elsewhere any client can set Cf-Connecting-Ip to any value.
// It never reads X-Forwarded-For.
func ClientIP(r *http.Request) string {
	if addr, err := netip.ParseAddr(r.Header.Get("Cf-Connecting-Ip")); err == nil {
		return addr.String()
	}

	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}

	return r.RemoteAddr
}
