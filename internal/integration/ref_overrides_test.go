package integration

import (
	jsonv2 "encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/require"

	refoverrides "github.com/ogen-go/ogen/internal/integration/test_ref_overrides"
)

func TestRefOverrides(t *testing.T) {
	r := refoverrides.TestOK{}
	require.NoError(t, jsonv2.Unmarshal([]byte(`{}`), &r))
	require.True(t, r.First.Set)
	require.True(t, r.Second.Set)
	require.Equal(t, refoverrides.Str("first"), r.First.Value)
	require.Equal(t, refoverrides.Str("second"), r.Second.Value)
	require.False(t, r.Third.Set)

	r = refoverrides.TestOK{}
	require.NoError(t, jsonv2.Unmarshal([]byte(`{"first": "foo", "second": "bar"}`), &r))
	require.Equal(t, refoverrides.Str("foo"), r.First.Value)
	require.Equal(t, refoverrides.Str("bar"), r.Second.Value)
}
