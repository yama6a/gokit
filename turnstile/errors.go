package turnstile

import "errors"

var (
	// ErrNotConfigured means the verifier has no secret key.
	ErrNotConfigured = errors.New("turnstile: secret key not set")
	// ErrFailed means Cloudflare rejected the token.
	ErrFailed = errors.New("turnstile: verification failed")
	// ErrUnavailable means the check did not finish: a network error, a status outside 2xx, an answer over 64 KiB or an answer that is not JSON.
	ErrUnavailable = errors.New("turnstile: the check is unavailable")
)
