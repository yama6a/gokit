package crawlhttp

import (
	"net/http"
	"sync"
	"time"
)

// hostGate delays each request so that two requests to one host start at least interval apart. It sits below
// the retrying transport, so retries and redirects wait their turn too.
type hostGate struct {
	next     http.RoundTripper
	interval time.Duration
	mu       sync.Mutex
	free     map[string]time.Time // host to the first moment a new request may start
}

func (g *hostGate) RoundTrip(req *http.Request) (*http.Response, error) {
	g.mu.Lock()
	start := time.Now()
	if free := g.free[req.URL.Host]; free.After(start) {
		start = free
	}
	g.free[req.URL.Host] = start.Add(g.interval)
	g.mu.Unlock()

	if wait := time.Until(start); wait > 0 {
		timer := time.NewTimer(wait)
		defer timer.Stop()
		select {
		case <-req.Context().Done():
			return nil, req.Context().Err() //nolint:wrapcheck // a RoundTripper returns the context error as is
		case <-timer.C:
		}
	}
	return g.next.RoundTrip(req) //nolint:wrapcheck // a RoundTripper must return the transport error as is
}
