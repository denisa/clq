package frontmatter

import (
	"testing"
	"time"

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

func result(t *testing.T, qe *Engine) string {
	t.Helper()
	value, err := qe.Result()
	require.NoError(t, err)
	return value
}

func TestQueryUsesDynamicAttributes(t *testing.T) {
	tests := []struct {
		name     string
		metadata map[string]any
		query    string
		expected string
	}{
		{
			name:     "attribute not known to query schema",
			metadata: map[string]any{"x": "value"},
			query:    "frontmatter.x",
			expected: "value",
		},
		{
			name:     "descend into nested attribute",
			metadata: map[string]any{"x": map[string]any{"y": "value"}},
			query:    "frontmatter.x.y",
			expected: "value",
		},
		{
			name:     "missing attribute",
			metadata: map[string]any{"x": map[string]any{}},
			query:    "frontmatter.x.y",
		},
		{
			name:     "non-string attribute value",
			metadata: map[string]any{"x": map[string]any{"y": 42}},
			query:    "frontmatter.x.y",
			expected: "42",
		},
		{
			name:     "date scalar keeps its string representation",
			metadata: map[string]any{"published": time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)},
			query:    "frontmatter.published",
			expected: "2026-01-02 03:04:05 +0000 UTC",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			qe := newEngine(t, tt.query)
			require.True(t, qe.HasQuery())
			qe.Evaluate(tt.metadata)
			require.Equal(t, tt.expected, result(t, qe))
		})
	}
}

func TestQuerySupportsCollectionSelectors(t *testing.T) {
	tests := []struct {
		name     string
		metadata map[string]any
		query    string
		format   string
		expected string
	}{
		{
			name:     "indexed scalar",
			metadata: map[string]any{"items": []any{"first", "second"}},
			query:    "frontmatter.items[1]",
			expected: "second",
		},
		{
			name:     "indexed object",
			metadata: map[string]any{"items": []any{map[string]any{"name": "first"}, map[string]any{"name": "second"}}},
			query:    "frontmatter.items[1].name",
			expected: "second",
		},
		{
			name:     "selected structured object",
			metadata: map[string]any{"items": []any{map[string]any{"name": "first"}, map[string]any{"name": "second"}}},
			query:    "frontmatter.items[1]",
			expected: `{"name":"second"}`,
		},
		{
			name:     "selected structured object in markdown",
			metadata: map[string]any{"items": []any{map[string]any{"name": "first"}, map[string]any{"name": "second"}}},
			query:    "frontmatter.items[1]",
			format:   "md",
			expected: `{"name":"second"}`,
		},
		{
			name:     "wildcard scalar collection",
			metadata: map[string]any{"items": []any{"first", "second"}},
			query:    "frontmatter.items[]",
			expected: `["first","second"]`,
		},
		{
			name:     "wildcard typed slice",
			metadata: map[string]any{"items": []string{"first", "second"}},
			query:    "frontmatter.items[]",
			expected: `["first","second"]`,
		},
		{
			name:     "unselected structured collection",
			metadata: map[string]any{"items": []any{"first", "second"}},
			query:    "frontmatter.items",
			expected: `["first","second"]`,
		},
		{
			name:     "wildcard object projection",
			metadata: map[string]any{"items": []any{map[string]any{"name": "first"}, map[string]any{"name": "second"}}},
			query:    "frontmatter.items[].name",
			expected: `["first","second"]`,
		},
		{
			name:     "nested wildcard collections",
			metadata: map[string]any{"groups": []any{map[string]any{"items": []any{"first", "second"}}, map[string]any{"items": []any{"third"}}}},
			query:    "frontmatter.groups[].items[]",
			expected: `["first","second","third"]`,
		},
		{
			name:     "out of range index",
			metadata: map[string]any{"items": []any{"first"}},
			query:    "frontmatter.items[1]",
		},
		{
			name:     "index on non-collection value",
			metadata: map[string]any{"items": "first"},
			query:    "frontmatter.items[0]",
		},
		{
			name:     "projection through non-map collection item",
			metadata: map[string]any{"items": []any{"first"}},
			query:    "frontmatter.items[].name",
			expected: "[]",
		},
		{
			name:     "empty wildcard collection",
			metadata: map[string]any{"items": []any{}},
			query:    "frontmatter.items[]",
			expected: "[]",
		},
		{
			name:     "missing field in wildcard projection",
			metadata: map[string]any{"items": []any{map[string]any{"name": "first"}, map[string]any{}}},
			query:    "frontmatter.items[].name",
			expected: `["first"]`,
		},
		{
			name:     "all wildcard projections missing",
			metadata: map[string]any{"items": []any{map[string]any{}, map[string]any{}}},
			query:    "frontmatter.items[].name",
			expected: "[]",
		},
		{
			name: "wildcard projection skips nil and missing values in order",
			metadata: map[string]any{"items": []any{
				nil,
				map[string]any{"name": "first"},
				nil,
				map[string]any{},
				map[string]any{"name": "second"},
			}},
			query:    "frontmatter.items[].name",
			expected: `["first","second"]`,
		},
		{
			name:     "markdown wildcard projection",
			metadata: map[string]any{"items": []any{"first", "second"}},
			query:    "frontmatter.items[]",
			format:   "md",
			expected: "- first\n- second",
		},
		{
			name:     "markdown multiline wildcard projection",
			metadata: map[string]any{"items": []any{"first\n\nsecond", "third"}},
			query:    "frontmatter.items[]",
			format:   "md",
			expected: "- first\n\n  second\n- third",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			formatName := tt.format
			if formatName == "" {
				formatName = "json"
			}
			format, err := output.NewFormat(formatName)
			require.NoError(t, err)
			qe, err := NewEngine(tt.query, format)
			require.NoError(t, err)
			qe.Evaluate(tt.metadata)
			require.Equal(t, tt.expected, result(t, qe))
		})
	}
}

func TestRecursiveFrontMatterQueries(t *testing.T) {
	metadata := map[string]any{
		"groups": []any{
			map[string]any{"name": "first", "details": map[string]any{"tags": []any{"a", "b"}}},
			map[string]any{"name": "second", "details": map[string]any{"tags": []any{"c"}}},
		},
		"title": "example",
	}
	tests := []struct {
		name, query, format, expected string
		metadata                      map[string]any
	}{
		{name: "entire frontmatter", query: "frontmatter/", metadata: metadata, expected: `{"groups":[{"details":{"tags":["a","b"]},"name":"first"},{"details":{"tags":["c"]},"name":"second"}],"title":"example"}`},
		{name: "empty root", query: "frontmatter/", metadata: map[string]any{}, expected: `{}`},
		{name: "absent root", query: "frontmatter/"},
		{name: "recursive map", query: "frontmatter.groups[0].details/", metadata: metadata, expected: `{"tags":["a","b"]}`},
		{name: "recursive indexed item", query: "frontmatter.groups[0]/", metadata: metadata, expected: `{"details":{"tags":["a","b"]},"name":"first"}`},
		{name: "recursive wildcard", query: "frontmatter.groups[]/", metadata: metadata, expected: `[{"details":{"tags":["a","b"]},"name":"first"},{"details":{"tags":["c"]},"name":"second"}]`},
		{name: "recursive nested wildcard", query: "frontmatter.groups[].details.tags[]/", metadata: metadata, expected: `["a","b","c"]`},
		{name: "recursive scalar", query: "frontmatter.title/", metadata: metadata, expected: "example"},
		{name: "recursive missing field", query: "frontmatter.missing/", metadata: metadata},
		{name: "recursive missing index", query: "frontmatter.groups[5]/", metadata: metadata},
		{name: "recursive missing collection", query: "frontmatter.missing[]/", metadata: metadata, expected: `[]`},
		{name: "recursive empty collection", query: "frontmatter.groups[]/", metadata: map[string]any{"groups": []any{}}, expected: `[]`},
		{name: "markdown collection", query: "frontmatter.groups[]/", format: "md", metadata: metadata, expected: "- {\"details\":{\"tags\":[\"a\",\"b\"]},\"name\":\"first\"}\n- {\"details\":{\"tags\":[\"c\"]},\"name\":\"second\"}"},
		{name: "markdown map", query: "frontmatter.groups[0].details/", format: "md", metadata: metadata, expected: `{"tags":["a","b"]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			formatName := tt.format
			if formatName == "" {
				formatName = "json"
			}
			format, err := output.NewFormat(formatName)
			require.NoError(t, err)
			qe, err := NewEngine(tt.query, format)
			require.NoError(t, err)
			require.True(t, qe.HasQuery())
			qe.Evaluate(tt.metadata)
			require.Equal(t, tt.expected, result(t, qe))
		})
	}
}

func TestCollectionSelectorsRejectInvalidIndexes(t *testing.T) {
	format, err := output.NewFormat("json")
	require.NoError(t, err)
	for _, query := range []string{
		"frontmatter.items[-1]",
		"frontmatter.items[-0]",
		"frontmatter.items[abc]",
		"frontmatter.items[999999999999999999999999999999999999999999]",
		"frontmatter.items[1",
		"frontmatter.items[1]tail",
		"frontmatter.items[]]",
		"frontmatter..items",
		"frontmatter./",
		"frontmatter.items[1/",
		"frontmatter.items[]/.name",
	} {
		t.Run(query, func(t *testing.T) {
			_, err := NewEngine(query, format)
			require.Error(t, err)
		})
	}
}

func TestEmptyQuery(t *testing.T) {
	qe := newEngine(t, "")
	require.False(t, qe.HasQuery())
	qe.Evaluate(map[string]any{"x": map[string]any{"y": "value"}})
	require.Empty(t, result(t, qe))
}

func TestQueryRequiresOneAttributes(t *testing.T) {
	outputFormat, err := output.NewFormat("json")
	require.NoError(t, err)
	_, err = NewEngine("frontmatter.", outputFormat)
	require.EqualError(t, err, "frontmatter query requires at least one attribute")
}

func TestResultPropagatesSerializationErrors(t *testing.T) {
	qe := newEngine(t, "frontmatter.value")
	qe.Evaluate(map[string]any{"value": map[string]any{"unsupported": make(chan int)}})

	result, err := qe.Result()
	require.Empty(t, result)
	require.ErrorContains(t, err, "json: unsupported type: chan int")
}
