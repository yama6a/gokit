package openai

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAPIError_QuotaExhausted(t *testing.T) {
	t.Parallel()

	tests := []struct {
		fixture string
		status  int
		want    bool
	}{
		{fixture: "error_insufficient_quota.json", status: http.StatusTooManyRequests, want: true},
		{fixture: "error_project_spend_limit_exceeded.json", status: http.StatusTooManyRequests, want: true},
		{fixture: "error_organization_spend_limit_exceeded.json", status: http.StatusTooManyRequests, want: true},
		{fixture: "error_organization_usage_limit_exceeded.json", status: http.StatusTooManyRequests, want: true},
		{fixture: "error_credit_balance_exhausted.json", status: http.StatusTooManyRequests, want: true},
		{fixture: "error_rate_limit.json", status: http.StatusTooManyRequests},
		{fixture: "error_server.json", status: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			t.Parallel()
			body, err := os.ReadFile(filepath.Join("testdata", tt.fixture))
			require.NoError(t, err)

			e := ParseAPIError(tt.status, body)

			require.Equal(t, tt.want, e.QuotaExhausted())
			if tt.want {
				require.False(t, e.Retryable())
			}
		})
	}
}

func TestRetryOn(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		status  int
		fixture string
		err     error
		want    bool
	}{
		{name: "rate limit", status: http.StatusTooManyRequests, fixture: "error_rate_limit.json", want: true},
		{name: "quota exhausted", status: http.StatusTooManyRequests, fixture: "error_insufficient_quota.json"},
		{name: "server error", status: http.StatusInternalServerError, fixture: "error_server.json", want: true},
		{name: "bad request", status: http.StatusBadRequest, fixture: "error_invalid_request.json"},
		{name: "transport error", err: errors.New("connection reset"), want: true},
		{name: "context canceled", err: context.Canceled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var resp *http.Response
			var body []byte
			if tt.err == nil {
				var err error
				body, err = os.ReadFile(filepath.Join("testdata", tt.fixture))
				require.NoError(t, err)
				resp = &http.Response{StatusCode: tt.status, Body: io.NopCloser(bytes.NewReader(body))}
			}

			require.Equal(t, tt.want, RetryOn(resp, tt.err))
			if resp != nil {
				got, err := io.ReadAll(resp.Body)
				require.NoError(t, err)
				require.Equal(t, body, got)
			}
		})
	}
}
