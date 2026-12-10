package httpserver

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type timeouts struct {
	readHeader, read, write, idle time.Duration
}

func timeoutsOf(srv *http.Server) timeouts {
	return timeouts{srv.ReadHeaderTimeout, srv.ReadTimeout, srv.WriteTimeout, srv.IdleTimeout}
}

func TestServer_Timeouts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		opts Options
		want timeouts
	}{
		{
			name: "defaults",
			want: timeouts{readHeader: 10 * time.Second, read: 30 * time.Second, write: time.Minute, idle: 2 * time.Minute},
		},
		{
			name: "negative means no limit",
			opts: Options{ReadHeaderTimeout: -1, ReadTimeout: -1, WriteTimeout: -1, IdleTimeout: -1},
			want: timeouts{readHeader: -1, read: -1, write: -1, idle: -1},
		},
		{
			name: "all set",
			opts: Options{
				ReadHeaderTimeout: 2 * time.Second,
				ReadTimeout:       30 * time.Second,
				WriteTimeout:      time.Minute,
				IdleTimeout:       2 * time.Minute,
			},
			want: timeouts{readHeader: 2 * time.Second, read: 30 * time.Second, write: time.Minute, idle: 2 * time.Minute},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tt.want, timeoutsOf(New(tt.opts).httpServer()))
		})
	}
}

func TestNew_ShutdownTimes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		in        time.Duration
		wantDrain time.Duration
		wantDelay time.Duration
	}{
		{name: "zero", in: 0, wantDrain: 20 * time.Second, wantDelay: 5 * time.Second},
		{name: "set", in: 3 * time.Second, wantDrain: 3 * time.Second, wantDelay: 3 * time.Second},
		{name: "negative", in: -1, wantDrain: -1, wantDelay: -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			opts := New(Options{DrainTimeout: tt.in, ShutdownDelay: tt.in}).opts
			require.Equal(t, tt.wantDrain, opts.DrainTimeout)
			require.Equal(t, tt.wantDelay, opts.ShutdownDelay)
		})
	}
}
