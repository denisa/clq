package output

import (
	"fmt"
	"strings"
	"testing"

	"github.com/denisa/clq/internal/changelog"
	"github.com/stretchr/testify/require"
)

func TestMdNoOutputDefined(t *testing.T) {
	require.Equal(t, "", formatNoOutputDefined("md"))
}

func TestMdIntroductionHeading(t *testing.T) {
	require.Equal(t, "# Changelog", formatIntroductionHeading("md"))
}

func TestMdReleaseHeading(t *testing.T) {
	require.Equal(t, "## [1.2.3] - 2020-05-16", formatReleaseHeading("md"))
}

func TestMdChangeHeading(t *testing.T) {
	require.Equal(t, "### Added", formatChangeHeading("md"))
}

func TestMdChangeDescription(t *testing.T) {
	require.Equal(t, "- foo", formatChangeDescription("md"))
}

func TestMdLoneArray(t *testing.T) {
	require.Equal(t, "- foo\n- bar", formatLoneArray("md"))
}

func TestMdResultCollector(t *testing.T) {
	changeKind, err := changelog.NewChangeKind("")
	require.NoError(t, err)
	heading, err := changelog.NewHeadingFactory(changeKind).NewHeading(changelog.IntroductionHeading, "Introduction")
	require.NoError(t, err)

	collector := &mdResultCollector{}
	collector.Open(heading)
	collector.Set("Changelog")
	require.Equal(t, "# Changelog", collector.Result())

	collector.Open(heading)
	collector.SetValue([]string{"first", "second"})
	require.Equal(t, "# Changelog\n- first\n- second", collector.Result())

	collector.SetValue([]any{map[string]any{"name": "first"}, nil, 42})
	require.Equal(t, "# Changelog\n- first\n- second\n- {\"name\":\"first\"}\n- null\n- 42", collector.Result())

	collector.SetValue(map[string]any{"name": "value"})
	require.Equal(t, "# Changelog\n- first\n- second\n- {\"name\":\"first\"}\n- null\n- 42\n{\"name\":\"value\"}", collector.Result())

	collector.SetValue(nil)
	collector.SetValue(map[any]string{"key": "value"})
	require.True(t, strings.HasSuffix(collector.Result(), fmt.Sprint(map[any]string{"key": "value"})))
}

func TestMdResultCollectorNoOpMethods(t *testing.T) {
	collector := &mdResultCollector{}
	collector.Close(nil)
	collector.SetCollection()
	collector.Array("items")
	require.Empty(t, collector.Result())
}
