package ratelimit

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// Timeout is how long one attempt waits for Redis. The limiter tries twice before it gives up.
const Timeout = 50 * time.Millisecond

const (
	errorLogInterval  = time.Minute
	redisKeyNamespace = "ratelimit"
	warmTimeout       = 2 * time.Second
)

// Window allows Quota requests in each clock-aligned period of Length. Name appears in the
// policy name of the headers, for example "minute".
type Window struct {
	Name   string
	Length time.Duration
	Quota  int
}

// Minute is a window of Quota requests per clock minute.
func Minute(quota int) Window { return Window{Name: "minute", Length: time.Minute, Quota: quota} }

// Hour is a window of Quota requests per clock hour.
func Hour(quota int) Window { return Window{Name: "hour", Length: time.Hour, Quota: quota} }

// Rule counts requests of one subject against Windows. Name tells rules apart in the Redis
// keys and in the header policy names, for example "ip". Subject is what the rule counts
// per, for example a client IP or a user ID.
type Rule struct {
	Name    string
	Subject string
	Windows []Window
}

// incrScript increments each counter and returns the new counts. A request over a limit still
// counts, so a client that keeps sending does not shorten its wait.
const incrScript = `
local counts = {}
for i, key in ipairs(KEYS) do
	counts[i] = redis.call('INCR', key)
	redis.call('EXPIREAT', key, ARGV[i])
end
return counts
`

// Config holds what a Limiter needs. Namespace keeps the counters of one API apart from those
// of another API on the same Redis. Errors counts the requests let through because Redis
// failed. Timeout defaults to the Timeout constant and Now to time.Now.
type Config struct {
	Client    redis.Scripter
	Namespace string
	Errors    prometheus.Counter
	Logger    *zap.Logger
	Timeout   time.Duration
	Now       func() time.Time
}

// Limiter keeps one counter per rule window in Redis.
type Limiter struct {
	cfg      Config
	script   *redis.Script
	lastWarn atomic.Int64
}

// NewClient returns a Redis client for redisURL that gives up when the caller's context ends.
// It opens its first connection before it returns and never closes an idle one. A new
// connection needs a DNS lookup, a dial and a handshake, which can take longer than Timeout.
// A failed first connection is only logged, because the limiter works without Redis.
func NewClient(ctx context.Context, redisURL string, logger *zap.Logger) (*redis.Client, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("parse redis url: %w", err)
	}
	opts.ContextTimeoutEnabled = true
	opts.MaxRetries = -1
	opts.ConnMaxIdleTime = -1
	client := redis.NewClient(opts)

	ctx, cancel := context.WithTimeout(ctx, warmTimeout)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		logger.Warn("redis did not answer at start", zap.Error(err))
	}
	return client, nil
}

// New returns a Limiter for cfg.
func New(cfg Config) *Limiter {
	if cfg.Timeout == 0 {
		cfg.Timeout = Timeout
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &Limiter{cfg: cfg, script: redis.NewScript(incrScript)}
}

// Allow counts a request against rules and reports the state of every window they cover.
// It fails open: when Redis errs or does not answer within the timeout, it returns an empty
// Result.
func (l *Limiter) Allow(ctx context.Context, rules ...Rule) Result {
	result, err := l.count(ctx, rules)
	if err != nil {
		l.failOpen(err)
		return Result{}
	}
	return result
}

func (l *Limiter) count(ctx context.Context, rules []Rule) (Result, error) {
	now := l.cfg.Now()
	var policies []Policy
	var keys []string
	var expireAt []any
	for _, rule := range rules {
		for _, w := range rule.Windows {
			start := now.Truncate(w.Length)
			end := start.Add(w.Length)
			policies = append(policies, Policy{
				Rule:    rule.Name,
				Window:  w.Name,
				Quota:   w.Quota,
				Seconds: int(w.Length.Seconds()),
				Reset:   end.Sub(now),
				ResetAt: end,
			})
			keys = append(keys, fmt.Sprintf("%s:%s:%s:%s:%s:%d",
				redisKeyNamespace, l.cfg.Namespace, rule.Name, rule.Subject, w.Name, start.Unix()))
			expireAt = append(expireAt, end.Unix())
		}
	}
	if len(keys) == 0 {
		return Result{}, nil
	}

	counts, err := l.runScript(ctx, keys, expireAt)
	if err != nil && ctx.Err() == nil {
		// A retry after a lost reply can count the request twice. That costs a client at
		// most one request of its quota, less than a request that is not counted at all.
		counts, err = l.runScript(ctx, keys, expireAt)
	}
	if err != nil {
		return Result{}, err
	}
	if len(counts) != len(policies) {
		return Result{}, fmt.Errorf("rate limit counters: got %d counts for %d counters", len(counts), len(policies))
	}

	for i := range policies {
		policies[i].Count = int(counts[i])
	}
	return Result{Policies: policies}, nil
}

func (l *Limiter) runScript(ctx context.Context, keys []string, expireAt []any) ([]int64, error) {
	ctx, cancel := context.WithTimeout(ctx, l.cfg.Timeout)
	defer cancel()
	counts, err := l.script.Run(ctx, l.cfg.Client, keys, expireAt...).Int64Slice()
	if err != nil {
		return nil, fmt.Errorf("rate limit counters: %w", err)
	}
	return counts, nil
}

func (l *Limiter) failOpen(err error) {
	l.cfg.Errors.Inc()
	now := l.cfg.Now().UnixNano()
	last := l.lastWarn.Load()
	if now-last < errorLogInterval.Nanoseconds() || !l.lastWarn.CompareAndSwap(last, now) {
		return
	}
	l.cfg.Logger.Warn("rate limiter failed, letting requests through", zap.Error(err))
}
