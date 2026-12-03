package integration

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/sample_api"
)

func TestJSONv2ArrayElementCodec(t *testing.T) {
	marshal := json.WithMarshalers(json.MarshalToFunc(func(e *jsontext.Encoder, s string) error {
		return e.WriteToken(jsontext.String("wire:" + s))
	}))
	unmarshal := json.WithUnmarshalers(json.UnmarshalFromFunc(func(d *jsontext.Decoder, dst *string) error {
		token, err := d.ReadToken()
		if err != nil {
			return err
		}
		s, ok := strings.CutPrefix(token.String(), "wire:")
		if !ok {
			return fmt.Errorf("missing wire prefix")
		}
		*dst = s
		return nil
	}))

	values := []string{"a", "b"}
	for _, tc := range []struct {
		field string
		model api.Issue1461
	}{
		{"requiredTest", api.Issue1461{RequiredTest: api.NewOptIssue1461RequiredTest(api.Issue1461RequiredTest{Banana: values})}},
		{"optionalTest", api.Issue1461{OptionalTest: api.NewOptIssue1461OptionalTest(api.Issue1461OptionalTest{Banana: values})}},
		{"nullableTest", api.Issue1461{NullableTest: api.NewOptIssue1461NullableTest(api.Issue1461NullableTest{Banana: values})}},
		{"nullableOptionalTest", api.Issue1461{NullableOptionalTest: api.NewOptIssue1461NullableOptionalTest(api.Issue1461NullableOptionalTest{Banana: api.NewOptNilStringArray(values)})}},
	} {
		t.Run(tc.field, func(t *testing.T) {
			wire := fmt.Sprintf(`{%q:{"banana":["wire:a","wire:b"]}}`, tc.field)
			data, err := json.Marshal(&tc.model, marshal)
			require.NoError(t, err)
			require.JSONEq(t, wire, string(data))

			var got api.Issue1461
			require.NoError(t, json.Unmarshal([]byte(wire), &got, unmarshal))
			require.Equal(t, tc.model, got)

			bad := fmt.Sprintf(`{%q:{"banana":["a",null]}}`, tc.field)
			var semantic *json.SemanticError
			require.ErrorAs(t, json.Unmarshal([]byte(bad), &got), &semantic)
			require.Equal(t, jsontext.Pointer("/"+tc.field+"/banana/1"), semantic.JSONPointer)
		})
	}
}

func TestJSONv2PresentOptionalRejectsNull(t *testing.T) {
	var got api.Issue1461
	require.Error(t, json.Unmarshal([]byte(`{"requiredTest":null}`), &got))
}
