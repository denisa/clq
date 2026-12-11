package config

import (
	"testing"

	"github.com/denisa/clq/internal/changelog"
	"github.com/stretchr/testify/require"
)

type testListener struct{}

func (testListener) Enter(changelog.Heading) {}
func (testListener) Exit(changelog.Heading)  {}

func TestConfigOptions(t *testing.T) {
	changeKind, err := changelog.NewChangeKind("")
	require.NoError(t, err)
	listener := testListener{}

	cfg := NewConfig(
		WithChangeKind(changeKind),
		WithListener(listener),
		WithRelease(true),
	)

	require.True(t, cfg.IsRelease())
	require.Same(t, changeKind, cfg.ChangeKind())
	hasListener, actualListener := cfg.Listeners()
	require.True(t, hasListener)
	require.Equal(t, listener, actualListener)
}

func TestConfigDefaults(t *testing.T) {
	cfg := NewConfig()

	require.False(t, cfg.IsRelease())
	require.Nil(t, cfg.ChangeKind())
	hasListener, listener := cfg.Listeners()
	require.False(t, hasListener)
	require.Nil(t, listener)
}
