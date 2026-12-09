// Package ratelimit counts requests in Redis fixed windows and reports the state in the
// RateLimit-Policy and RateLimit headers of draft-ietf-httpapi-ratelimit-headers.
//
// A Rule names a counter, a subject such as a client IP and one or more windows. A window
// starts on a multiple of its length, so a minute window resets at the start of each minute.
// The Limiter fails open: when Redis errs or does not answer within Timeout, it lets the
// request through. Middleware wraps a handler and answers 429 with a problem document.
package ratelimit
