package pglock_test

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"sync"
)

// fakePostgres is a database/sql connector whose sessions share one advisory lock. stop and
// start play a CloudNativePG switchover without a real Postgres.
type fakePostgres struct {
	mu       sync.Mutex
	down     bool
	sessions []*fakeSession
	holder   *fakeSession
}

func (p *fakePostgres) Connect(context.Context) (driver.Conn, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.down {
		return nil, errors.New("dial tcp: connect: no route to host")
	}
	s := &fakeSession{pg: p}
	p.sessions = append(p.sessions, s)
	return s, nil
}

func (p *fakePostgres) Driver() driver.Driver { return p }

func (p *fakePostgres) Open(string) (driver.Conn, error) { return p.Connect(context.Background()) }

// stop ends every session, which frees the lock, and refuses new connections.
func (p *fakePostgres) stop() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.down = true
	for _, s := range p.sessions {
		s.dead = true
	}
	p.sessions = nil
	p.holder = nil
}

func (p *fakePostgres) start() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.down = false
}

func (p *fakePostgres) locked() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.holder != nil
}

type fakeSession struct {
	pg   *fakePostgres
	dead bool // guarded by pg.mu
}

func (s *fakeSession) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not supported") }

func (s *fakeSession) Begin() (driver.Tx, error) { return nil, errors.New("not supported") }

func (s *fakeSession) Close() error {
	s.pg.mu.Lock()
	defer s.pg.mu.Unlock()
	s.dead = true
	if s.pg.holder == s {
		s.pg.holder = nil
	}
	return nil
}

func (s *fakeSession) IsValid() bool {
	s.pg.mu.Lock()
	defer s.pg.mu.Unlock()
	return !s.dead
}

func (s *fakeSession) Ping(context.Context) error {
	s.pg.mu.Lock()
	defer s.pg.mu.Unlock()
	if s.dead {
		return driver.ErrBadConn
	}
	return nil
}

func (s *fakeSession) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	if query != `SELECT pg_advisory_unlock($1)` {
		return nil, fmt.Errorf("unexpected query %q", query)
	}
	s.pg.mu.Lock()
	defer s.pg.mu.Unlock()
	if s.dead {
		return nil, driver.ErrBadConn
	}
	if s.pg.holder == s {
		s.pg.holder = nil
	}
	return driver.ResultNoRows, nil
}

func (s *fakeSession) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	if query != `SELECT pg_try_advisory_lock($1)` {
		return nil, fmt.Errorf("unexpected query %q", query)
	}
	s.pg.mu.Lock()
	defer s.pg.mu.Unlock()
	if s.dead {
		return nil, driver.ErrBadConn
	}
	locked := s.pg.holder == nil || s.pg.holder == s
	if locked {
		s.pg.holder = s
	}
	return &boolRow{v: locked}, nil
}

// boolRow is the one-column, one-row answer of pg_try_advisory_lock.
type boolRow struct {
	v    bool
	done bool
}

func (r *boolRow) Columns() []string { return []string{"pg_try_advisory_lock"} }

func (r *boolRow) Close() error { return nil }

func (r *boolRow) Next(dest []driver.Value) error {
	if r.done {
		return io.EOF
	}
	r.done = true
	dest[0] = r.v
	return nil
}
