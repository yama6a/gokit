package httpserver

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// WriteJSON writes v as application/json with status. It encodes v in full
// before it writes, so a value that fails to encode never sends a cut-off answer.
// On an encode failure it writes a 500 problem instead and returns the error.
func WriteJSON(w http.ResponseWriter, status int, v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		WriteProblem(w, Problem{Status: http.StatusInternalServerError})

		return fmt.Errorf("encode response: %w", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)

	return nil
}
