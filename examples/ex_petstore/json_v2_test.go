package api

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPetCodecComposition(t *testing.T) {
	marshal := jsonv2.WithMarshalers(jsonv2.JoinMarshalers(
		jsonv2.MarshalToFunc(func(e *jsontext.Encoder, id int64) error {
			return e.WriteToken(jsontext.String(strconv.FormatInt(id, 16)))
		}),
		jsonv2.MarshalToFunc(func(e *jsontext.Encoder, s string) error {
			return e.WriteToken(jsontext.String(strings.ToUpper(s)))
		}),
	))
	unmarshal := jsonv2.WithUnmarshalers(jsonv2.JoinUnmarshalers(
		jsonv2.UnmarshalFromFunc(func(d *jsontext.Decoder, dst *int64) error {
			v, err := d.ReadToken()
			if err != nil {
				return err
			}
			*dst, err = strconv.ParseInt(v.String(), 16, 64)
			return err
		}),
		jsonv2.UnmarshalFromFunc(func(d *jsontext.Decoder, dst *string) error {
			v, err := d.ReadToken()
			if err != nil {
				return err
			}
			*dst += strings.ToLower(v.String())
			return nil
		}),
	))

	pet := Pet{ID: 42, Name: "spot", Tag: NewOptString("hound")}
	const wire = `{"id":"2a","name":"SPOT","tag":"HOUND"}`
	for _, tc := range []struct {
		name                string
		source, destination any
		wire                string
	}{
		{"Pet", &pet, &Pet{Tag: NewOptString("old")}, wire},
		{"slice", &[]Pet{pet}, new([]Pet), "[" + wire + "]"},
		{"Pets", &Pets{pet}, new(Pets), "[" + wire + "]"},
	} {
		t.Run(tc.name+"/marshal", func(t *testing.T) {
			data, err := jsonv2.Marshal(tc.source, marshal)
			require.NoError(t, err)
			require.Equal(t, tc.wire, string(data))
		})
		t.Run(tc.name+"/unmarshal", func(t *testing.T) {
			require.NoError(t, jsonv2.Unmarshal([]byte(tc.wire), tc.destination, unmarshal))
			require.Equal(t, tc.source, tc.destination)
		})
	}
}

func BenchmarkPetJSON(b *testing.B) {
	pet := Pet{ID: 42, Name: "spot", Tag: NewOptString("hound")}
	wire := []byte(`{"id":42,"name":"spot","tag":"hound"}`)
	b.Run("Marshal", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := jsonv2.Marshal(&pet); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Unmarshal", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			var got Pet
			if err := jsonv2.Unmarshal(wire, &got); err != nil {
				b.Fatal(err)
			}
		}
	})
}
