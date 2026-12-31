package query

import (
	"testing"

	"github.com/denisa/clq/internal/output"
	"github.com/denisa/clq/internal/query/changelog"
	"github.com/denisa/clq/internal/query/frontmatter"
	"github.com/stretchr/testify/require"
)

func TestEngineHasQuery(t *testing.T) {
	outputFormat, err := output.NewFormat("json")
	require.NoError(t, err)

	empty, err := NewEngine("", Config{Output: outputFormat})
	require.NoError(t, err)
	require.False(t, empty.HasQuery())

	queried, err := NewEngine("title", Config{Output: outputFormat})
	require.NoError(t, err)
	require.True(t, queried.HasQuery())
}

func TestEngineDelegation(t *testing.T) {
	outputFormat, err := output.NewFormat("json")
	require.NoError(t, err)

	qe, err := NewEngine("frontmatter.x.y", Config{Output: outputFormat})
	require.NoError(t, err)
	require.IsType(t, &frontmatter.Engine{}, qe)

	qe, err = NewEngine("frontmatter/", Config{Output: outputFormat})
	require.NoError(t, err)
	require.IsType(t, &frontmatter.Engine{}, qe)
	require.True(t, qe.HasQuery())

	qe, err = NewEngine("title", Config{Output: outputFormat})
	require.NoError(t, err)
	require.IsType(t, &changelog.Engine{}, qe)

	_, err = NewEngine("neitherFrontMatterNorChangelog.x", Config{Output: outputFormat})
	require.Error(t, err)
}
