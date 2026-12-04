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
| `httpserver` | Root mux with `/healthz`, `/readyz` and `/metrics`, request middleware with panic recovery, bearer auth, CORS, RFC 9457 problems with an optional code, JSON answers, server timeouts with defaults, graceful shutdown. |
| `secretbox` | AES-256-GCM seal and open with a base64 32-byte key. |
| `googleid` | Verifies a Google ID token: signature, issuer, audience, expiry and a verified email. |

- No package holds global state. Every constructor takes its dependencies, including the logger.
- `openai`, `gemini` and `anthropic` do not retry. Give them an `*http.Client` whose transport is `retryhttp`.

## httpserver

```go
r := chi.NewRouter()
r.Use(httpserver.Middleware(logger)...)
r.Use(httpserver.CORS(cors.Options{AllowedOrigins: origins}))
r.Use(auth)
r.NotFound(httpserver.NotFound)
r.MethodNotAllowed(httpserver.MethodNotAllowed)
api := gen.HandlerWithOptions(h, gen.ChiServerOptions{BaseRouter: r, ErrorHandlerFunc: httpserver.BadParameter})

srv := httpserver.New(httpserver.Options{Addr: ":8080", API: api, Logger: logger})
err := srv.Run(ctx)
```

| Helper | What it does |
|---|---|
| `Middleware` | Request ID, one INFO log line per request, panic recovery. A panic logs at ERROR with its stack and request ID, and answers a 500 problem. |
| `CORS` | `github.com/go-chi/cors` with the given options. It answers a preflight with 204 before later middleware, because a preflight carries no credentials. |
| `NotFound`, `MethodNotAllowed`, `BadParameter` | 404, 405 and 400 problems for the chi router and the oapi-codegen parameter binder. |
| `WriteProblem` | RFC 9457 `application/problem+json` answer. |
| `WriteJSON` | Encodes the whole value before it writes. An encode failure answers a 500 problem, never a cut-off 200. |
| `BearerAuth`, `BearerToken` | Bearer token check, and the token of an `Authorization: Bearer` header. |
| `ClientIP` | `Cf-Connecting-Ip`, else the peer address. Use it only behind Cloudflare, because any client can set that header. |

## Releases

Every merge to `main` tags a release. A `release:major` or `release:minor` label on the PR picks the bump, patch otherwise.

- One major release holds a whole batch of breaking changes, so each consumer changes its imports once per batch.
- Prepare the consumer PRs before the major merges. Each consumer then moves as soon as the tag exists.
- A major bump also changes the module path. `v3` needs `module github.com/yama6a/gokit/v3` in `go.mod` and new import paths, or `go get` rejects the tag.
