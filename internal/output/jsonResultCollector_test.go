package output

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestJsonNoOutputDefined(t *testing.T) {
	require.Equal(t, "{}", formatNoOutputDefined(t, "json"))
}

func TestJsonIntroductionHeading(t *testing.T) {
	require.Equal(t, "{\"title\":\"Changelog\"}", formatIntroductionHeading(t, "json"))
}

func TestJsonReleaseHeading(t *testing.T) {
	require.Equal(t, "{\"title\":\"[1.2.3] - 2020-05-16\"}", formatReleaseHeading(t, "json"))
}

func TestJsonChangeHeading(t *testing.T) {
	require.Equal(t, "{\"title\":\"Added\"}", formatChangeHeading(t, "json"))
}

func TestJsonChangeDescription(t *testing.T) {
	require.Equal(t, "foo", formatChangeDescription(t, "json"))
}

func TestJsonLoneArray(t *testing.T) {
	require.Equal(t, "{\"changes\":[\"foo\",\"bar\"]}", formatLoneArray(t, "json"))
}
