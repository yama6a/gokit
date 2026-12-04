package httpserver

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"

	"github.com/yama6a/gokit/v2/fault"
)

// DecodeJSON decodes the body of r into v. The body must hold one JSON value with no field that v lacks.
// Every error wraps fault.ErrMalformed. A body over an http.MaxBytesReader limit keeps its
// *http.MaxBytesError in the chain, so fault.Status answers 413 for it.
func DecodeJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(v); err != nil {
		return fault.Newf(fault.ErrMalformed, "httpserver", "decode body: %w", err)
	}

	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return fault.New(fault.ErrMalformed, "httpserver", "body holds more than one JSON value")
	}

	return nil
}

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
