package openai

import (
	"maps"
	"slices"
)

// StrictObject returns the JSON schema of an object that requires every property in props and allows no other.
func StrictObject(props map[string]any) map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             slices.Sorted(maps.Keys(props)),
		"properties":           props,
	}
}
