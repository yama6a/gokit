package httpserver_test

import (
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/yama6a/gokit/v2/httpserver"
)

func TestWriteJSON(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()

	require.NoError(t, httpserver.WriteJSON(rec, http.StatusCreated, map[string]string{"id": "a1"}))

	require.Equal(t, http.StatusCreated, rec.Code)
	require.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	require.JSONEq(t, `{"id":"a1"}`, rec.Body.String())
}

func TestWriteJSON_EncodeFailure(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()

	require.Error(t, httpserver.WriteJSON(rec, http.StatusOK, map[string]float64{"x": math.Inf(1)}))

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.Equal(t, "application/problem+json", rec.Header().Get("Content-Type"))
	require.JSONEq(t, `{"type":"about:blank","title":"Internal Server Error","status":500,"detail":null,"instance":null,"code":null}`, rec.Body.String())
}
