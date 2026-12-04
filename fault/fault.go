// Package fault names the classes of failure that an HTTP API answers with a status other than 500. A package
// sentinel wraps one, so the API picks the status without knowing the package.
package fault

import (
	"errors"
	"fmt"
	"net/http"
)

var (
	// ErrMalformed marks a request the server cannot parse. Status answers 400.
	ErrMalformed = errors.New("malformed")
	// ErrUnauthenticated marks a caller that is not signed in or sent a wrong credential. Status answers 401.
	ErrUnauthenticated = errors.New("unauthenticated")
	// ErrForbidden marks a request the caller may not make. Status answers 403.
	ErrForbidden = errors.New("forbidden")
	// ErrNotFound marks a request for a thing that does not exist. Status answers 404.
	ErrNotFound = errors.New("not found")
	// ErrConflict marks a change that the current state does not allow. Status answers 409.
	ErrConflict = errors.New("conflict")
	// ErrTooLarge marks a body over its size limit. Status answers 413.
	ErrTooLarge = errors.New("too large")
	// ErrInvalid marks a request whose values break a rule. Status answers 422.
	ErrInvalid = errors.New("invalid")
	// ErrRateLimited marks a caller that sent too many requests. Status answers 429.
	ErrRateLimited = errors.New("rate limited")
	// ErrUnavailable marks a feature that the process has turned off or that is busy. Status answers 503.
	ErrUnavailable = errors.New("unavailable")
)

// New returns an error that errors.Is matches to class. Its Error is "pkg: text" for the log, and Detail
// gives text alone to the client. Class may be any error, also one this package does not declare.
func New(class error, pkg, text string) error {
	return &sentinel{class: class, pkg: pkg, text: errors.New(text)}
}

// Newf is New with a text built from format and args. An operand of a %w verb stays in the chain, so errors.As
// still finds a cause such as *http.MaxBytesError.
func Newf(class error, pkg, format string, args ...any) error {
	return &sentinel{class: class, pkg: pkg, text: fmt.Errorf(format, args...)}
}

// Detail returns the text of the first error in the chain of err that New or Newf built, and "" when the chain
// holds none. Show a client only this text.
func Detail(err error) string {
	if s, ok := errors.AsType[*sentinel](err); ok {
		return s.text.Error()
	}

	return ""
}

// Status returns the HTTP status for the class in the chain of err. A *http.MaxBytesError is 413, also when it
// sits under ErrMalformed. An error of no class is 500.
//
//nolint:cyclop // one case per class
func Status(err error) int {
	_, maxBytes := errors.AsType[*http.MaxBytesError](err)

	switch {
	case maxBytes, errors.Is(err, ErrTooLarge):
		return http.StatusRequestEntityTooLarge
	case errors.Is(err, ErrMalformed):
		return http.StatusBadRequest
	case errors.Is(err, ErrUnauthenticated):
		return http.StatusUnauthorized
	case errors.Is(err, ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, ErrInvalid):
		return http.StatusUnprocessableEntity
	case errors.Is(err, ErrRateLimited):
		return http.StatusTooManyRequests
	case errors.Is(err, ErrConflict):
		return http.StatusConflict
	case errors.Is(err, ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrUnavailable):
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

type sentinel struct {
	class error
	pkg   string
	text  error
}

func (s *sentinel) Error() string {
	return s.pkg + ": " + s.text.Error()
}

func (s *sentinel) Unwrap() []error { return []error{s.class, s.text} }
