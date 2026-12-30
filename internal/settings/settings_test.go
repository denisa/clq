package settings

import (
	"bytes"
	"errors"
	"flag"
	"io"
	"testing"

	"github.com/denisa/clq/internal/changelog"
	"github.com/stretchr/testify/require"
)

type decodeFunc func(any) error

func (decode decodeFunc) Decode(target any) error {
	return decode(target)
}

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

func TestParseHelpInvalidFlagsAndDocuments(t *testing.T) {
	var usage bytes.Buffer
	_, err := Parse("clq", []string{"-h"}, &usage)
	require.ErrorIs(t, err, flag.ErrHelp)
	require.Contains(t, usage.String(), "Usage: clq")

	_, err = Parse("clq", []string{"-unknown"}, io.Discard)
	require.ErrorContains(t, err, "flag provided but not defined: -unknown")

	options, err := Parse("clq", []string{"first.md", "second.md"}, io.Discard)
	require.NoError(t, err)
	require.Equal(t, []string{"first.md", "second.md"}, options.Documents)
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

func TestValidateRejectsInvalidExplicitValidation(t *testing.T) {
	options, err := Parse("clq", []string{"-validation", "invalid"}, io.Discard)
	require.NoError(t, err)
	require.ErrorContains(t, options.Validate(), `invalid validation mode "invalid"`)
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

func TestResolveRejectsInvalidFrontMatterChangeMap(t *testing.T) {
	options, err := Parse("clq", nil, io.Discard)
	require.NoError(t, err)
	defaultChangeKind, err := options.ChangeKind()
	require.NoError(t, err)
	frontMatter := FrontMatter{}
	frontMatter.CLQ.ChangeMap = map[string]any{"unsupported": make(chan int)}

	_, err = options.Resolve(frontMatter, defaultChangeKind)
	require.ErrorContains(t, err, "invalid front matter change map: json: unsupported type: chan int")
}

func TestDecodeFrontMatter(t *testing.T) {
	wantFrontMatter := FrontMatter{}
	wantFrontMatter.CLQ.Validation = "unreleased"
	wantMetadata := map[string]any{"title": "example"}
	decodeCalls := 0
	decoder := decodeFunc(func(target any) error {
		decodeCalls++
		switch value := target.(type) {
		case *FrontMatter:
			*value = wantFrontMatter
		case *map[string]any:
			*value = wantMetadata
		default:
			return errors.New("unexpected decoder destination")
		}
		return nil
	})

	frontMatter, metadata, err := DecodeFrontMatter(decoder)
	require.NoError(t, err)
	require.Equal(t, wantFrontMatter, frontMatter)
	require.Equal(t, wantMetadata, metadata)
	require.Equal(t, 2, decodeCalls)
}

func TestDecodeFrontMatterReturnsDecodeErrors(t *testing.T) {
	for _, failAt := range []int{0, 1} {
		t.Run([]string{"front matter", "metadata"}[failAt], func(t *testing.T) {
			wantErr := errors.New("decoder failed")
			decodeCalls := 0
			decoder := decodeFunc(func(target any) error {
				call := decodeCalls
				decodeCalls++
				if call == failAt {
					return wantErr
				}
				switch value := target.(type) {
				case *FrontMatter:
					value.CLQ.Validation = "released"
				case *map[string]any:
					*value = map[string]any{"title": "example"}
				default:
					return errors.New("unexpected decoder destination")
				}
				return nil
			})

			frontMatter, metadata, err := DecodeFrontMatter(decoder)
			require.ErrorIs(t, err, wantErr)
			require.ErrorContains(t, err, "invalid front matter")
			require.Equal(t, FrontMatter{}, frontMatter)
			require.Nil(t, metadata)
			require.Equal(t, failAt+1, decodeCalls)
		})
	}
}
