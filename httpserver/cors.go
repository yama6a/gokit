package httpserver

import (
	"net/http"

	"github.com/go-chi/cors"
)

// CORS adds the CORS headers that opts allow and answers a preflight with 204.
// The preflight ends there, so later middleware such as auth never sees it.
// CORS ignores opts.OptionsPassthrough.
func CORS(opts cors.Options) func(http.Handler) http.Handler {
	// go-chi/cors ends a preflight with 200 and has no setting for 204. Passthrough
	// hands the preflight to the handler below, which ends it instead.
	opts.OptionsPassthrough = true
	c := cors.New(opts)

	return func(next http.Handler) http.Handler {
		return c.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if isPreflight(r) {
				w.WriteHeader(http.StatusNoContent)

				return
			}

			next.ServeHTTP(w, r)
		}))
	}
}

func isPreflight(r *http.Request) bool {
	_, hasOrigin := r.Header["Origin"]

	return r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" && hasOrigin
}
