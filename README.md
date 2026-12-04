# gokit

Shared Go packages for yama6a services.

```bash
go get github.com/yama6a/gokit/v2@latest
```

| Package | What it does |
|---|---|
| `retryhttp` | `http.RoundTripper` that retries by a policy the caller puts on the request context. Jittered backoff or fixed delays. Honors `Retry-After`. |
| `openai` | OpenAI client on `net/http`: Responses API for text, image input and strict JSON schema output, Images API for generate and edit, usage and cost per call. |
| `gemini` | Gemini client on `net/http`: Interactions API for images with inline references, `store` off, usage and cost per call. |
| `anthropic` | Claude client on `net/http`: Messages API for text with JSON schema output and inline image input, usage and cost per call. |
| `pgretry` | `*sql.DB` on the pgx driver that retries a failed dial for up to 15 s, for example while a CloudNativePG switchover has no primary. Never retries once a statement may have reached the server. |
| `pglock` | Postgres session advisory lock. `Acquire` and `Release` for one-off work such as migrations. `Run` keeps a function running while this process holds the lock, so one replica at a time runs a worker loop. |
| `zapx` | zap logger with JSON on stdout. Cores that redact secret fields, and `WithSink` to add a store such as a database table to an existing logger. |
| `httpserver` | Root mux with `/healthz`, `/readyz` and `/metrics`, request middleware, bearer auth, RFC 9457 problems with an optional code, server timeouts with defaults, graceful shutdown. |
| `secretbox` | AES-256-GCM seal and open with a base64 32-byte key. |
| `googleid` | Verifies a Google ID token: signature, issuer, audience, expiry and a verified email. |

- No package holds global state. Every constructor takes its dependencies, including the logger.
- `openai`, `gemini` and `anthropic` do not retry. Give them an `*http.Client` whose transport is `retryhttp`.

## pglock

```go
l, err := pglock.Acquire(ctx, db, migrationLockKey, logger)
if err != nil {
	return err
}
defer l.Release()
```

```go
pglock.Run(ctx, db, workerLockKey, logger, func(ctx context.Context) error {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		poll(ctx)
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
})
```

- `Run` pings the lock connection every 5 s. When a ping fails, Postgres may already have given the lock to another process, so `Run` cancels the function's context.
- `Run` then queues for the lock again, with a wait from 1 s doubling to 10 s. It logs at WARN, and at ERROR once the outage passes 1 minute. A CloudNativePG switchover takes about 10 s.
- When the function returns before `ctx` ends, `Run` releases the lock, logs the error and queues again after 1 s.
- Each lock holds one connection of the pool. Size `SetMaxOpenConns` for it.

## Releases

Every merge to `main` tags a release. A `release:major` or `release:minor` label on the PR picks the bump, patch otherwise.

- One major release holds a whole batch of breaking changes, so each consumer changes its imports once per batch.
- Prepare the consumer PRs before the major merges. Each consumer then moves as soon as the tag exists.
- A major bump also changes the module path. `v3` needs `module github.com/yama6a/gokit/v3` in `go.mod` and new import paths, or `go get` rejects the tag.
