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
| `zapx` | zap logger with JSON on stdout. Cores that redact secret fields, and `WithSink` to add a store such as a database table to an existing logger. |
| `httpserver` | Root mux with `/healthz`, `/readyz` and `/metrics`, request middleware, bearer auth, RFC 9457 problems with an optional code, server timeouts with defaults, graceful shutdown. |
| `secretbox` | AES-256-GCM seal and open with a base64 32-byte key. |
| `googleid` | Verifies a Google ID token: signature, issuer, audience, expiry and a verified email. |
| `flagenv` | Fills a `flag.FlagSet` from environment variables, then from the command line. The usage of each flag names its variable. `List` is a comma-separated flag value. |
| `promreg` | Prometheus registry with the Go, process and build-info collectors. |
| `jobmetrics` | Run count, duration and last-success time of a background job, labelled by `task`. Tasks of one namespace share the vectors. |

- No package holds global state. Every constructor takes its dependencies, including the logger.
- `openai`, `gemini` and `anthropic` do not retry. Give them an `*http.Client` whose transport is `retryhttp`.

## Config and metrics

```go
fs := flag.NewFlagSet("alerts-api", flag.ContinueOnError)
fs.StringVar(&c.DatabaseURL, "database-url", "", "Postgres URL")
fs.TextVar(&c.LogLevel, "log-level", zapcore.InfoLevel, "debug, info, warn or error")
fs.Var((*flagenv.List)(&c.AllowedEmails), "allowed-emails", "comma-separated emails")

env := flagenv.Env{
	Prefix: "ALERTS_", // --log-level reads ALERTS_LOG_LEVEL
	Rename: map[string]string{"database-url": "DATABASE_URL"},
	Lookup: os.LookupEnv,
}
if err := env.Parse(fs, os.Args[1:]); err != nil {
	return err // a bad log level stops the start
}

reg := promreg.New()
poll := jobmetrics.New(reg, "alerts", "grafana_poll")
start := time.Now()
err := pollOnce(ctx)
poll.Observe(start, err)
```

The `jobmetrics` label is `task`. Prometheus renames an app label `job` to `exported_job`.

## Releases

Every merge to `main` tags a release. A `release:major` or `release:minor` label on the PR picks the bump, patch otherwise.

- One major release holds a whole batch of breaking changes, so each consumer changes its imports once per batch.
- Prepare the consumer PRs before the major merges. Each consumer then moves as soon as the tag exists.
- A major bump also changes the module path. `v3` needs `module github.com/yama6a/gokit/v3` in `go.mod` and new import paths, or `go get` rejects the tag.
