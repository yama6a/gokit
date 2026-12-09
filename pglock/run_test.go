package pglock_test

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/yama6a/pgsandbox"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"github.com/yama6a/gokit/v2/pglock"
	"github.com/yama6a/gokit/v2/pgretry"
)

// Same major as the CloudNativePG clusters in offgrid-private.
const pgMajor = 19

const (
	testKey  int64 = 8253197440184024
	otherKey int64 = 8253197440184025
)

func newPostgres(t *testing.T) *sql.DB {
	t.Helper()

	db, err := pgretry.Open(pgsandbox.New(t, pgMajor).DSN, zap.NewNop())
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func tryLock(t *testing.T, db *sql.DB, key int64) bool {
	t.Helper()

	conn, err := db.Conn(t.Context())
	require.NoError(t, err)
	defer func() { _ = conn.Close() }()

	var locked bool
	require.NoError(t, conn.QueryRowContext(t.Context(), `SELECT pg_try_advisory_lock($1)`, key).Scan(&locked))
	if locked {
		_, err := conn.ExecContext(t.Context(), `SELECT pg_advisory_unlock($1)`, key)
		require.NoError(t, err)
	}
	return locked
}

// startRun runs Run on db with fn. stop cancels Run and waits for it to return.
func startRun(t *testing.T, db *sql.DB, logger *zap.Logger, fn func(ctx context.Context) error) (stop func()) {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		pglock.Run(ctx, db, testKey, logger, fn)
		close(done)
	}()

	stop = sync.OnceFunc(func() {
		cancel()
		<-done
	})
	t.Cleanup(stop)
	return stop
}

// reportCtx returns an fn that sends its context to ctxs and then works until that context ends.
func reportCtx(ctxs chan<- context.Context) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		select {
		case ctxs <- ctx:
		case <-ctx.Done():
		}
		<-ctx.Done()
		return nil
	}
}

func TestRun_HoldsLockUntilStopped(t *testing.T) {
	t.Parallel()

	db := newPostgres(t)
	ctxs := make(chan context.Context)
	stop := startRun(t, db, zap.NewNop(), reportCtx(ctxs))

	<-ctxs
	require.False(t, tryLock(t, db, testKey), "another session must not get the lock")
	require.True(t, tryLock(t, db, otherKey), "another key is independent")

	stop()
	require.True(t, tryLock(t, db, testKey), "the lock must be free after Run returns")
}

func TestRun_TwoCallsNeverOverlap(t *testing.T) {
	t.Parallel()

	db := newPostgres(t)
	var mu sync.Mutex
	inside, maxInside := 0, 0
	entered := make(chan int)
	fn := func(id int) func(ctx context.Context) error {
		return func(ctx context.Context) error {
			mu.Lock()
			inside++
			maxInside = max(maxInside, inside)
			mu.Unlock()

			entered <- id
			<-ctx.Done()

			mu.Lock()
			inside--
			mu.Unlock()
			return nil
		}
	}
	stops := []func(){
		startRun(t, db, zap.NewNop(), fn(0)),
		startRun(t, db, zap.NewNop(), fn(1)),
	}

	first := <-entered
	select {
	case id := <-entered:
		t.Fatalf("run %d entered while run %d holds the lock", id, first)
	case <-time.After(500 * time.Millisecond):
	}

	stops[first]()
	second := <-entered
	require.NotEqual(t, first, second)
	stops[second]()

	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, 1, maxInside)
}

func requireNoCall(t *testing.T, ctxs <-chan context.Context) {
	t.Helper()

	synctest.Wait()
	select {
	case <-ctxs:
		t.Fatal("called fn without the lock")
	default:
	}
}

const retryMessage = "advisory lock unavailable, retrying"

func TestRun_ReacquiresLockAfterSwitchover(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		pg := newFakePostgres()
		db := sql.OpenDB(pg)
		defer func() { _ = db.Close() }()
		core, logs := observer.New(zapcore.InfoLevel)
		ctxs := make(chan context.Context)
		stop := startRun(t, db, zap.New(core), reportCtx(ctxs))

		first := <-ctxs
		pg.stop()
		<-first.Done()

		time.Sleep(2 * time.Minute)
		requireNoCall(t, ctxs)

		pg.start()
		second := <-ctxs
		require.NoError(t, second.Err())
		require.True(t, pg.locked())

		stop()
		require.False(t, pg.locked())

		entries := logs.FilterMessage(retryMessage).All()
		require.NotEmpty(t, entries)
		require.Equal(t, zapcore.InfoLevel, entries[0].Level)
		require.Equal(t, zapcore.ErrorLevel, entries[len(entries)-1].Level)
		for _, e := range entries {
			unavailable, ok := e.ContextMap()["unavailableFor"].(time.Duration)
			require.True(t, ok)
			require.Equal(t, unavailable >= time.Minute, e.Level == zapcore.ErrorLevel, "%s after %s", e.Level, unavailable)
		}
	})
}

func TestRun_WaitsWhileAnotherProcessHoldsTheLock(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		pg := newFakePostgres()
		db := sql.OpenDB(pg)
		defer func() { _ = db.Close() }()
		core, logs := observer.New(zapcore.InfoLevel)
		ctxs := make(chan context.Context)
		stop := startRun(t, db, zap.New(core), reportCtx(ctxs))

		first := <-ctxs
		pg.stop()
		<-first.Done()
		pg.start()

		other := sql.OpenDB(pg)
		defer func() { _ = other.Close() }()
		conn, err := other.Conn(t.Context())
		require.NoError(t, err)
		defer func() { _ = conn.Close() }()
		_, err = conn.ExecContext(t.Context(), `SELECT pg_advisory_lock($1)`, testKey)
		require.NoError(t, err)

		time.Sleep(2 * time.Minute)
		requireNoCall(t, ctxs)
		require.Equal(t, 1, logs.FilterMessage(retryMessage).Len(), "waiting for the lock is no failure")

		_, err = conn.ExecContext(t.Context(), `SELECT pg_advisory_unlock($1)`, testKey)
		require.NoError(t, err)
		second := <-ctxs
		require.NoError(t, second.Err())

		stop()
	})
}

func TestRun_QueuesAgainWhenFnReturns(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		pg := newFakePostgres()
		db := sql.OpenDB(pg)
		defer func() { _ = db.Close() }()
		core, logs := observer.New(zapcore.WarnLevel)
		errRecover := errors.New("recover interrupted jobs")
		calls := make(chan context.Context)
		holder := reportCtx(calls)
		first := true
		stop := startRun(t, db, zap.New(core), func(ctx context.Context) error {
			if first {
				first = false
				return errRecover
			}
			return holder(ctx)
		})

		synctest.Wait()
		require.False(t, pg.locked(), "Run releases the lock when fn returns")
		require.Equal(t, 1, logs.Len())
		entry := logs.All()[0]
		require.Equal(t, retryMessage, entry.Message)
		require.Equal(t, zapcore.WarnLevel, entry.Level)
		require.Equal(t, time.Second, entry.ContextMap()["retryIn"])
		require.Equal(t, errRecover.Error(), entry.ContextMap()["error"])

		time.Sleep(time.Second - time.Nanosecond)
		requireNoCall(t, calls)
		time.Sleep(time.Nanosecond)
		<-calls
		require.True(t, pg.locked())

		stop()
	})
}

func TestAcquire(t *testing.T) {
	t.Parallel()

	db := newPostgres(t)
	l, err := pglock.Acquire(t.Context(), db, testKey, zap.NewNop())
	require.NoError(t, err)
	require.False(t, tryLock(t, db, testKey))

	l.Release()
	require.True(t, tryLock(t, db, testKey))
}

func TestAcquire_StopsWhenContextEnds(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		db := sql.OpenDB(newFakePostgres())
		defer func() { _ = db.Close() }()
		held, err := pglock.Acquire(t.Context(), db, testKey, zap.NewNop())
		require.NoError(t, err)
		defer held.Release()

		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()
		_, err = pglock.Acquire(ctx, db, testKey, zap.NewNop())
		require.ErrorIs(t, err, context.DeadlineExceeded)
	})
}
