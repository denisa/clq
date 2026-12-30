package changelog

import (
	"testing"

	"github.com/denisa/clq/internal/changelog"
	"github.com/stretchr/testify/require"
)

func TestNextVersionQueryUnsupportedElement(t *testing.T) {
	_, err := newQueryEngine("next_version.size", "json")
	require.Error(t, err)
}

func TestNextVersionQueryAsCollection(t *testing.T) {
	_, err := newQueryEngine("next_version[0]", "json")
	require.Error(t, err)
}

func TestNextVersionQueryAgainstIntroduction(t *testing.T) {
	assertions := require.New(t)

	result, err := apply("next_version", []changelog.Heading{
		newHeading(changelog.IntroductionHeading, "changelog"),
	})
	assertions.NoError(err)
	assertions.Empty(result)
}

func TestNextVersionQueryFirstReleaseReleased(t *testing.T) {
	assertions := require.New(t)

	result, err := apply("next_version", []changelog.Heading{
		newHeading(changelog.IntroductionHeading, "changelog"),
		newHeading(changelog.ReleaseHeading, "[1.2.3] - 2020-05-16"),
		newHeading(changelog.ChangeHeading, "Added"),
		newHeading(changelog.ReleaseHeading, "[1.2.2] - 2020-05-15"),
	})
	assertions.NoError(err)
	assertions.Equal("1.2.3", result)
}

func TestNextVersionQueryUnreleasedOnly(t *testing.T) {
	assertions := require.New(t)

	result, err := apply("next_version", []changelog.Heading{
		newHeading(changelog.IntroductionHeading, "changelog"),
		newHeading(changelog.ReleaseHeading, "[Unreleased]"),
		newHeading(changelog.ChangeHeading, "Added"),
	})
	assertions.NoError(err)
	assertions.Equal("0.1.0", result)
}

func TestNextVersionQueryUnreleasedPatch(t *testing.T) {
	assertions := require.New(t)

	result, err := apply("next_version", []changelog.Heading{
		newHeading(changelog.IntroductionHeading, "changelog"),
		newHeading(changelog.ReleaseHeading, "[Unreleased]"),
		newHeading(changelog.ChangeHeading, "Fixed"),
		newHeading(changelog.ReleaseHeading, "[1.2.3] - 2020-05-16"),
		newHeading(changelog.ChangeHeading, "Added"),
		newHeading(changelog.ReleaseHeading, "[1.2.2] - 2020-05-15"),
	})
	assertions.NoError(err)
	assertions.Equal("1.2.4", result)
}

func TestNextVersionQueryUnreleasedMajor(t *testing.T) {
	assertions := require.New(t)

	result, err := apply("next_version", []changelog.Heading{
		newHeading(changelog.IntroductionHeading, "changelog"),
		newHeading(changelog.ReleaseHeading, "[Unreleased]"),
		newHeading(changelog.ChangeHeading, "Fixed"),
		newHeading(changelog.ChangeHeading, "Added"),
		newHeading(changelog.ReleaseHeading, "[1.2.3] - 2020-05-16"),
	})
	assertions.NoError(err)
	assertions.Equal("2.0.0", result)
}

func TestNextVersionQueryIgnoresChangesOfReleasedEntry(t *testing.T) {
	assertions := require.New(t)

	result, err := apply("next_version", []changelog.Heading{
		newHeading(changelog.IntroductionHeading, "changelog"),
		newHeading(changelog.ReleaseHeading, "[Unreleased]"),
		newHeading(changelog.ChangeHeading, "Fixed"),
		newHeading(changelog.ReleaseHeading, "[1.2.3] - 2020-05-16"),
		newHeading(changelog.ChangeHeading, "Changed"),
		newHeading(changelog.ReleaseHeading, "[1.2.2] - 2020-05-15"),
	})
	assertions.NoError(err)
	assertions.Equal("1.2.4", result)
}

func TestNextVersionQueryAccept(t *testing.T) {
	assertions := require.New(t)

	query := &nextVersionQuery{}
	assertions.True(query.Accept(newHeading(changelog.IntroductionHeading, "changelog")))
	assertions.True(query.Accept(newHeading(changelog.ReleaseHeading, "[Unreleased]")))
	assertions.True(query.Accept(newHeading(changelog.ChangeHeading, "Added")))
	assertions.False(query.Accept(newHeading(changelog.ChangeDescription, "a feature")))
}

func TestNextVersionQueryEnterUnsupportedHeading(t *testing.T) {
	assertions := require.New(t)

	query := &nextVersionQuery{}
	assertions.False(query.Enter(newHeading(changelog.IntroductionHeading, "changelog")))
}

func TestNextVersionQueryEnterAfterDone(t *testing.T) {
	assertions := require.New(t)

	query := &nextVersionQuery{done: true}
	assertions.False(query.Enter(newHeading(changelog.ReleaseHeading, "[1.2.3] - 2020-05-16")))
}

func TestNextVersionQueryExitUnsupportedHeading(t *testing.T) {
	assertions := require.New(t)

	query := &nextVersionQuery{inUnreleased: true}
	assertions.False(query.Exit(newHeading(changelog.ReleaseHeading, "[Unreleased]")))
}

func TestNextVersionQueryExitAfterDone(t *testing.T) {
	assertions := require.New(t)

	query := &nextVersionQuery{inUnreleased: true, done: true}
	assertions.False(query.Exit(newHeading(changelog.IntroductionHeading, "changelog")))
}

func TestNextVersionQueryExitWithoutUnreleased(t *testing.T) {
	assertions := require.New(t)

	query := &nextVersionQuery{}
	assertions.False(query.Exit(newHeading(changelog.IntroductionHeading, "changelog")))
}

func TestNextVersionQueryCollection(t *testing.T) {
	assertions := require.New(t)

	assertions.False((&nextVersionQuery{}).isCollection())
}
