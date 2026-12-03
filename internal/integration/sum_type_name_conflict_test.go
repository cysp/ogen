package integration

import (
	jsonv2 "encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/test_sum_type_name_conflict"
)

func TestSumTypeNameConflict(t *testing.T) {
	for _, tt := range []struct {
		input string
		typ   api.FooType2
	}{
		{`{"type":"A","x":"foo"}`, api.AFoo},
		{`{"type":"B","y":1}`, api.BFoo},
	} {
		t.Run(tt.input, func(t *testing.T) {
			var v api.Foo
			require.NoError(t, jsonv2.Unmarshal([]byte(tt.input), &v))
			require.Equal(t, tt.typ, v.Type)

			data, err := jsonv2.Marshal(v)
			require.NoError(t, err)
			require.JSONEq(t, tt.input, string(data))
		})
	}
}
