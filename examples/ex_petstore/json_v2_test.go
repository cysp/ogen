//go:build go1.27 && goexperiment.jsonv2

package api

import (
	"encoding/json"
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

func TestPetTagPresence(t *testing.T) {
	const absent = `{"id":0,"name":""}`
	const empty = `{"id":0,"name":"","tag":""}`
	for _, tc := range []struct {
		name   string
		encode func(*Pet) ([]byte, error)
		decode func([]byte, *Pet) error
	}{
		{"v2", func(p *Pet) ([]byte, error) { return jsonv2.Marshal(p) }, func(b []byte, p *Pet) error { return jsonv2.Unmarshal(b, p) }},
		{"v1", func(p *Pet) ([]byte, error) { return json.Marshal(p) }, func(b []byte, p *Pet) error { return json.Unmarshal(b, p) }},
		{"jx", (*Pet).MarshalJSON, func(b []byte, p *Pet) error { return p.UnmarshalJSON(b) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var p Pet
			require.NoError(t, tc.decode([]byte(absent), &p))
			require.False(t, p.Tag.Set)
			data, err := tc.encode(&p)
			require.NoError(t, err)
			require.Equal(t, absent, string(data))

			p.Tag.SetTo("previous")
			require.NoError(t, tc.decode([]byte(absent), &p))
			require.Equal(t, NewOptString("previous"), p.Tag)
			require.NoError(t, tc.decode([]byte(empty), &p))
			require.Equal(t, NewOptString(""), p.Tag)
			data, err = tc.encode(&p)
			require.NoError(t, err)
			require.Equal(t, empty, string(data))

			p.Tag.SetTo("previous")
			require.Error(t, tc.decode([]byte(`{"id":0,"name":"","tag":null}`), &p))
			require.Equal(t, NewOptString(""), p.Tag)
			require.Error(t, tc.decode([]byte(`{"id":0,"tag":"present"}`), &p))
			require.Error(t, tc.decode([]byte(`{"name":"","tag":"present"}`), &p))
		})
	}
}
