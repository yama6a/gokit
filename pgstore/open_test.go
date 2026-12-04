package pgstore_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestOpen_ScansTimestamptzInUTC(t *testing.T) {
	t.Parallel()

	db := newDB(t)

	var got time.Time
	err := db.QueryRowContext(t.Context(), `SELECT '2026-01-02 03:04:05+02'::timestamptz`).Scan(&got)
	require.NoError(t, err)
	require.Equal(t, time.Date(2026, 1, 2, 1, 4, 5, 0, time.UTC), got)
}
