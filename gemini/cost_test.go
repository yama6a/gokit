package gemini

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUsage_USD(t *testing.T) {
	t.Parallel()

	u := Usage{InputTokens: 1500, CachedTokens: 1000, OutputTokens: 1700, OutputImageTokens: 1500, ThoughtTokens: 300}
	p := Price{Input: 2, CachedInput: 0.1, Output: 10, ImageOutput: 30}

	require.InDelta(t, (500*2+1000*0.1+500*10+1500*30)/1e6, u.USD(p), 1e-12)
}
