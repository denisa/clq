package settings

import (
	"io"
	"testing"

	"github.com/denisa/clq/internal/changelog"
	"github.com/stretchr/testify/require"
)

func TestParseDefaultsAndExplicitFlags(t *testing.T) {
	options, err := Parse("clq", nil, io.Discard)
	require.NoError(t, err)
	require.Equal(t, "json", options.Format)
	require.Equal(t, []string{"-"}, options.Documents)

	defaultChangeKind, err := options.ChangeKind()
	require.NoError(t, err)
	document, err := options.Resolve(FrontMatter{}, defaultChangeKind)
	require.NoError(t, err)
	require.Same(t, defaultChangeKind, document.ChangeKind)
	require.False(t, document.Release)
	require.False(t, document.AllowUnreleased)

	options, err = Parse("clq", []string{"-release=false", "-changeMap", ""}, io.Discard)
	require.NoError(t, err)
	frontMatter := FrontMatter{}
	frontMatter.CLQ.Validation = "unreleased"
	frontMatter.CLQ.ChangeMap = "invalid"
	document, err = options.Resolve(frontMatter, defaultChangeKind)
	require.NoError(t, err)
	require.Same(t, defaultChangeKind, document.ChangeKind)
	require.False(t, document.Release)
	require.False(t, document.AllowUnreleased)
}

func TestNextVersionNormalizesQueryAndRejectsExplicitQuery(t *testing.T) {
	options, err := Parse("clq", []string{"-nextVersion"}, io.Discard)
	require.NoError(t, err)
	require.NoError(t, options.Validate())
	require.Equal(t, "next_version", options.Query)

	options, err = Parse("clq", []string{"-nextVersion", "-query", "title"}, io.Discard)
	require.NoError(t, err)
	require.ErrorContains(t, options.Validate(), "-nextVersion cannot be used with -query")
}

func TestOutputFormat(t *testing.T) {
	options, err := Parse("clq", []string{"-output", "md", "-nextVersion"}, io.Discard)
	require.NoError(t, err)
	require.NoError(t, options.Validate())
	require.Equal(t, "json", options.OutputFormat())

	options, err = Parse("clq", []string{"-output", "md", "-query", "next_version"}, io.Discard)
	require.NoError(t, err)
	require.NoError(t, options.Validate())
	require.Equal(t, "md", options.OutputFormat())
}

func TestResolveValidationOnlyAppliesWithRelease(t *testing.T) {
	defaultChangeKind, err := changelog.NewChangeKind("")
	require.NoError(t, err)
	frontMatter := FrontMatter{}
	frontMatter.CLQ.Validation = "unreleased"
	frontMatter.CLQ.ChangeMap = []any{map[string]any{"name": "Custom", "increment": "patch"}}

	options, err := Parse("clq", nil, io.Discard)
	require.NoError(t, err)
	document, err := options.Resolve(frontMatter, defaultChangeKind)
	require.NoError(t, err)
	require.NotSame(t, defaultChangeKind, document.ChangeKind)
	require.False(t, document.Release)
	require.False(t, document.AllowUnreleased)

	options, err = Parse("clq", []string{"-release"}, io.Discard)
	require.NoError(t, err)
	require.NoError(t, options.Validate())
	document, err = options.Resolve(frontMatter, defaultChangeKind)
	require.NoError(t, err)
	require.True(t, document.Release)
	require.True(t, document.AllowUnreleased)

	options, err = Parse("clq", []string{"-release", "-validation", "released"}, io.Discard)
	require.NoError(t, err)
	require.NoError(t, options.Validate())
	document, err = options.Resolve(frontMatter, defaultChangeKind)
	require.NoError(t, err)
	require.True(t, document.Release)
	require.False(t, document.AllowUnreleased)

	options, err = Parse("clq", []string{"-release=false", "-validation", "released"}, io.Discard)
	require.NoError(t, err)
	require.NoError(t, options.Validate())
	document, err = options.Resolve(frontMatter, defaultChangeKind)
	require.NoError(t, err)
	require.False(t, document.Release)
	require.False(t, document.AllowUnreleased)
}

func TestResolveRejectsInvalidFrontMatterValidationEvenWhenOverridden(t *testing.T) {
	options, err := Parse("clq", []string{"-release", "-validation", "unreleased"}, io.Discard)
	require.NoError(t, err)
	require.NoError(t, options.Validate())
	frontMatter := FrontMatter{}
	frontMatter.CLQ.Validation = "invalid"
	defaultChangeKind, err := options.ChangeKind()
	require.NoError(t, err)
	_, err = options.Resolve(frontMatter, defaultChangeKind)
	require.ErrorContains(t, err, "invalid front matter: invalid validation mode")
}
