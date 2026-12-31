package output

import (
	"strings"
	"testing"

	"github.com/denisa/clq/internal/changelog"
	"github.com/stretchr/testify/require"
)

func TestMdNoOutputDefined(t *testing.T) {
	require.Equal(t, "", formatNoOutputDefined(t, "md"))
}

func TestMdIntroductionHeading(t *testing.T) {
	require.Equal(t, "# Changelog", formatIntroductionHeading(t, "md"))
}

func TestMdReleaseHeading(t *testing.T) {
	require.Equal(t, "## [1.2.3] - 2020-05-16", formatReleaseHeading(t, "md"))
}

func TestMdChangeHeading(t *testing.T) {
	require.Equal(t, "### Added", formatChangeHeading(t, "md"))
}

func TestMdChangeDescription(t *testing.T) {
	require.Equal(t, "- foo", formatChangeDescription(t, "md"))
}

func TestMdLoneArray(t *testing.T) {
	require.Equal(t, "- foo\n- bar", formatLoneArray(t, "md"))
}

func TestMdResultCollector(t *testing.T) {
	changeKind, err := changelog.NewChangeKind("")
	require.NoError(t, err)
	heading, err := changelog.NewHeadingFactory(changeKind).NewHeading(changelog.IntroductionHeading, "Introduction")
	require.NoError(t, err)

	collector := &mdResultCollector{}
	collector.Open(heading)
	collector.Set("Changelog")
	require.Equal(t, "# Changelog", mustResult(t, collector))

	collector.Open(heading)
	collector.SetValue([]string{"first", "second"})
	require.Equal(t, "# Changelog\n- first\n- second", mustResult(t, collector))

	collector.SetValue([]any{map[string]any{"name": "first"}, nil, 42})
	require.Equal(t, "# Changelog\n- first\n- second\n- {\"name\":\"first\"}\n- null\n- 42", mustResult(t, collector))

	collector.SetValue(map[string]any{"name": "value"})
	require.Equal(t, "# Changelog\n- first\n- second\n- {\"name\":\"first\"}\n- null\n- 42\n{\"name\":\"value\"}", mustResult(t, collector))

	collector.SetValue(nil)
	collector.SetValue(map[string]any{"key": "value"})
	require.True(t, strings.HasSuffix(mustResult(t, collector), `{"key":"value"}`))
}

func TestMdResultCollectorNoOpMethods(t *testing.T) {
	collector := &mdResultCollector{}
	collector.Close(nil)
	collector.SetCollection()
	collector.Array("items")
	require.Empty(t, mustResult(t, collector))
}

func TestMdResultCollectorMarshalError(t *testing.T) {
	collector := &mdResultCollector{}
	collector.SetValue(map[string]any{"unsupported": make(chan int)})

	result, err := collector.Result()
	require.Empty(t, result)
	require.ErrorContains(t, err, "marshal query result: json: unsupported type: chan int")
}

func TestMdResultCollectorMarshalErrorInCollection(t *testing.T) {
	collector := &mdResultCollector{}
	collector.SetValue([]any{"first", map[string]any{"unsupported": make(chan int)}})

	result, err := collector.Result()
	require.Empty(t, result)
	require.ErrorContains(t, err, "marshal query result: json: unsupported type: chan int")
}

func TestMdResultCollectorMultilineListItems(t *testing.T) {
	tests := []struct {
		name     string
		value    any
		expected string
	}{
		{
			name:     "blank line inside item",
			value:    []string{"first\n\nsecond"},
			expected: "- first\n\n  second",
		},
		{
			name:     "single newline inside item",
			value:    []string{"first\nsecond"},
			expected: "- first\n  second",
		},
		{
			name:     "preserves relative indentation",
			value:    []string{"first\n  nested"},
			expected: "- first\n    nested",
		},
		{
			name:     "trailing newline before next item",
			value:    []string{"first\n\nsecond\n", "third"},
			expected: "- first\n\n  second\n\n- third",
		},
		{
			name:     "leading newline inside item",
			value:    []string{"\nsecond"},
			expected: "- \n  second",
		},
		{
			name:     "crlf blank line inside item",
			value:    []string{"first\r\n\r\nsecond"},
			expected: "- first\r\n\r\n  second",
		},
		{
			name:     "multiline scalar stays unindented",
			value:    "first\n\nsecond",
			expected: "first\n\nsecond",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			collector := &mdResultCollector{}
			collector.SetValue(tt.value)
			require.Equal(t, tt.expected, mustResult(t, collector))
		})
	}
}
