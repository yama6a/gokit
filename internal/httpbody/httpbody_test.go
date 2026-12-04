package httpbody

import (
	"bytes"
	"io"
	"net/http"
	"testing"
)

type closeCounter struct {
	io.Reader
	closed int
}

func (c *closeCounter) Close() error {
	c.closed++
	return nil
}

func TestPeek(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		size     int
		wantPeek int
	}{
		{name: "empty", size: 0, wantPeek: 0},
		{name: "small", size: 100, wantPeek: 100},
		{name: "at limit", size: peekLimit, wantPeek: peekLimit},
		{name: "over limit", size: peekLimit + 10, wantPeek: peekLimit},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			body := bytes.Repeat([]byte("x"), tt.size)
			cc := &closeCounter{Reader: bytes.NewReader(body)}
			resp := &http.Response{Body: cc}

			if got := Peek(resp); len(got) != tt.wantPeek {
				t.Errorf("Peek returned %d bytes, want %d", len(got), tt.wantPeek)
			}
			rest, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(rest, body) {
				t.Errorf("body after Peek has %d bytes, want %d", len(rest), len(body))
			}
			if err := resp.Body.Close(); err != nil {
				t.Fatal(err)
			}
			if cc.closed != 1 {
				t.Errorf("original body closed %d times, want 1", cc.closed)
			}
		})
	}
}
