package httpserver

import (
	"encoding/json"
	"net/http"
)

// Problem is an RFC 9457 problem details document.
type Problem struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail"`
	Instance string `json:"instance"`
	// Code is an RFC 9457 extension member that names the cause for a client.
	Code string `json:"code"`
}

// MarshalJSON writes an empty Detail, Instance or Code as null, so a client always gets every member.
func (p Problem) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct { //nolint:wrapcheck // strings and an int cannot fail to encode
		Type     string  `json:"type"`
		Title    string  `json:"title"`
		Status   int     `json:"status"`
		Detail   *string `json:"detail"`
		Instance *string `json:"instance"`
		Code     *string `json:"code"`
	}{p.Type, p.Title, p.Status, nullIfEmpty(p.Detail), nullIfEmpty(p.Instance), nullIfEmpty(p.Code)})
}

func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// WriteProblem writes p as application/problem+json.
// An empty Type becomes "about:blank", an empty Title becomes the status text,
// and a zero Status becomes 500.
func WriteProblem(w http.ResponseWriter, p Problem) {
	if p.Status == 0 {
		p.Status = http.StatusInternalServerError
	}

	if p.Type == "" {
		p.Type = "about:blank"
	}

	if p.Title == "" {
		p.Title = http.StatusText(p.Status)
	}

	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(p.Status)
	_ = json.NewEncoder(w).Encode(p) //nolint:errchkjson // Problem holds only strings and an int, so encoding cannot fail
}

// NotFound answers 404 "no such route". It fits chi's Router.NotFound.
func NotFound(w http.ResponseWriter, r *http.Request) {
	WriteProblem(w, Problem{Status: http.StatusNotFound, Detail: "no such route", Instance: r.URL.Path})
}

// MethodNotAllowed answers 405 "method not allowed on this route". It fits chi's Router.MethodNotAllowed.
func MethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	WriteProblem(w, Problem{Status: http.StatusMethodNotAllowed, Detail: "method not allowed on this route", Instance: r.URL.Path})
}

// BadParameter answers 400 with err as the detail. It fits the ErrorHandlerFunc of an
// oapi-codegen chi server, which reports a path or query parameter that does not bind.
func BadParameter(w http.ResponseWriter, r *http.Request, err error) {
	WriteProblem(w, Problem{Status: http.StatusBadRequest, Detail: err.Error(), Instance: r.URL.Path})
}
