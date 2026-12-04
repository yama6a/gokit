package openai

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStrictObject(t *testing.T) {
	t.Parallel()

	got := StrictObject(map[string]any{
		"title": map[string]any{"type": "string"},
		"body":  map[string]any{"type": "string"},
	})

	b, err := json.Marshal(got)
	require.NoError(t, err)
	require.JSONEq(t, `{
		"type": "object",
		"additionalProperties": false,
		"required": ["body", "title"],
		"properties": {"body": {"type": "string"}, "title": {"type": "string"}}
	}`, string(b))
}
