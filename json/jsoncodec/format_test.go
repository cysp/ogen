package jsoncodec

import (
	"bytes"
	"encoding/json/jsontext"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestUnixRepresentations(t *testing.T) {
	v := time.Unix(0, -12000000)
	for _, tt := range []struct {
		name   string
		encode func(*jsontext.Encoder, time.Time) error
		decode func(*jsontext.Decoder) (time.Time, error)
		wire   string
		other  string
	}{
		{"number", EncodeUnixMilli, DecodeUnixMilli, "-12", `"-12"`},
		{"string", EncodeStringUnixMilli, DecodeStringUnixMilli, `"-12"`, "-12"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			err := tt.encode(jsontext.NewEncoder(&out), v)
			require.NoError(t, err)
			require.Equal(t, tt.wire, strings.TrimSpace(out.String()))
			decoded, err := tt.decode(jsontext.NewDecoder(strings.NewReader(tt.wire)))
			require.NoError(t, err)
			require.True(t, v.Equal(decoded))
			for _, invalid := range []string{"null", tt.other} {
				_, err := tt.decode(jsontext.NewDecoder(strings.NewReader(invalid)))
				require.Error(t, err, invalid)
			}
		})
	}
}

func TestStringNumber(t *testing.T) {
	const largestUint64 = ^uint64(0)
	var out bytes.Buffer
	err := EncodeStringNumber(jsontext.NewEncoder(&out), largestUint64)
	require.NoError(t, err)
	require.Equal(t, `"18446744073709551615"`, strings.TrimSpace(out.String()))
	decoded, err := DecodeStringNumber[uint64](jsontext.NewDecoder(&out))
	require.NoError(t, err)
	require.Equal(t, largestUint64, decoded)
	for _, invalid := range []string{`"18446744073709551616"`, "null", "42"} {
		_, err := DecodeStringNumber[uint64](jsontext.NewDecoder(strings.NewReader(invalid)))
		require.Error(t, err, invalid)
	}
}
