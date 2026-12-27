package changelog

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMarshal(t *testing.T) {
	ck, _ := NewChangeKind("")
	val, err := json.Marshal(ck)
	require.NoError(t, err)
	require.JSONEq(t, `[
		{"name":"Added", "increment":"major"},
		{"name":"Removed", "increment":"major"},
		{"name":"Changed", "increment":"minor"},
		{"name":"Deprecated", "increment":"minor"},
		{"name":"Fixed", "increment":"patch"},
		{"name":"Security", "increment":"patch"}
		]`, string(val))
}

func TestUnmarshal(t *testing.T) {
	c := &ChangeKind{changes: make(changeKindToConfig)}
	err := json.Unmarshal([]byte(`[
		{"name":"Added", "increment":"major"},
		{"name":"Fixed", "increment":"patch"}
		]`), c)
	require.NoError(t, err)
	require.Equal(t, "Added, Fixed", c.keysOf())
}

func TestUnmarshalIllegalJson(t *testing.T) {
	c := &ChangeKind{changes: make(changeKindToConfig)}
	err := json.Unmarshal([]byte(`{"name":"Added", "increment":"major"}`), c)
	require.Error(t, err)
}

func TestUnmarshalIllegalArgument(t *testing.T) {
	c := &ChangeKind{changes: make(changeKindToConfig)}
	err := json.Unmarshal([]byte(`[
		{"name":"Added", "increment":"Major"},
		{"name":"Fixed", "increment":"Patch"}
		]`), c)
	require.Error(t, err)
}

func TestCanonicalKindOrder(t *testing.T) {
	c := &ChangeKind{changes: make(changeKindToConfig)}
	input := `[
		{"name":"Alpha","increment":"patch"},
		{"name":"Zulu","increment":"major"},
		{"name":"Omega","increment":"major"},
		{"name":"Beta","increment":"minor"}
	]`
	require.NoError(t, json.Unmarshal([]byte(input), c))
	require.Equal(t, "Omega, Zulu, Beta, Alpha", c.keysOf())
	result, err := json.Marshal(c)
	require.NoError(t, err)
	require.JSONEq(t, `[
		{"name":"Omega","increment":"major"},
		{"name":"Zulu","increment":"major"},
		{"name":"Beta","increment":"minor"},
		{"name":"Alpha","increment":"patch"}
	]`, string(result))
}
