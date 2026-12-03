//go:build go1.27 && goexperiment.jsonv2

package api

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/require"
)

func TestArrayPresence(t *testing.T) {
	for _, tc := range []struct {
		wire  string
		valid bool // The schema requires at least two elements in a present array.
	}{
		{`{}`, true},
		{`{"requiredTest":{"banana":[]}}`, false},
		{`{"optionalTest":{}}`, true},
		{`{"optionalTest":{"banana":[]}}`, false},
		{`{"nullableTest":{"banana":null}}`, true},
		{`{"nullableTest":{"banana":[]}}`, false},
		{`{"nullableOptionalTest":{}}`, true},
		{`{"nullableOptionalTest":{"banana":null}}`, true},
		{`{"nullableOptionalTest":{"banana":[]}}`, false},
	} {
		t.Run(tc.wire, func(t *testing.T) {
			var legacy, got Issue1461
			require.NoError(t, legacy.Decode(jx.DecodeStr(tc.wire)))
			require.NoError(t, jsonv2.Unmarshal([]byte(tc.wire), &got))
			require.Equal(t, legacy, got)
			if tc.valid {
				require.NoError(t, got.Validate())
			} else {
				require.Error(t, got.Validate())
			}
			encoded, err := jsonv2.Marshal(&got, jsonv2.OmitZeroStructFields(true), jsonv2.FormatNilSliceAsNull(true))
			require.NoError(t, err)
			require.Equal(t, tc.wire, string(encoded))
		})
	}

	// Presence and nullability come from the schema even when all Go slices are nil.
	zero := Issue1461{
		RequiredTest:         NewOptIssue1461RequiredTest(Issue1461RequiredTest{}),
		OptionalTest:         NewOptIssue1461OptionalTest(Issue1461OptionalTest{}),
		NullableTest:         NewOptIssue1461NullableTest(Issue1461NullableTest{}),
		NullableOptionalTest: NewOptIssue1461NullableOptionalTest(Issue1461NullableOptionalTest{Banana: NewOptNilStringArray(nil)}),
	}
	const wire = `{"requiredTest":{"banana":[]},"optionalTest":{},"nullableTest":{"banana":null},"nullableOptionalTest":{"banana":[]}}`
	encoded, err := jsonv2.Marshal(&zero, jsonv2.OmitZeroStructFields(true), jsonv2.FormatNilSliceAsNull(true))
	require.NoError(t, err)
	require.Equal(t, wire, string(encoded))

	for _, bad := range []string{
		`{"requiredTest":{}}`, `{"nullableTest":{}}`,
		`{"requiredTest":{"banana":null}}`, `{"optionalTest":{"banana":null}}`,
		`{"requiredTest":null}`,
	} {
		t.Run(bad, func(t *testing.T) {
			var got Issue1461
			require.Error(t, jsonv2.Unmarshal([]byte(bad), &got))
		})
	}
}

func TestReusedArrayPresence(t *testing.T) {
	old := NewOptIssue1461OptionalTest(Issue1461OptionalTest{Banana: []string{"a", "b"}})
	got := Issue1461{OptionalTest: old}
	require.NoError(t, jsonv2.Unmarshal([]byte(`{}`), &got))
	require.Equal(t, old, got.OptionalTest)
	require.NoError(t, jsonv2.Unmarshal([]byte(`{"optionalTest":{}}`), &got))
	require.Equal(t, NewOptIssue1461OptionalTest(Issue1461OptionalTest{}), got.OptionalTest)
}

func TestArrayElementCodec(t *testing.T) {
	marshal := jsonv2.WithMarshalers(jsonv2.MarshalToFunc(func(e *jsontext.Encoder, s string) error {
		return e.WriteToken(jsontext.String("wire:" + s))
	}))
	unmarshal := jsonv2.WithUnmarshalers(jsonv2.UnmarshalFromFunc(func(d *jsontext.Decoder, dst *string) error {
		token, err := d.ReadToken()
		if err != nil {
			return err
		}
		s, ok := strings.CutPrefix(token.String(), "wire:")
		if !ok {
			return errors.New("missing wire prefix")
		}
		*dst = s
		return nil
	}))

	for _, field := range []string{"requiredTest", "optionalTest", "nullableTest", "nullableOptionalTest"} {
		t.Run(field, func(t *testing.T) {
			ordinary := fmt.Sprintf(`{"%s":{"banana":["a","b"]}}`, field)
			wire := fmt.Sprintf(`{"%s":{"banana":["wire:a","wire:b"]}}`, field)
			var want Issue1461
			require.NoError(t, want.Decode(jx.DecodeStr(ordinary)))
			t.Run("encode", func(t *testing.T) {
				data, err := jsonv2.Marshal(&want, marshal)
				require.NoError(t, err)
				require.Equal(t, wire, string(data))
			})
			t.Run("decode", func(t *testing.T) {
				var got Issue1461
				require.NoError(t, jsonv2.Unmarshal([]byte(wire), &got, unmarshal))
				require.Equal(t, want, got)
			})
			t.Run("null element", func(t *testing.T) {
				var got Issue1461
				bad := fmt.Sprintf(`{"%s":{"banana":["ok",null]}}`, field)
				require.Error(t, got.Decode(jx.DecodeStr(bad)))
				var semantic *jsonv2.SemanticError
				require.ErrorAs(t, jsonv2.Unmarshal([]byte(bad), &got), &semantic)
				require.Equal(t, jsontext.Pointer("/"+field+"/banana/1"), semantic.JSONPointer)
			})
		})
	}
}
