// Package pglock holds Postgres session advisory locks, so one process at a time migrates a
// database or runs a worker loop.
package pglock

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"
)

const unlockTimeout = 5 * time.Second

// Lock is a session advisory lock on a connection of its own.
type Lock struct {
	conn   *sql.Conn
	key    int64
	logger *zap.Logger
}

// Acquire waits until this session holds the advisory lock key, or ctx ends. It holds a connection of its own.
func Acquire(ctx context.Context, db *sql.DB, key int64, logger *zap.Logger) (*Lock, error) {
	l, _, err := acquire(ctx, db, key, logger.With(zap.Int64("key", key)))
	return l, err
}

// acquire reports reached when Postgres answered on the new connection, so that Run can tell
// an outage from a failure after Postgres answered.
func acquire(ctx context.Context, db *sql.DB, key int64, logger *zap.Logger) (l *Lock, reached bool, err error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("open lock connection: %w", err)
	}
	if err := conn.PingContext(ctx); err != nil {
		_ = conn.Close()
		return nil, false, fmt.Errorf("open lock connection: %w", err)
	}

	logger.Info("waiting for advisory lock")
	if _, err := conn.ExecContext(ctx, `SELECT pg_advisory_lock($1)`, key); err != nil {
		_ = conn.Close()
		return nil, true, fmt.Errorf("take advisory lock: %w", err)
	}
	logger.Info("holding advisory lock")
	return &Lock{conn: conn, key: key, logger: logger}, true, nil
}

// Release unlocks within 5 s and returns the connection.
func (l *Lock) Release() {
	// conn.Close returns the session to the pool, so the lock must be released by hand. A
	// connection that broke is already gone, and Postgres released its lock.
	ctx, cancel := context.WithTimeout(context.Background(), unlockTimeout)
	defer cancel()
	_, err := l.conn.ExecContext(ctx, `SELECT pg_advisory_unlock($1)`, l.key)
	if err != nil && !errors.Is(err, sql.ErrConnDone) {
		l.logger.Warn("release advisory lock", zap.Error(err))
	}
	_ = l.conn.Close()
}
