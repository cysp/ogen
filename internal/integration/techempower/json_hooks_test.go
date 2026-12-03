package techempower

import (
	"encoding/json"
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/require"
)

func TestLegacyJSONHooks(t *testing.T) {
	data := []byte(`{"id":1,"id":2,"randomNumber":3}`)
	want := WorldObject{ID: 2, RandomNumber: 3}

	var v WorldObject
	require.NoError(t, json.Unmarshal(data, &v))
	require.Equal(t, want, v)
	require.Error(t, json.Unmarshal([]byte(`{"id":null,"randomNumber":3}`), &v))
	require.Error(t, json.Unmarshal([]byte(`{"ID":4,"randomNumber":3}`), &v))

	var direct WorldObject
	require.NoError(t, direct.Decode(jx.DecodeBytes(data)))
	require.Equal(t, want, direct)
	var e jx.Encoder
	direct.Encode(&e)
	require.Equal(t, `{"id":2,"randomNumber":3}`, string(e.Bytes()))
	std, err := json.Marshal(&direct)
	require.NoError(t, err)
	require.Equal(t, e.Bytes(), std)
}
