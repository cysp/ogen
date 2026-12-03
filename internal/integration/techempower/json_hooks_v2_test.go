//go:build go1.27 && goexperiment.jsonv2

package techempower

import (
	"bytes"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ogen-go/ogen/validate"
)

func TestJSONV2Composition(t *testing.T) {
	// A generated legacy byte hook cannot see these overrides on a nested int64.
	marshal := jsonv2.WithMarshalers(jsonv2.MarshalToFunc(func(e *jsontext.Encoder, n int64) error {
		return e.WriteToken(jsontext.String(fmt.Sprintf("#%d", n)))
	}))
	unmarshal := jsonv2.WithUnmarshalers(jsonv2.UnmarshalFromFunc(func(d *jsontext.Decoder, n *int64) error {
		token, err := d.ReadToken()
		if err != nil {
			return err
		}
		s, ok := strings.CutPrefix(token.String(), "#")
		if !ok {
			return errors.New("missing # prefix")
		}
		*n, err = strconv.ParseInt(s, 10, 64)
		return err
	}))

	worlds := []WorldObject{{ID: math.MinInt64, RandomNumber: math.MaxInt64}, {ID: 7}}
	const wire = `[{"id":"#-9223372036854775808","randomNumber":"#9223372036854775807"},{"id":"#7","randomNumber":"#0"}]`
	for _, tc := range []struct {
		name  string
		value any
	}{
		{"ordinary", worlds},
		{"named", WorldObjects(worlds)},
	} {
		t.Run(tc.name+"/encode", func(t *testing.T) {
			var buf bytes.Buffer
			require.NoError(t, jsonv2.MarshalWrite(&buf, tc.value, marshal))
			require.Equal(t, wire, buf.String())
		})
	}
	t.Run("ordinary/decode", func(t *testing.T) {
		var got []WorldObject
		require.NoError(t, jsonv2.UnmarshalRead(strings.NewReader(wire), &got, unmarshal))
		require.Equal(t, worlds, got)
	})
	t.Run("named/decode", func(t *testing.T) {
		var got WorldObjects
		require.NoError(t, jsonv2.UnmarshalRead(strings.NewReader(wire), &got, unmarshal))
		require.Equal(t, WorldObjects(worlds), got)
	})
}

func TestJSONV2Collection(t *testing.T) {
	// A nil Go slice represents an empty, non-nullable OpenAPI array. Keep the
	// option available to codecs further down the document.
	var nilWorlds WorldObjects
	data, err := jsonv2.Marshal(nilWorlds, jsonv2.FormatNilSliceAsNull(true))
	require.NoError(t, err)
	require.Equal(t, "[]", string(data))
	element := jsonv2.WithMarshalers(jsonv2.MarshalToFunc(func(e *jsontext.Encoder, _ WorldObject) error {
		return jsonv2.MarshalEncode(e, []string(nil))
	}))
	for _, src := range []any{[]WorldObject{{}}, WorldObjects{{}}} {
		data, err := jsonv2.Marshal(src, element, jsonv2.FormatNilSliceAsNull(true))
		require.NoError(t, err)
		require.Equal(t, "[null]", string(data))
	}

	// A failed later element must leave the original slice and its backing
	// array untouched, including any references held by the caller.
	original := WorldObjects{{ID: 33}, {ID: 44}}
	dst := original
	bad := `[{"id":1,"randomNumber":2},{"id":3}]`
	var missing *validate.Error
	require.ErrorAs(t, jsonv2.Unmarshal([]byte(bad), &dst), &missing)
	require.Equal(t, []validate.FieldError{{Name: "randomNumber", Error: validate.ErrFieldRequired}}, missing.Fields)
	require.Error(t, jsonv2.Unmarshal([]byte("null"), &dst))
	require.Equal(t, WorldObjects{{ID: 33}, {ID: 44}}, original)
	require.Len(t, dst, 2)
	require.Same(t, &original[0], &dst[0])

	require.NoError(t, jsonv2.Unmarshal([]byte("[]"), &dst))
	require.NotNil(t, dst)
	require.Empty(t, dst)
}

func TestJSONV2Schema(t *testing.T) {
	var w WorldObject
	input := []byte(`{"before":{"deep":[false,null]},"id":-9,"randomNumber":3}`)
	require.NoError(t, jsonv2.Unmarshal(input, &w))
	require.Equal(t, WorldObject{ID: -9, RandomNumber: 3}, w)
	require.ErrorIs(t, jsonv2.Unmarshal(input, &w, jsonv2.RejectUnknownMembers(true)), jsonv2.ErrUnknownName)

	// The receiver is populated, but required presence is local to each value.
	err := jsonv2.Unmarshal([]byte(`{}`), &w)
	var missing *validate.Error
	require.ErrorAs(t, err, &missing)
	require.Equal(t, []validate.FieldError{
		{Name: "id", Error: validate.ErrFieldRequired},
		{Name: "randomNumber", Error: validate.ErrFieldRequired},
	}, missing.Fields)
	for _, raw := range []string{
		`null`, `[]`, `{"id":null,"randomNumber":1}`,
		`{"id":9223372036854775808,"randomNumber":1}`, `{"id":1.5,"randomNumber":1}`,
		`{"id":1,"randomNumber":2} {}`, `{"id":1,"nested":[`,
	} {
		require.Error(t, jsonv2.Unmarshal([]byte(raw), &w), raw)
	}
	require.Error(t, jsonv2.Unmarshal([]byte(`{"ID":1,"randomNumber":2}`), &w, jsonv2.MatchCaseInsensitiveNames(true)))

	duplicate := []byte(`{"id":1,"id":2,"randomNumber":3}`)
	require.Error(t, jsonv2.Unmarshal(duplicate, &w))
	require.NoError(t, jsonv2.Unmarshal(duplicate, &w, jsontext.AllowDuplicateNames(true)))
	require.Equal(t, WorldObject{ID: 2, RandomNumber: 3}, w)

	raw, err := jsonv2.Marshal(&w, jsonv2.StringifyNumbers(true))
	require.NoError(t, err)
	require.Equal(t, `{"id":"2","randomNumber":"3"}`, string(raw))
	w = WorldObject{}
	require.NoError(t, jsonv2.Unmarshal(raw, &w, jsonv2.StringifyNumbers(true)))
	require.Equal(t, WorldObject{ID: 2, RandomNumber: 3}, w)

	hello := HelloWorld{Message: "old"}
	require.ErrorAs(t, jsonv2.Unmarshal([]byte(`{}`), &hello), &missing)
	require.Equal(t, "Hello, World!", hello.Message)
}

// byteWorld exposes exactly the methods a WorldObject had before the prototype.
type byteWorld WorldObject

func (w *byteWorld) MarshalJSON() ([]byte, error) { return (*WorldObject)(w).MarshalJSON() }
func (w *byteWorld) UnmarshalJSON(p []byte) error { return (*WorldObject)(w).UnmarshalJSON(p) }

func BenchmarkJSONV2Hooks(b *testing.B) {
	w := WorldObject{ID: 17, RandomNumber: 42}
	for _, tc := range []struct {
		name  string
		model any
	}{
		{"byte", (*byteWorld)(&w)},
		{"stream", &w},
	} {
		b.Run(tc.name+"/marshal", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := jsonv2.Marshal(tc.model); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(tc.name+"/unmarshal", func(b *testing.B) {
			b.ReportAllocs()
			p := []byte(`{"id":17,"randomNumber":42}`)
			for b.Loop() {
				if err := jsonv2.Unmarshal(p, tc.model); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
