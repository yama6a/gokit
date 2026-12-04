// Package httpclient sends a request and reads a bounded answer.
package httpclient

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// ErrTooLarge means a 2xx answer held more bytes than the limit.
var ErrTooLarge = errors.New("httpclient: answer larger than the limit")

// StatusError is an answer with a status outside 2xx. Body holds at most the limit of Send, cut without an error.
type StatusError struct {
	Status int
	Header http.Header
	Body   []byte
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("status %d: %s", e.Status, bytes.TrimSpace(e.Body))
}

// Send sends req and returns the body of a 2xx answer. An answer over limit bytes returns ErrTooLarge. Any other
// status returns a *StatusError. A transport error comes back as hc.Do returns it, so the caller keeps the net.Error.
func Send(hc *http.Client, req *http.Request, limit int64) ([]byte, error) {
	resp, err := hc.Do(req) //nolint:gosec // the caller builds the request
	if err != nil {
		return nil, err //nolint:wrapcheck // the caller names the service and keeps the net.Error
	}
	defer func() { _ = resp.Body.Close() }()

	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, &StatusError{Status: resp.StatusCode, Header: resp.Header, Body: b[:min(int64(len(b)), limit)]}
	}
	if int64(len(b)) > limit {
		return nil, ErrTooLarge
	}
	return b, nil
}
