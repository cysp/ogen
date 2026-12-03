# Migrating the default generated codec to Go JSON v2

This prototype changes what an ordinary invocation of ogen produces. Regenerating the existing Petstore schema replaces its jx encoder, decoder and byte methods with `MarshalJSONTo` and `UnmarshalJSONFrom`. The same change applies to clients, servers, JSON-valued URI parameters and SSE payloads. Previously generated consumers can keep using the legacy runtime package. The source tree and module graph still include jx.

[Petstore model codec](../examples/ex_petstore/oas_json_gen.go) · [HTTP response encoder](../examples/ex_petstore/oas_response_encoders_gen.go) · [Alternative proposals](https://github.com/cysp/ogen/pull/1)

## Consumer migration

Use Go 1.27 or newer with the standard JSON v2 packages enabled. Set the consuming module's Go version before regeneration. Replace calls to the generated `Encode(*jx.Encoder)`, `Decode(*jx.Decoder)`, `MarshalJSON` and `UnmarshalJSON` methods with `jsonv2.Marshal`, `jsonv2.Unmarshal`, or their encoder/decoder variants. Go 1.27's `encoding/json` also discovers the new methods. Generated unconstrained JSON values use `jsontext.Value`. A custom `x-ogen-type` can implement the two native streaming methods. The existing Go-target rule also selects the standard library UUID type at 1.27. Projects that need the previous Go type can explicitly disable `format/stdlib_uuid`.

## Design reviews

1. **Who owns the wire representation?** Ogen knows which properties the schema requires, which may be absent, and which admit null. Reflection on the exported Go fields loses that information for optionals and unions. Keep schema traversal in the generator. Delegate ordinary scalar and model values to v2 on the active encoder or decoder so caller-supplied codecs reach nested fields. Required constant values and use-site formats get their schema spelling. Anonymous arrays enforce the schema per element. An element codec participates in that traversal. A codec registered for the entire anonymous slice is bypassed.
2. **What must survive replacing the transport?** A JSON body contains one complete document. A buffered response can report an encoding error before committing success headers. After a write commits the response, a second error response would corrupt it. The prototype enforces those boundaries for the existing body modes. Model checks cover missing, null, and empty values, reused destinations, inline unions and indexed errors. An operation returning only a Go error can still complete with a successful empty response. Strict decoding of flattened unions recognizes the enclosing fields and the selected variant. When editing a decoded GitHub request, an enclosing named field takes precedence over its stale copy in an inlined additional-properties map. Overlapping schema patterns can both inspect one property, which is emitted once. With strict unknown-member rejection enabled, the generated readers determine which names the active inlined variant owns. This bypasses a caller-supplied decoder for that entire variant. Nested field codecs still participate.

[Model and array tests](../internal/integration/json_v2_array_test.go) · [HTTP commit tests](../internal/integration/response_json_commit_test.go)

## Observable behavior

- Duplicate names and invalid UTF-8 fail with the v2 defaults. The generated HTTP paths use these defaults. Direct callers can pass v2 options when marshaling a model. The generated client and server do not expose a codec-options setting.
- A standalone unset optional encodes as `null`. Inside an object, an unset optional has no member. A present property is decoded according to its schema. A missing required property still reports ogen's `validate.ErrFieldRequired` through the error chain.
- For `type: string, format: float64`, the prototype uses the JSON number grammar inside quotes. The old codec accepted additional Go floating-point spellings such as `"+1"`, `".5"` and `"NaN"`. Consumers of those spellings need a conversion or a different format policy before adoption.
- Union discrimination can require buffering and replaying a value. The generated JSON code still has to implement OpenAPI semantics even with the standard library handling JSON syntax. Choosing this prototype on code size or performance alone needs measurements on the intended schemas.

## Petstore measurement

The benchmark calls the same public `jsonv2.Marshal` and `jsonv2.Unmarshal` functions on both versions of a three-field `Pet`. Marshal returns owned bytes. Unmarshal starts with a fresh destination. These are medians of six 250 ms samples per operation on Go 1.27.4, darwin/arm64, Apple M5, with `GOMAXPROCS=1`.

| Operation | Original generated codec | Native default |
| --- | ---: | ---: |
| Marshal | 239.6 ns, 176 B, 6 allocations | 343.8 ns, 168 B, 8 allocations |
| Unmarshal | 195.0 ns, 144 B, 4 allocations | 284.8 ns, 60 B, 4 allocations |

Both operations took longer on this fixture. Decode allocated fewer bytes. The six caller-codec assertions failed with the original Petstore output, then passed on the regenerated code. Native composition provides a concrete benefit here, with a measurable runtime cost. This benchmark only covers the model. [Petstore tests and benchmark](../examples/ex_petstore/json_v2_test.go)

## Reproduction

Run the root and nested modules with Go 1.27.4. Generated files are a separate commit so the generator changes and each consumer's migration can be inspected independently.

```sh
make generate examples
make test
go -C examples test ./...
go -C examples test ./ex_petstore -run '^$' -bench '^BenchmarkPetJSON$' -benchmem
git diff origin/main HEAD -- examples/ex_petstore/oas_json_gen.go
```
