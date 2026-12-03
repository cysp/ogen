package integration

import (
	jsonv2 "encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/test_recursive_nullable_allof"
)

func TestRecursiveNullableAllOf(t *testing.T) {
	for _, tt := range []struct {
		name   string
		input  string
		output string
		check  func(t *testing.T, v api.Error)
	}{
		// Nil pointer is null, so omitted field is encoded as null.
		{"Omitted", `{"code":"a"}`, `{"code":"a","cause":null}`, func(t *testing.T, v api.Error) {
			require.Nil(t, v.Cause)
		}},
		{"Null", `{"code":"a","cause":null}`, "", func(t *testing.T, v api.Error) {
			require.Nil(t, v.Cause)
		}},
		{"Nested", `{"code":"a","cause":{"code":"b","cause":null}}`, "", func(t *testing.T, v api.Error) {
			require.NotNil(t, v.Cause)
			cause, ok := v.Cause.Get()
			require.True(t, ok)
			require.Equal(t, "b", cause.Code.Value)
			require.Nil(t, cause.Cause)
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var v api.Error
			require.NoError(t, jsonv2.Unmarshal([]byte(tt.input), &v))
			tt.check(t, v)

			want := tt.output
			if want == "" {
				want = tt.input
			}
			data, err := jsonv2.Marshal(v)
			require.NoError(t, err)
			require.JSONEq(t, want, string(data))
		})
	}
}
