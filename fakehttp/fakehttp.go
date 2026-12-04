// Package fakehttp is a recording fake HTTP server for tests. Production code must not import it.
package fakehttp

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
)

// Request is one request the server received.
type Request struct {
	Method   string
	Host     string
	Path     string // decoded, so /a%2Fb is /a/b
	RawPath  string // escaped as the client sent it, so /a%2Fb stays /a%2Fb
	RawQuery string
	Header   http.Header
	Body     []byte
}

func (r Request) clone() Request {
	r.Header = r.Header.Clone()
	r.Body = slices.Clone(r.Body)
	return r
}

// Reply is a canned response. A zero Status means 200.
type Reply struct {
	Status int
	Header http.Header
	Body   string
}

func (r Reply) write(w http.ResponseWriter) {
	for k, v := range r.Header {
		w.Header()[k] = slices.Clone(v)
	}
	if r.Status == 0 {
		r.Status = http.StatusOK
	}
	w.WriteHeader(r.Status)
	_, _ = io.WriteString(w, r.Body)
}

// Server records every request and passes it to a handler.
type Server struct {
	URL string

	srv      *httptest.Server
	mu       sync.Mutex
	requests []Request
	failures map[string][]Reply
}

// New starts a server that serves h and closes it when tb finishes.
func New(tb testing.TB, h http.Handler) *Server {
	tb.Helper()
	s := &Server{failures: map[string][]Reply{}}
	s.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(body))
		s.mu.Lock()
		s.requests = append(s.requests, Request{r.Method, r.Host, r.URL.Path, r.URL.EscapedPath(), r.URL.RawQuery, r.Header.Clone(), body})
		key := r.Method + " " + r.URL.Path
		var fail *Reply
		if q := s.failures[key]; len(q) > 0 {
			fail, s.failures[key] = &q[0], q[1:]
		}
		s.mu.Unlock()
		if fail != nil {
			fail.write(w)
			return
		}
		h.ServeHTTP(w, r)
	}))
	s.URL = s.srv.URL
	tb.Cleanup(s.srv.Close)
	return s
}

// Client returns a client with its own transport, so tests share no connection pool.
func (s *Server) Client() *http.Client {
	return s.srv.Client()
}

// Requests returns a copy of every request received so far, oldest first.
func (s *Server) Requests() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Request, len(s.requests))
	for i, r := range s.requests {
		out[i] = r.clone()
	}
	return out
}

// Find returns the requests that match method and path.
func (s *Server) Find(method, path string) []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Request
	for _, r := range s.requests {
		if r.Method == method && r.Path == path {
			out = append(out, r.clone())
		}
	}
	return out
}

// FailNext answers the next request for method and path with r and skips the handler.
// Calls queue up in order.
func (s *Server) FailNext(method, path string, r Reply) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := method + " " + path
	s.failures[key] = append(s.failures[key], r)
}

// Routes is a handler that serves canned replies by method and path.
type Routes struct {
	mu      sync.Mutex
	replies map[string]*route
}

type route struct {
	replies []Reply
	next    int
}

// On sets the replies for method and path. Each call gets the next reply and the last one repeats.
// An unknown route answers 404.
func (r *Routes) On(method, path string, replies ...Reply) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.replies == nil {
		r.replies = map[string]*route{}
	}
	r.replies[method+" "+path] = &route{replies: replies}
}

func (r *Routes) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mu.Lock()
	rt := r.replies[req.Method+" "+req.URL.Path]
	var reply Reply
	if rt != nil && len(rt.replies) > 0 {
		reply = rt.replies[min(rt.next, len(rt.replies)-1)]
		rt.next++
	}
	r.mu.Unlock()
	if rt == nil || len(rt.replies) == 0 {
		http.NotFound(w, req)
		return
	}
	reply.write(w)
}
