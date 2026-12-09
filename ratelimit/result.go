package ratelimit

import (
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"
)

// Policy is the state of one window of one rule after the current request.
type Policy struct {
	Rule    string
	Window  string
	Quota   int
	Seconds int
	Count   int
	Reset   time.Duration
	ResetAt time.Time
}

// Name is the policy name in the RateLimit-Policy and RateLimit headers, for example "ip-minute".
func (p Policy) Name() string { return p.Rule + "-" + p.Window }

// Remaining is the number of requests left in the window, never below zero.
func (p Policy) Remaining() int { return max(0, p.Quota-p.Count) }

// Exceeded reports whether the window counted more requests than its quota.
func (p Policy) Exceeded() bool { return p.Count > p.Quota }

// ResetSeconds rounds up, so a client that waits that long finds the window reset.
func (p Policy) ResetSeconds() int { return int(math.Ceil(p.Reset.Seconds())) }

// Result holds the policies one Allow call counted against. It is empty when the limiter
// failed open.
type Result struct {
	Policies []Policy
}

// Merge returns the policies of both results.
func (r Result) Merge(other Result) Result {
	return Result{Policies: append(append([]Policy(nil), r.Policies...), other.Policies...)}
}

// Blocking returns the exceeded policy that resets last, which decides the response.
func (r Result) Blocking() (Policy, bool) {
	var blocking Policy
	found := false
	for _, p := range r.Policies {
		if p.Exceeded() && (!found || p.Reset > blocking.Reset) {
			blocking, found = p, true
		}
	}
	return blocking, found
}

// tightest returns the policy with the fewest remaining requests. On a tie the one that resets
// later wins, since the client waits longer for it.
func (r Result) tightest() Policy {
	if b, ok := r.Blocking(); ok {
		return b
	}
	tightest := r.Policies[0]
	for _, p := range r.Policies[1:] {
		if p.Remaining() < tightest.Remaining() ||
			(p.Remaining() == tightest.Remaining() && p.Reset > tightest.Reset) {
			tightest = p
		}
	}
	return tightest
}

// SetHeaders writes the RateLimit-Policy and RateLimit fields of
// draft-ietf-httpapi-ratelimit-headers. It writes nothing for an empty result.
func (r Result) SetHeaders(h http.Header) {
	if len(r.Policies) == 0 {
		return
	}
	items := make([]string, len(r.Policies))
	for i, p := range r.Policies {
		items[i] = fmt.Sprintf("%q;q=%d;w=%d", p.Name(), p.Quota, p.Seconds)
	}
	h.Set("Ratelimit-Policy", strings.Join(items, ", "))

	t := r.tightest()
	h.Set("Ratelimit", fmt.Sprintf("%q;r=%d;t=%d", t.Name(), t.Remaining(), t.ResetSeconds()))
}
