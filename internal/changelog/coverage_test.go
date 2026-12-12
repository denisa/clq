package changelog

import (
	"testing"

	blangsemver "github.com/blang/semver/v4"
	"github.com/denisa/clq/internal/semver"
	"github.com/stretchr/testify/require"
)

func TestChangeItemString(t *testing.T) {
	change, err := NewHeadingFactory(nil).NewHeading(ChangeDescription, "description")
	require.NoError(t, err)
	require.Equal(t, "{description}", change.String())
	require.Equal(t, ChangeDescription, change.Kind())
	_, err = NewHeadingFactory(nil).NewHeading(ChangeDescription, "")
	require.EqualError(t, err, "validation error: change description cannot stay empty")
}

func TestChangeHeadingUnknownKind(t *testing.T) {
	changeKind, err := NewChangeKind("")
	require.NoError(t, err)
	_, err = NewHeadingFactory(changeKind).NewHeading(ChangeHeading, "Unknown")
	require.Error(t, err)
}

func TestChangeMapString(t *testing.T) {
	require.Empty(t, (ChangeMap{}).String())
	require.Equal(t, "Added", (ChangeMap{"Added": true}).String())
}

func TestReleaseMetadataAndIncrements(t *testing.T) {
	releaseHeading, err := NewHeadingFactory(nil).NewHeading(ReleaseHeading, "[1.2.3] - 2020-05-16 label")
	require.NoError(t, err)
	release := releaseHeading.(Release)

	require.Equal(t, "[1.2.3] - 2020-05-16 label", release.DisplayTitle())
	require.Equal(t, "2020-05-16", release.Date())
	require.Equal(t, "label", release.Label())
	require.Equal(t, "1.2.3", release.Version())
	require.Equal(t, blangsemver.Version{Major: 1, Minor: 2, Patch: 4}, release.NextRelease(semver.Patch))
	require.Equal(t, blangsemver.Version{Major: 1, Minor: 2, Patch: 3}, release.NextRelease(semver.Build))

	unreleasedHeading, err := NewHeadingFactory(nil).NewHeading(ReleaseHeading, "[Unreleased]")
	require.NoError(t, err)
	unreleased := unreleasedHeading.(Release)
	require.Empty(t, unreleased.Date())
	require.Empty(t, unreleased.Version())
}

func TestNewHeadingRejectsUnknownKind(t *testing.T) {
	_, err := NewHeadingFactory(nil).NewHeading(HeadingKind(99), "unknown")
	require.EqualError(t, err, "unknown heading kind 99")
}

func TestChangelogCloseNotifiesListeners(t *testing.T) {
	changeKind, err := NewChangeKind("")
	require.NoError(t, err)
	recorder := &recorder{}
	changelog := NewChangelog(NewHeadingFactory(changeKind))
	changelog.Listener(recorder)
	_, err = changelog.Section(IntroductionHeading, "Changelog")
	require.NoError(t, err)
	_, err = changelog.Section(ReleaseHeading, "[Unreleased]")
	require.NoError(t, err)

	changelog.Close()
	require.Equal(t, []string{
		"Enter {Changelog}",
		"Enter {[Unreleased]}",
		"Exit {[Unreleased]}",
		"Exit {Changelog}",
	}, recorder.events)
}

func TestReleaseMajorVersionZero(t *testing.T) {
	changeKind, err := NewChangeKind("")
	require.NoError(t, err)
	heading, err := NewHeadingFactory(changeKind).NewHeading(ReleaseHeading, "[0.4.0] - 2020-05-16")
	require.NoError(t, err)
	require.True(t, heading.(Release).IsMajorVersionZero())
}

func TestNewChangeKindErrorsAndBlankName(t *testing.T) {
	_, err := NewChangeKind("file-that-does-not-exist")
	require.Error(t, err)

	changeKind, err := NewChangeKind("")
	require.NoError(t, err)
	require.EqualError(t, changeKind.add("  ", semver.Patch, ""), `validation error: "name" is blank`)
}
