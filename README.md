# gokit

Shared Go packages for yama6a services.

```bash
go get github.com/yama6a/gokit/v2@latest
```

| Package | What it does |
|---|---|
| `retryhttp` | `http.RoundTripper` that retries by a policy the caller puts on the request context. Jittered backoff or fixed delays. Honors `Retry-After`. `WithDefaultPolicy` sets a policy for requests that carry none. `ParseRetryAfter` reads the header. |
| `openai` | OpenAI client on `net/http`: Responses API for text, image input and strict JSON schema output, Images API for generate and edit, usage and cost per call. |
| `gemini` | Gemini client on `net/http`: Interactions API for images with inline references, `store` off, usage and cost per call. |
| `anthropic` | Claude client on `net/http`: Messages API for text with JSON schema output and inline image input, usage and cost per call. |
| `pgretry` | `*sql.DB` on the pgx driver that retries a failed dial for up to 15 s, for example while a CloudNativePG switchover has no primary. Never retries once a statement may have reached the server. |
| `zapx` | zap logger with JSON on stdout. Cores that redact secret fields, and `WithSink` to add a store such as a database table to an existing logger. |
| `httpserver` | Root mux with `/healthz`, `/readyz` and `/metrics`, request middleware, bearer auth, RFC 9457 problems with an optional code, server timeouts with defaults, graceful shutdown. |
| `httpclient` | `Send` runs a request and returns the body of a 2xx answer. An answer over the limit returns `ErrTooLarge`. Another status returns a `*StatusError` with status, headers and body. |
| `turnstile` | Verifies a Cloudflare Turnstile token. Checks the host and the allowed actions when set, bounds the answer, and tells a rejected token (`ErrFailed`) from an unreachable Cloudflare (`ErrUnavailable`). |
| `secretbox` | AES-256-GCM seal and open with a base64 32-byte key. |
| `googleid` | Verifies a Google ID token: signature, issuer, audience, expiry and a verified email. |

- No package holds global state. Every constructor takes its dependencies, including the logger.
- `openai`, `gemini` and `anthropic` do not retry. Give them an `*http.Client` whose transport is `retryhttp`.

```go
b, err := httpclient.Send(hc, req, 1<<20) // ErrTooLarge over 1 MiB, *StatusError outside 2xx

v := turnstile.New(hc, turnstile.VerifyURL, secret, "www.example.com", "contact", "signup")
err = v.Verify(ctx, token, remoteIP) // errors.Is ErrFailed: reject, ErrUnavailable: try later
```

## LLM clients

`openai`, `gemini` and `anthropic` share one shape. Each provider package has its own `RetryOn`. Put it in the retry policy of the client for that provider:

```go
hc := &http.Client{Transport: retryhttp.New(nil, retryhttp.WithDefaultPolicy(retryhttp.Policy{
	Attempts: 3, Base: time.Second, Max: 30 * time.Second,
	RetryOn: openai.RetryOn,
}))}
c := openai.NewClient(openai.DefaultBaseURL, apiKey, hc, prices, logger)
resp, err := c.Respond(ctx, openai.Request{Model: "gpt-5-mini", Input: "Hello"})
```

- **Quota rule.** An exhausted quota fails the same way until the provider resets it or someone pays. `APIError.QuotaExhausted` reports it, `Retryable` is false for it, and `RetryOn` does not retry it. `retryhttp.DefaultRetryOn` sees only the status and retries every 429.

  | Package | Exhausted quota |
  |---|---|
  | `openai` | 429 with code `insufficient_quota`, `project_spend_limit_exceeded`, `organization_spend_limit_exceeded`, `organization_usage_limit_exceeded` or `credit_balance_exhausted`, or type `insufficient_quota` |
  | `gemini` | 429 with code `quota_exceeded`, or 402 for a used-up Prepay credit balance |
  | `anthropic` | 429 with `error.details.error_code` `enforced_spend_limit_reached` or `contract_spend_limit_reached`, 402 with `linked_organization_spend_limit_reached` |

- **`ParseAPIError`** turns the status and body of a non-200 answer into an `*APIError`, for callers that send their own requests to the same API.
- **`ErrIncomplete`** comes with the result, so the caller can record usage and cost. In `openai` and `anthropic`, `Response.Text` holds the partial answer.
- **`openai.StrictObject`** builds a strict JSON schema object: every property required, no other property allowed.

## Releases

Every merge to `main` tags a release. A `release:major` or `release:minor` label on the PR picks the bump, patch otherwise.

- One major release holds a whole batch of breaking changes, so each consumer changes its imports once per batch.
- Prepare the consumer PRs before the major merges. Each consumer then moves as soon as the tag exists.
- A major bump also changes the module path. `v3` needs `module github.com/yama6a/gokit/v3` in `go.mod` and new import paths, or `go get` rejects the tag.
