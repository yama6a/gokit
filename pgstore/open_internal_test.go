package pgstore

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"
	"testing/synctest"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

// unreachableConnector fails its first failures connects, as Postgres does while a switchover leaves no primary.
type unreachableConnector struct{ failures int }

func (c *unreachableConnector) Connect(context.Context) (driver.Conn, error) {
	if c.failures > 0 {
		c.failures--
		return nil, errors.New("dial tcp: connect: no route to host")
	}
	return stubConn{}, nil
}

func (c *unreachableConnector) Driver() driver.Driver { return nil }

type stubConn struct{}

func (stubConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not supported") }
func (stubConn) Close() error                        { return nil }
func (stubConn) Begin() (driver.Tx, error)           { return nil, errors.New("not supported") }

func TestPingUntilUp_RetriesForThirtySeconds(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		failures  int
		wantErr   bool
		wantWarns int
	}{
		{name: "reachable", failures: 0, wantErr: false, wantWarns: 0},
		{name: "back after 7 s", failures: 3, wantErr: false, wantWarns: 3},
		// Attempts at 0, 1, 3, 7, 15 and 25 s fail, and the next one would start after 30 s.
		{name: "down past the window", failures: 100, wantErr: true, wantWarns: 6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				db := sql.OpenDB(&unreachableConnector{failures: tt.failures})
				defer func() { _ = db.Close() }()
				core, logs := observer.New(zapcore.WarnLevel)

				err := pingUntilUp(t.Context(), db, zap.New(core))
				if tt.wantErr {
					require.Error(t, err)
				} else {
					require.NoError(t, err)
				}
				require.Equal(t, tt.wantWarns, logs.Len())
			})
		})
	}
}
