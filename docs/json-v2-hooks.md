# Generated JSON v2 streaming methods

Enable `schema/json_v2_hooks` to generate native Go 1.27 JSON v2 methods for supported fixed objects and their named collections. A caller's codec can reach the required `Pet.ID`, optional `Pet.Tag.Value` and individual elements of supported array properties. The generator still builds with Go 1.26. [Eligibility](../gen/json_v2.go) · [Generated Petstore codec](../examples/ex_petstore/oas_json_v2_gen.go)

## Where the codec runs

The generated parent writes object delimiters and property names with jsontext. Ogen owns requiredness, presence and nullability. The caller's encoder or decoder handles a present scalar or supported nested object. This includes custom marshalers, unmarshalers and `StringifyNumbers`. An omitted optional field preserves its old value on a reused receiver. A present optional wrapper resets before its child decoder runs. Direct calls on standalone optional wrappers still use their byte methods. [Template](../gen/_template/json_v2.tmpl) · [Petstore tests](../examples/ex_petstore/json_v2_test.go)

The Petstore tests use identical wire expectations for `Pet`, `[]Pet` and `Pets`. On the preceding prototype, all three wrote a numeric ID and all three rejected the caller's quoted ID. After regeneration, all six checks passed. Omitted tags, explicit empty strings, rejected nulls and required zero values are checked independently of the custom round trip.

Issue1461 exposes four meanings for a slice field. The generated parent emits an absent property, an explicit null or an array according to the schema and the wrapper state. Once it emits an array, the codec delegates each element to v2. A caller's codec registered for an entire anonymous slice field is bypassed at this boundary. Checking each element prevents the default v2 scalar decoder from accepting a null string element. The generated validator continues to enforce `minItems` after successful decoding. A filtered fixture uses the existing OpenAPI operation and the same schema as the legacy integration cases. [Presence and element-codec tests](../internal/integration/test_json_v2_presence/presence_test.go) · [Validation cases](../internal/integration/validate_test.go)

A named non-nullable array of eligible objects, such as `Pets`, delegates to v2 using its underlying slice type. Its nil value encodes as `[]`, JSON null is rejected, and decoding a later invalid element leaves the original slice and backing array intact. [Named collection tests](../internal/integration/techempower/json_hooks_v2_test.go)

A new per-call presence check enforces required members even on a populated receiver. Exact OpenAPI field names apply under `MatchCaseInsensitiveNames(true)`. Unknown names are skipped unless the schema or `RejectUnknownMembers(true)` forbids them. The decoder rejects duplicates by default. Allowed duplicates are processed in input order. Go 1.27 v1 calls can also reach the new methods. [Compatibility tests](../internal/integration/techempower/json_hooks_test.go)

The build constraint is `go1.27 && goexperiment.jsonv2`. Go 1.26 and the Go 1.27 JSON v2 opt-out use the existing byte methods. Generated HTTP bodies still use jx. Objects that require custom wire formats, floating-point handling, tuples, additional-property storage, unsupported children or conflicting method names keep their previous codecs. Embedded aliases also constrain eligibility because Go promotes methods. Use the CLI's `--clean` option when changing features in an existing output directory. [Generator selection tests](../gen/json_v2_hooks_test.go) · [Generated HTTP path](../examples/ex_petstore/oas_response_encoders_gen.go)

With each fixture’s normal config plus the feature, native methods were generated for 3 of 3 TechEmpower types with byte methods, 2 of 4 Petstore types, and 27 of 146 sample API types. Before this extension the same counts were 3, 0 and 10. The broad sample package is a temporary coverage check. Only the filtered Issue1461 fixture opts in as part of normal integration generation.

## Reproduce

Run the fixture generators from the repository root. The examples module has its own tests.

```sh
go generate -run 'techempower|json_v2_presence' ./internal/integration
(cd examples && go generate -run 'ex_petstore ' .)
GOTOOLCHAIN=go1.27.4 go test ./gen ./internal/integration/techempower ./internal/integration/test_json_v2_presence
(cd examples && GOTOOLCHAIN=go1.27.4 go test ./ex_petstore)
```

The original TechEmpower collection test also demonstrated the regression with unchanged expectations. The ordinary slice initially passed while the named slice wrote plain integers and rejected quoted input. Both passed after collection hooks were added. [Fixture and benchmark](../internal/integration/techempower/json_hooks_v2_test.go)

## Measurement

Both implementations go through the same `jsonv2.Marshal` and `jsonv2.Unmarshal` APIs with the same two-integer object. The byte-method control forwards to the existing `WorldObject.MarshalJSON` and `UnmarshalJSON` methods. The original named-collection prototype at `33dbc35d` recorded the following medians of five 200 ms samples on an Apple M5, darwin/arm64, Go 1.27.4, one benchmark CPU.

| Operation | Byte methods, ns/op | Streaming methods, ns/op | Byte methods, B/op and allocs/op | Streaming methods, B/op and allocs/op |
| --- | ---: | ---: | ---: | ---: |
| Marshal | 187.5 | 149.5 | 96 B, 5 allocations | 32 B, 1 allocation |
| Unmarshal | 146.2 | 142.3 | 80 B, 1 allocation | 0 B, 0 allocations |

The measured benefit is nested option propagation and fewer allocations on this model. The decode timing ranges overlapped. The Petstore and presence checks above establish behavior. This table measures the earlier two-integer model. [Benchmark source](../internal/integration/techempower/json_hooks_v2_test.go)
