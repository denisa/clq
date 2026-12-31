package changelog

import (
	"errors"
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

func TestEmptyQueryIgnoresNestedHeadingCallbacks(t *testing.T) {
	result, err := apply("", []changelog.Heading{
		newHeading(changelog.IntroductionHeading, "changelog"),
		newHeading(changelog.ReleaseHeading, "[1.2.3] - 2020-05-16"),
		newHeading(changelog.ChangeHeading, "Added"),
		newHeading(changelog.ChangeDescription, "foo"),
	})
	require.NoError(t, err)
	require.Empty(t, result)
}

func TestEngineTraversesToSelectedRelease(t *testing.T) {
	result, err := apply("releases[1].title", []changelog.Heading{
		newHeading(changelog.IntroductionHeading, "changelog"),
		newHeading(changelog.ReleaseHeading, "[1.2.3] - 2020-05-16"),
		newHeading(changelog.ChangeHeading, "Added"),
		newHeading(changelog.ReleaseHeading, "[1.2.2] - 2020-05-15"),
		newHeading(changelog.ChangeHeading, "Fixed"),
		newHeading(changelog.ReleaseHeading, "[1.2.1] - 2020-05-14"),
	})
	require.NoError(t, err)
	require.Equal(t, "[1.2.2] - 2020-05-15", result)
}

type resultErrorFormat struct {
	output.Format
	result string
	err    error
}

func (format resultErrorFormat) Result() (string, error) {
	return format.result, format.err
}

func TestEngineResultPropagatesOutputError(t *testing.T) {
	baseFormat, err := output.NewFormat("json")
	require.NoError(t, err)
	wantErr := errors.New("format failed")
	format := resultErrorFormat{Format: baseFormat, result: "partial", err: wantErr}
	changeKind, err := changelog.NewChangeKind("")
	require.NoError(t, err)
	engine, err := NewEngine("", changeKind, format)
	require.NoError(t, err)

	result, err := engine.Result()
	require.Equal(t, "partial", result)
	require.Same(t, wantErr, err)
}

func TestEngineHasQuery(t *testing.T) {
	empty, err := newQueryEngine("", "json")
	require.NoError(t, err)
	require.False(t, empty.HasQuery())

	queried, err := newQueryEngine("title", "json")
	require.NoError(t, err)
	require.True(t, queried.HasQuery())
}

func newQueryEngine(query string, formatName string) (*Engine, error) {
	outputFormat, err := output.NewFormat(formatName)
	if err != nil {
		return nil, err
	}
	ck, _ := changelog.NewChangeKind("")
	return NewEngine(query, ck, outputFormat)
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
	return qe.Result()
}
