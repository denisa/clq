package query

import (
	"testing"

	"github.com/denisa/clq/internal/changelog"
	"github.com/denisa/clq/internal/output"
	"github.com/stretchr/testify/require"
)

func TestEmptyQueryAgainstIntroduction(t *testing.T) {
	assertions := require.New(t)

	result, err := apply("", []changelog.Heading{
		newHeading(changelog.IntroductionHeading, "changelog"),
	})
	assertions.NoError(err)
	assertions.Equal("", result)
}

func TestEngineHasQuery(t *testing.T) {
	outputFormat, err := output.NewFormat("json")
	require.NoError(t, err)
	empty, err := NewEngine("", outputFormat)
	require.NoError(t, err)
	require.False(t, empty.HasQuery())

	queried, err := NewEngine("title", outputFormat)
	require.NoError(t, err)
	require.True(t, queried.HasQuery())
}

func TestFrontMatterQueryUsesDynamicAttributes(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		metadata map[string]any
		expected string
	}{
		{
			name:  "attribute not known to query schema",
			query: "frontmatter.x.y",
			metadata: map[string]any{
				"x": map[string]any{"y": "value"},
			},
			expected: "value",
		},
		{
			name:     "missing attribute",
			query:    "frontmatter.x.y",
			metadata: map[string]any{"x": map[string]any{}},
		},
		{
			name:     "non-string attribute value",
			query:    "frontmatter.x.y",
			metadata: map[string]any{"x": map[string]any{"y": 42}},
			expected: "42",
		},
		{
			name:     "non-map intermediate attribute",
			query:    "frontmatter.x.y",
			metadata: map[string]any{"x": "value"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			qe, err := newQueryEngine(tt.query, "json")
			require.NoError(t, err)
			require.True(t, qe.HasQuery())
			qe.FrontMatter(tt.metadata)
			require.Equal(t, tt.expected, qe.Result())
		})
	}
}

func TestFrontMatterQueryRequiresTwoAttributes(t *testing.T) {
	_, err := newQueryEngine("frontmatter.x", "json")
	require.EqualError(t, err, "frontmatter query requires at least two attributes")
}

func newQueryEngine(query string, formatName string) (*Engine, error) {
	outputFormat, err := output.NewFormat(formatName)
	if err != nil {
		return nil, err
	}
	qe, err := NewEngine(query, outputFormat)
	if err != nil {
		return nil, err
	}
	return qe, nil
}

func newHeading(kind changelog.HeadingKind, text string) changelog.Heading {
	ck, _ := changelog.NewChangeKind("")
	hf := changelog.NewHeadingFactory(ck)
	h, err := hf.NewHeading(kind, text)
	if err != nil {
		panic(err)
	}
	return h
}

func apply(query string, headings []changelog.Heading) (string, error) {
	qe, err := newQueryEngine(query, "json")
	if err != nil {
		return "", err
	}

	var stack []changelog.Heading
	for _, h := range headings {
		i := len(stack) - 1
		for ; i >= 0 && stack[i].Kind() >= h.Kind(); i-- {
			qe.Exit(stack[i])
		}
		stack = append(stack[:i+1], h)
		qe.Enter(h)
	}
	for i := len(stack) - 1; i >= 0; i-- {
		qe.Exit(stack[i])
	}
	return qe.Result(), nil
}
