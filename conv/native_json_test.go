package conv_test

import (
	"encoding/json/jsontext"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ogen-go/ogen/_testdata/testtypes"
	"github.com/ogen-go/ogen/conv"
)

type failingJSON struct{}

var errMarshal = errors.New("failed to encode test value")

func (*failingJSON) MarshalJSONTo(*jsontext.Encoder) error { return errMarshal }

func TestNativeURI(t *testing.T) {
	const control = "\x01\n"
	encoded, err := conv.StringNativeToString(testtypes.StringOgen{Value: control})
	require.NoError(t, err)
	require.Equal(t, control, encoded)
	decoded, err := conv.ToStringNative[testtypes.StringOgen](encoded)
	require.NoError(t, err)
	require.Equal(t, control, decoded.Value)

	_, err = conv.NativeToString(failingJSON{})
	require.ErrorIs(t, err, errMarshal)
	_, err = conv.StringNativeToString(failingJSON{})
	require.ErrorIs(t, err, errMarshal)
}
