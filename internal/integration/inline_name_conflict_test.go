package integration

import (
	jsonv2 "encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/test_inline_name_conflict"
)

func TestInlineNameConflict(t *testing.T) {
	const input = `{"type":"ap","ap_type":"ap","channels":{"band5":[36,40]}}`

	var v api.Device
	require.NoError(t, jsonv2.Unmarshal([]byte(input), &v))
	require.Equal(t, api.Device{
		Type:     api.DeviceTypeApValue,
		ApType:   api.NewOptDeviceTypeAp(api.DeviceTypeApAp),
		Channels: api.DeviceChannelsInline{"band5": api.DeviceChannels{36, 40}},
	}, v)
	require.NoError(t, v.Validate())

	data, err := jsonv2.Marshal(v)
	require.NoError(t, err)
	require.JSONEq(t, input, string(data))
}
