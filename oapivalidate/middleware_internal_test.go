package oapivalidate

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestWriteProblem_ValidatorFailure(t *testing.T) {
	t.Parallel()

	core, logs := observer.New(zap.ErrorLevel)
	rec := httptest.NewRecorder()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/items", nil)

	writeProblem(rec, r, errors.New("error validating route: boom"), http.StatusInternalServerError, zap.New(core))

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.JSONEq(t, `{"type":"about:blank","title":"Internal Server Error","status":500,"detail":null,"instance":"/api/items","code":null}`, rec.Body.String())
	require.Equal(t, 1, logs.FilterMessage("validate request").Len())
}
