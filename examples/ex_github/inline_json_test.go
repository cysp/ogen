package api

import (
	json "encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestChecksCreateReqInlineProperties(t *testing.T) {
	// The enclosing schema owns name; the inlined oneOf also retains it in
	// additionalProperties. Updating the Go field must reach the wire once.
	var req ChecksCreateReq
	require.NoError(t, json.Unmarshal([]byte(`{"name":"old","head_sha":"abc","status":"completed","extension":7}`), &req))
	req.Name = "new"
	data, err := json.Marshal(&req)
	require.NoError(t, err)
	require.JSONEq(t, `{"name":"new","head_sha":"abc","status":"completed","extension":7}`, string(data))
}
