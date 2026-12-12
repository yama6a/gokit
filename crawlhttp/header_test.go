package crawlhttp

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestChromeMajor_FollowsTheReleaseSchedule(t *testing.T) {
	t.Parallel()

	tests := []struct {
		day  string
		want int
	}{
		{day: "2026-09-08", want: 152},
		{day: "2026-09-21", want: 152},
		{day: "2026-09-22", want: 153},
		{day: "2026-12-12", want: 158},
		{day: "2027-05-11", want: 169},
	}
	for _, tt := range tests {
		now, err := time.Parse(time.DateOnly, tt.day)
		require.NoError(t, err)

		require.Equal(t, tt.want, chromeMajor(now), tt.day)
	}
}
