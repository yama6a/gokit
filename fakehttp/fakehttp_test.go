package fakehttp

import (
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func do(t *testing.T, s *Server, method, path string) (int, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, s.URL+path, http.NoBody)
	require.NoError(t, err)
	resp, err := s.Client().Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp.StatusCode, string(b)
}

func TestRoutes(t *testing.T) {
	t.Parallel()
	routes := &Routes{}
	routes.On("GET", "/a", Reply{Status: 503, Body: "down"}, Reply{Body: "up", Header: http.Header{"X-K": {"v"}}})
	routes.On("POST", "/b", Reply{})
	routes.On("GET", "/empty")
	s := New(t, routes)

	tests := []struct {
		method, path string
		status       int
		body         string
	}{
		{"GET", "/a", 503, "down"},
		{"GET", "/a", 200, "up"},
		{"GET", "/a", 200, "up"},
		{"POST", "/b", 200, ""},
		{"GET", "/b", 404, "404 page not found\n"},
		{"GET", "/empty", 404, "404 page not found\n"},
	}
	for _, tt := range tests {
		status, body := do(t, s, tt.method, tt.path)
		require.Equal(t, tt.status, status)
		require.Equal(t, tt.body, body)
	}
}

func TestServerRecords(t *testing.T) {
	t.Parallel()
	s := New(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		_, _ = w.Write(b)
	}))

	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, s.URL+"/x?q=1", strings.NewReader("hello"))
	require.NoError(t, err)
	req.Header.Set("X-Test", "1")
	resp, err := s.Client().Do(req)
	require.NoError(t, err)
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	require.Equal(t, "hello", string(b))
	do(t, s, "GET", "/y")

	got := s.Requests()
	require.Len(t, got, 2)
	require.Equal(t, "POST", got[0].Method)
	require.Equal(t, "/x", got[0].Path)
	require.Equal(t, "/x", got[0].RawPath)
	require.Equal(t, "q=1", got[0].RawQuery)
	require.Equal(t, "1", got[0].Header.Get("X-Test"))
	require.Equal(t, "hello", string(got[0].Body))
	require.NotEmpty(t, got[0].Host)
	require.Len(t, s.Find("GET", "/y"), 1)
	require.Empty(t, s.Find("GET", "/x"))

	got[0].Header.Set("X-Test", "changed")
	require.Equal(t, "1", s.Requests()[0].Header.Get("X-Test"))
}

func TestServerRecordsRawPath(t *testing.T) {
	t.Parallel()
	s := New(t, http.NotFoundHandler())

	do(t, s, "GET", "/a%2Fb")

	got := s.Requests()
	require.Len(t, got, 1)
	require.Equal(t, "/a/b", got[0].Path)
	require.Equal(t, "/a%2Fb", got[0].RawPath)
}

func TestServerFailNext(t *testing.T) {
	t.Parallel()
	s := New(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "ok")
	}))
	s.FailNext("GET", "/f", Reply{Status: 500, Body: "boom"})
	s.FailNext("GET", "/f", Reply{Status: 429})

	for _, want := range []int{500, 429, 200} {
		status, _ := do(t, s, "GET", "/f")
		require.Equal(t, want, status)
	}
	require.Len(t, s.Find("GET", "/f"), 3)
}

func TestServerOwnTransport(t *testing.T) {
	t.Parallel()
	s := New(t, &Routes{})
	require.NotSame(t, http.DefaultTransport, s.Client().Transport)
}

func TestServerConcurrent(t *testing.T) {
	t.Parallel()
	routes := &Routes{}
	routes.On("GET", "/c", Reply{})
	s := New(t, routes)

	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			do(t, s, "GET", "/c")
			_ = s.Requests()
			s.FailNext("GET", "/none", Reply{})
		})
	}
	wg.Wait()
	require.Len(t, s.Find("GET", "/c"), 20)
}
