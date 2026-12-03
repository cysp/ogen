package integration

import (
	jsonv2 "encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/require"

	api "github.com/ogen-go/ogen/internal/integration/test_naming_extensions"
)

func TestNamingExtensions(t *testing.T) {
	input := `{
	"RenameField": "Field",
	"RefField": {
		"RenameField": "SubField"
	}
}`

	a := require.New(t)
	var p api.Person
	a.NoError(jsonv2.Unmarshal([]byte(input), &p))
	a.Equal(p.Field, "Field")
	a.NotNil(p.Parent)
	a.Equal(p.Parent.Field, "SubField")
}
