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

	worlds := []WorldObject{{ID: math.MinInt64, RandomNumber: math.MaxInt64}}
	var buf bytes.Buffer
	require.NoError(t, jsonv2.MarshalWrite(&buf, worlds, marshal))
	require.Equal(t, `[{"id":"#-9223372036854775808","randomNumber":"#9223372036854775807"}]`, buf.String())
	var got []WorldObject
	require.NoError(t, jsonv2.UnmarshalRead(&buf, &got, unmarshal))
	require.Equal(t, worlds, got)

	// WorldObjects is an ogen alias with its own byte hooks. Its child objects
	// remain opaque when the alias is the outer value.
	_, native := any(new(WorldObjects)).(jsonv2.MarshalerTo)
	require.False(t, native)
	raw, err := jsonv2.Marshal((*WorldObjects)(&worlds), marshal)
	require.NoError(t, err)
	require.Equal(t, `[{"id":-9223372036854775808,"randomNumber":9223372036854775807}]`, string(raw))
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
