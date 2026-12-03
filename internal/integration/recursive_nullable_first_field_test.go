package integration

import (
	jsonv2 "encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/test_recursive_nullable_first_field"
)

func TestRecursiveNullableFirstField(t *testing.T) {
	for _, tt := range []struct {
		name  string
		input string
		value api.Holder
	}{
		{"Empty", `{}`, api.Holder{}},
		{"Null", `{"node":{"next":null,"name":"a"}}`, api.Holder{
			Node: api.NewOptNode(api.Node{Name: api.NewOptString("a")}),
		}},
		{"Nested", `{"node":{"next":{"next":null,"name":"b"},"name":"a"}}`, api.Holder{
			Node: api.NewOptNode(api.Node{
				Next: &api.OptNode{Value: api.Node{Name: api.NewOptString("b")}, Set: true},
				Name: api.NewOptString("a"),
			}),
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var got api.Holder
			require.NoError(t, jsonv2.Unmarshal([]byte(tt.input), &got))
			require.Equal(t, tt.value, got)

			data, err := jsonv2.Marshal(got)
			require.NoError(t, err)
			require.JSONEq(t, tt.input, string(data))
		})
	}
}
