package httpserver_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/yama6a/gokit/v2/fault"
	"github.com/yama6a/gokit/v2/httpserver"
)

func TestDecodeJSON(t *testing.T) {
	t.Parallel()

	type body struct {
		Name string `json:"name"`
	}

	tests := []struct {
		name       string
		body       string
		limit      int64
		want       body
		wantStatus int
	}{
		{name: "one value", body: `{"name":"a"}`, want: body{Name: "a"}},
		{name: "trailing space", body: "{\"name\":\"a\"}\n", want: body{Name: "a"}},
		{name: "unknown field", body: `{"name":"a","x":1}`, wantStatus: http.StatusBadRequest},
		{name: "two values", body: `{"name":"a"}{"name":"b"}`, wantStatus: http.StatusBadRequest},
		{name: "trailing garbage", body: `{"name":"a"} x`, wantStatus: http.StatusBadRequest},
		{name: "broken JSON", body: `{"name":`, wantStatus: http.StatusBadRequest},
		{name: "empty", body: "", wantStatus: http.StatusBadRequest},
		{name: "over limit", body: `{"name":"abcdef"}`, limit: 5, wantStatus: http.StatusRequestEntityTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(tt.body))
			if tt.limit > 0 {
				r.Body = http.MaxBytesReader(httptest.NewRecorder(), r.Body, tt.limit)
			}

			var got body
			err := httpserver.DecodeJSON(r, &got)

			if tt.wantStatus == 0 {
				require.NoError(t, err)
				require.Equal(t, tt.want, got)

				return
			}

			require.ErrorIs(t, err, fault.ErrMalformed)
			require.Equal(t, tt.wantStatus, fault.Status(err))
			require.NotEmpty(t, fault.Detail(err))
		})
	}
}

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
