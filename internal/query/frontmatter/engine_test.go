package frontmatter

import (
	"testing"

	"github.com/denisa/clq/internal/output"
	"github.com/stretchr/testify/require"
)

func newEngine(t *testing.T, query string) *Engine {
	outputFormat, err := output.NewFormat("json")
	require.NoError(t, err)
	qe, err := NewEngine(query, outputFormat)
	require.NoError(t, err)
	return qe
}

func TestQueryUsesDynamicAttributes(t *testing.T) {
	tests := []struct {
		name     string
		metadata map[string]any
		expected string
	}{
		{
			name:     "attribute not known to query schema",
			metadata: map[string]any{"x": map[string]any{"y": "value"}},
			expected: "value",
		},
		{
			name:     "missing attribute",
			metadata: map[string]any{"x": map[string]any{}},
		},
		{
			name:     "non-string attribute value",
			metadata: map[string]any{"x": map[string]any{"y": 42}},
			expected: "42",
		},
		{
			name:     "non-map intermediate attribute",
			metadata: map[string]any{"x": "value"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			qe := newEngine(t, "frontmatter.x.y")
			require.True(t, qe.HasQuery())
			qe.Evaluate(tt.metadata)
			require.Equal(t, tt.expected, qe.Result())
		})
	}
}

func TestEmptyQuery(t *testing.T) {
	qe := newEngine(t, "")
	require.False(t, qe.HasQuery())
	qe.Evaluate(map[string]any{"x": map[string]any{"y": "value"}})
	require.Empty(t, qe.Result())
}

func TestQueryRequiresTwoAttributes(t *testing.T) {
	outputFormat, err := output.NewFormat("json")
	require.NoError(t, err)
	_, err = NewEngine("frontmatter.x", outputFormat)
	require.EqualError(t, err, "frontmatter query requires at least two attributes")
}
