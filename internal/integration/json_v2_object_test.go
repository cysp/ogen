package integration

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/sample_api"
)

func TestJSONv2InlineUnknownMembers(t *testing.T) {
	strict := json.RejectUnknownMembers(true)
	for _, tc := range []struct {
		input string
		bad   jsontext.Pointer
	}{
		{`{"inline_discriminator":{"common":"x","kind":"foo","foo":"y"}}`, ""},
		{`{"inline_discriminator":{"common":"x","kind":"foo","other":0}}`, "/inline_discriminator/other"},
		{`{"inline_discriminator":{"common":"x","kind":"foo","bar":"y"}}`, "/inline_discriminator/bar"},
	} {
		var model api.TestInlineOneOf
		err := json.Unmarshal([]byte(tc.input), &model, strict)
		if tc.bad == "" {
			require.NoError(t, err)
			require.Equal(t, "x", model.InlineDiscriminator.Value.Common)
			require.Equal(t, "y", model.InlineDiscriminator.Value.OneOf.InlineOneOfFoo.Foo.Value)
			continue
		}
		var semantic *json.SemanticError
		require.ErrorIs(t, err, json.ErrUnknownName)
		require.ErrorAs(t, err, &semantic)
		require.Equal(t, tc.bad, semantic.JSONPointer)
	}
}

func TestJSONv2OverlappingPatterns(t *testing.T) {
	const input = `{"selector":"variant3","variant3_overlap":"both"}`
	var model api.Issue943Map
	require.NoError(t, json.Unmarshal([]byte(input), &model))
	require.Equal(t, "both", model.Pattern0Props["variant3_overlap"])
	require.Equal(t, "both", model.Pattern1Props["variant3_overlap"])
	data, err := json.Marshal(&model)
	require.NoError(t, err)
	require.JSONEq(t, input, string(data))
}
