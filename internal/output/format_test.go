package output

import (
	"testing"

	"github.com/denisa/clq/internal/changelog"

	"github.com/stretchr/testify/require"
)

func mustResult(t *testing.T, format Format) string {
	t.Helper()
	result, err := format.Result()
	require.NoError(t, err)
	return result
}

func TestUnsupportedOutputFormat(t *testing.T) {
	_, err := NewFormat("yaml")
	require.Error(t, err)
}

func formatNoOutputDefined(t *testing.T, format string) string {
	of, _ := NewFormat(format)
	of.Open(newHeading(changelog.IntroductionHeading, "Changelog"))
	of.Close(newHeading(changelog.IntroductionHeading, "Changelog"))
	return mustResult(t, of)
}

func formatIntroductionHeading(t *testing.T, format string) string {
	of, _ := NewFormat(format)
	title := "Changelog"
	h := newHeading(changelog.IntroductionHeading, title)
	of.Open(h)
	of.SetField("title", title)
	of.Close(h)
	return mustResult(t, of)
}

func formatReleaseHeading(t *testing.T, format string) string {
	of, _ := NewFormat(format)
	title := "[1.2.3] - 2020-05-16"
	h := newHeading(changelog.ReleaseHeading, title)
	of.Open(h)
	of.SetField("title", title)
	of.Close(h)
	return mustResult(t, of)
}

func formatChangeHeading(t *testing.T, format string) string {
	of, _ := NewFormat(format)
	title := "Added"
	h := newHeading(changelog.ChangeHeading, title)
	of.Open(h)
	of.SetField("title", title)
	of.Close(h)
	return mustResult(t, of)
}

func formatChangeDescription(t *testing.T, format string) string {
	of, _ := NewFormat(format)
	title := "foo"
	h := newHeading(changelog.ChangeDescription, title)
	of.Open(h)
	of.Set(title)
	of.Close(h)
	return mustResult(t, of)
}

func formatLoneArray(t *testing.T, format string) string {
	of, _ := NewFormat(format)

	h := newHeading(changelog.ChangeHeading, "Added")
	of.Open(h)
	of.Array("changes")
	{
		h := newHeading(changelog.ChangeDescription, "ignored")
		of.Open(h)
		of.Set("foo")
		of.Close(h)
	}
	{
		h := newHeading(changelog.ChangeDescription, "ignored")
		of.Open(h)
		of.Set("bar")
		of.Close(h)
	}
	of.Close(h)
	return mustResult(t, of)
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
