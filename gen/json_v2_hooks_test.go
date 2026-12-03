package gen

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ogen-go/ogen"
)

func TestJSONV2HookSelection(t *testing.T) {
	generate := func(t *testing.T, spec *ogen.Spec, features ...Feature) string {
		t.Helper()
		enable := FeatureSet{}
		for _, f := range features {
			require.NoError(t, enable.Enable(f.Name))
		}
		g, err := NewGenerator(spec, Options{Generator: GenerateOptions{Features: &FeatureOptions{Enable: enable}}})
		require.NoError(t, err)
		fs := &recordFS{files: map[string][]byte{}}
		require.NoError(t, g.WriteSource(fs, "api"))
		return string(fs.files["oas_json_v2_gen.go"])
	}

	data, err := os.ReadFile("../_testdata/examples/techempower.json")
	require.NoError(t, err)
	spec, err := ogen.Parse(data)
	require.NoError(t, err)
	require.Empty(t, generate(t, spec))
	source := generate(t, spec, SchemaJSONV2Hooks)
	require.Contains(t, source, "func (s *WorldObject) MarshalJSONTo")
	require.Contains(t, source, "func (s WorldObjects) MarshalJSONTo")
	require.Contains(t, source, "func (s *WorldObjects) UnmarshalJSONFrom")

	// A nullable array needs its own null contract.
	collection := spec.Components.Schemas["WorldObjects"]
	collection.Nullable = true
	require.NotContains(t, generate(t, spec, SchemaJSONV2Hooks), "func (s WorldObjects) MarshalJSONTo")
	collection.Nullable = false

	for _, name := range []string{"MarshalJSONTo", "UnmarshalJSONFrom"} {
		world := spec.Components.Schemas["WorldObject"]
		world.Properties[0].Name = name
		world.Required[0] = name
		source := generate(t, spec, SchemaJSONV2Hooks)
		require.Contains(t, source, "func (s *HelloWorld) MarshalJSONTo")
		require.NotContains(t, source, "func (s *WorldObject)")
		require.NotContains(t, source, "func (s WorldObjects) MarshalJSONTo")
	}

	// jx and v2 encode non-finite floats differently. Keep their existing codec.
	world := spec.Components.Schemas["WorldObject"]
	world.Properties[0] = ogen.Property{Name: "id", Schema: &ogen.Schema{Type: "number", Format: "double"}}
	world.Required[0] = "id"
	require.NotContains(t, generate(t, spec, SchemaJSONV2Hooks), "func (s *WorldObject)")

	// A generated parent must not conceal an unsupported descendant.
	petData, err := os.ReadFile("../_testdata/examples/petstore.yml")
	require.NoError(t, err)
	for _, field := range []*ogen.Schema{
		(&ogen.Schema{Type: "string", Nullable: true}).AsArray(),
		(&ogen.Schema{Type: "string", Format: "date-time"}).AsArray(),
		{Type: "string", Format: "byte"},
		{Type: "object", Properties: ogen.Properties{{Name: "weight", Schema: &ogen.Schema{Type: "number", Format: "double"}}}},
	} {
		petSpec, err := ogen.Parse(petData)
		require.NoError(t, err)
		pet := petSpec.Components.Schemas["Pet"]
		pet.Properties = append(pet.Properties, ogen.Property{Name: "extra", Schema: field})
		source := generate(t, petSpec, SchemaJSONV2Hooks)
		require.NotContains(t, source, "func (s *Pet) MarshalJSONTo")
		require.NotContains(t, source, "func (s Pets) MarshalJSONTo")
	}

	data, err = os.ReadFile("../_testdata/positive/embed_struct_aliases.yml")
	require.NoError(t, err)
	spec, err = ogen.Parse(data)
	require.NoError(t, err)
	spec.Components.Schemas["Pet"].Required = []string{"name", "tag"}
	require.Contains(t, generate(t, spec, SchemaJSONV2Hooks), "func (s *Pet) MarshalJSONTo")
	require.NotContains(t, generate(t, spec, SchemaJSONV2Hooks, SchemaEmbedStructAliases), "func (s *Pet)")
}
