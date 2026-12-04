package pglock_test

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"sync"
)

// fakePostgres is a database/sql connector whose sessions share one advisory lock. stop and
// start play a CloudNativePG switchover without a real Postgres.
type fakePostgres struct {
	mu       sync.Mutex
	down     bool
	sessions []*fakeSession
	holder   *fakeSession
	released chan struct{} // closed and replaced on every release
}

func newFakePostgres() *fakePostgres {
	return &fakePostgres{released: make(chan struct{})}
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
	p.release()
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

func (p *fakePostgres) release() {
	p.holder = nil
	close(p.released)
	p.released = make(chan struct{})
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
		s.pg.release()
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

func (s *fakeSession) ExecContext(ctx context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	switch query {
	case `SELECT pg_advisory_lock($1)`:
		return driver.ResultNoRows, s.lock(ctx)
	case `SELECT pg_advisory_unlock($1)`:
		s.pg.mu.Lock()
		defer s.pg.mu.Unlock()
		if s.dead {
			return nil, driver.ErrBadConn
		}
		if s.pg.holder == s {
			s.pg.release()
		}
		return driver.ResultNoRows, nil
	}
	return nil, fmt.Errorf("unexpected query %q", query)
}

func (s *fakeSession) lock(ctx context.Context) error {
	for {
		s.pg.mu.Lock()
		if s.dead {
			s.pg.mu.Unlock()
			return driver.ErrBadConn
		}
		if s.pg.holder == nil || s.pg.holder == s {
			s.pg.holder = s
			s.pg.mu.Unlock()
			return nil
		}
		released := s.pg.released
		s.pg.mu.Unlock()

		select {
		case <-released:
		case <-ctx.Done():
			return fmt.Errorf("wait for advisory lock: %w", ctx.Err())
		}
	}
}
