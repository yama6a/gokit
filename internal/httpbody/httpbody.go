// Package httpbody reads the start of a response body without taking it from the next reader.
package httpbody

import (
	"bytes"
	"io"
	"net/http"
)

const peekLimit = 64 << 10

// Peek returns at most 64 KiB of resp.Body and puts them back, so the next reader still gets the whole body.
// A read error comes back to that next reader.
func Peek(resp *http.Response) []byte {
	b, _ := io.ReadAll(io.LimitReader(resp.Body, peekLimit))
	resp.Body = readCloser{Reader: io.MultiReader(bytes.NewReader(b), resp.Body), Closer: resp.Body}
	return b
}

type readCloser struct {
	io.Reader
	io.Closer
}
