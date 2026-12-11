package output

import (
	"testing"

	"github.com/denisa/clq/internal/changelog"
	"github.com/stretchr/testify/require"
)

func TestJSONCollectorResultStates(t *testing.T) {
	collector := &jsonResultCollector{}
	require.Empty(t, collector.Result())
	collector.SetCollection()
	require.Equal(t, "[]", collector.Result())

	heading := changelog.NewHeadingFactory(nil)
	intro, err := heading.NewHeading(changelog.IntroductionHeading, "Changelog")
	require.NoError(t, err)
	collector.Open(intro)
	require.Equal(t, "{}", collector.Result())
	collector.Set("value")
	require.Equal(t, "value", collector.Result())

	collector = &jsonResultCollector{collection: true}
	collector.Open(intro)
	collector.Set("value")
	collector.Close(intro)
	require.Equal(t, `["value"]`, collector.Result())
}

func TestJSONCollectorNestedCollection(t *testing.T) {
	factory := changelog.NewHeadingFactory(nil)
	intro, err := factory.NewHeading(changelog.IntroductionHeading, "Changelog")
	require.NoError(t, err)
	release, err := factory.NewHeading(changelog.ReleaseHeading, "[Unreleased]")
	require.NoError(t, err)

	collector := &jsonResultCollector{}
	collector.Open(intro)
	collector.Array("releases")
	collector.Open(release)
	collector.SetField("title", "[Unreleased]")
	collector.Close(release)
	collector.Close(intro)
	require.JSONEq(t, `{"releases":[{"title":"[Unreleased]"}]}`, collector.Result())
}

func TestJSONCollectorCloseWithoutResultsAndArrayParent(t *testing.T) {
	collector := &jsonResultCollector{}
	collector.Close(nil)

	collector = &jsonResultCollector{
		collection: true,
		results: []jsonResult{
			{value: []interface{}{}, name: "items"},
			{value: "item"},
		},
	}
	collector.Close(nil)
	require.JSONEq(t, `["item"]`, collector.Result())
}

func TestMarkdownCollector(t *testing.T) {
	changeKind, err := changelog.NewChangeKind("")
	require.NoError(t, err)
	factory := changelog.NewHeadingFactory(changeKind)
	change, err := factory.NewHeading(changelog.ChangeHeading, "Added")
	require.NoError(t, err)
	item, err := factory.NewHeading(changelog.ChangeDescription, "description")
	require.NoError(t, err)

	collector := &mdResultCollector{}
	collector.Open(change)
	collector.SetField("ignored", "value")
	collector.SetField("title", "Added")
	collector.Close(change)
	collector.SetCollection()
	collector.Array("ignored")
	collector.Open(item)
	collector.Set("description")

	require.Equal(t, "### Added\n- description", collector.Result())
}
