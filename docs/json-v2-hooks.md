# Generated JSON v2 streaming methods

Enable `schema/json_v2_hooks` to generate `MarshalJSONTo` and `UnmarshalJSONFrom` for fixed objects whose properties are all required, non-null strings, booleans or ordinary integers. With Go 1.27.4, a caller can use a custom `encoding/json/v2` scalar codec through an ordinary Go slice or a supported ogen named slice. The existing TechEmpower fixture opts in. Its two eligible object types and their named collection gain streaming methods in a generated sibling file. The generator itself still builds with Go 1.26. [Generator feature](../gen/features.go) · [Eligibility](../gen/write.go) · [Generated methods](../internal/integration/techempower/oas_json_v2_gen.go)

## Where the codec runs

The generated methods use `jsontext` for object boundaries and exact OpenAPI property names. They call `jsonv2.MarshalEncode` and `jsonv2.UnmarshalDecode` for each Go field on the caller's encoder or decoder. This lets a caller supply nested type-specific marshalers, unmarshalers or `StringifyNumbers`. A single required-property presence array belongs to each decode call. A zero or existing field value cannot satisfy a missing key. A scalar property rejects explicit null, and the existing default initialization still runs before reading the object. [Template](../gen/_template/json_v2.tmpl) · [Go 1.27 custom marshaling interfaces](https://pkg.go.dev/encoding/json/v2@go1.27.4#MarshalerTo)

A caller can request rejection of unknown properties with `RejectUnknownMembers(true)`. Otherwise the generated decoder skips unknown values unless the schema denies additional properties. A custom hook retains the schema's exact field names even when the caller supplies `MatchCaseInsensitiveNames(true)`. The decoder enforces duplicate-name policy itself. Duplicate keys are rejected by default and the last accepted scalar wins with `AllowDuplicateNames(true)`. Error details and partial receiver state after failure can differ across codecs. Go 1.27's v1 compatibility entry points can select the new methods as well. Tests cover their default behavior for duplicate names, differently cased names, explicit null and ordinary output. [Behavior tests](../internal/integration/techempower/json_hooks_v2_test.go) · [Legacy tests](../internal/integration/techempower/json_hooks_test.go)

The build constraint is `go1.27 && goexperiment.jsonv2`. Go 1.26 and Go 1.27 with `GOEXPERIMENT=nojsonv2` use the existing byte methods. Direct `Encode(*jx.Encoder)` and `Decode(*jx.Decoder)` callers, including generated HTTP code, still use jx. The named `WorldObjects` slice delegates to v2 using its underlying `[]WorldObject` type. A caller’s element and scalar codecs see the same encoder or decoder in either collection. Ogen preserves its non-nullable array contract. It encodes a nil named slice as `[]`, rejects JSON null, and decodes into fresh storage before assigning. A failed element therefore leaves the previous slice and its backing array intact. [Generated HTTP encoder](../internal/integration/techempower/oas_response_encoders_gen.go) · [Go 1.27 release notes](https://go.dev/doc/go1.27#encodingjsonv2)

Only non-nullable named arrays with eligible objects as their direct elements receive these collection methods. Generation excludes custom wire formats, floats, optional/nullable values, consts, tuples, inline or additional-property storage, object property-count checks and fields that would collide with the hook names. Floats require a decision on non-finite values. jx writes null for NaN or infinity, while the default v2 encoder returns an error. Objects embedded in generated aliases are excluded since Go would promote the new methods to the alias. Use the normal CLI `--clean` option when changing generator features in an existing output directory. [Generator selection tests](../gen/json_v2_hooks_test.go) · [jx float writer](https://github.com/go-faster/jx/blob/v1.2.0/w_float_bits.go) · [v2 marshaling rules](https://pkg.go.dev/encoding/json/v2@go1.27.4#Marshal)

## Reproduce

From the repository root, run the fixture's existing go:generate command and the focused checks. The first generation command can run on Go 1.26.0.

```sh
go generate -run techempower ./internal/integration
GOTOOLCHAIN=go1.26.0 go test -p 2 -count=1 ./gen ./internal/integration/techempower
GOTOOLCHAIN=go1.27.4 go test -p 2 -count=1 ./gen ./internal/integration/techempower
GOEXPERIMENT=nojsonv2 GOTOOLCHAIN=go1.27.4 go test -p 2 -count=1 ./internal/integration/techempower
GOTOOLCHAIN=go1.27.4 go test -p 2 ./internal/integration/techempower -run '^$' -bench '^BenchmarkJSONV2Hooks$' -benchmem -cpu=1 -count=5 -benchtime=200ms
```

All three toolchain configurations passed their respective tests. The composition test failed with its original expectations when the ID encoder was changed to write an integer token directly. The ID lost the caller's quoted `#` representation. Regenerating from the template restored the pass. Before the named collection methods were added, the same caller codec passed on `[]WorldObject` in both directions. On `WorldObjects` it wrote unquoted integers and rejected the expected quoted input. The four unchanged assertions passed after generation. [Fixture and benchmark](../internal/integration/techempower/json_hooks_v2_test.go)

## Measurement

Both implementations go through the same `jsonv2.Marshal` and `jsonv2.Unmarshal` APIs with the same two-integer object. The byte-method control forwards to the existing `WorldObject.MarshalJSON` and `UnmarshalJSON` methods. Numbers below are medians of five 200 ms samples on an Apple M5, darwin/arm64, Go 1.27.4, one benchmark CPU.

| Operation | Byte methods, ns/op | Streaming methods, ns/op | Byte methods, B/op and allocs/op | Streaming methods, B/op and allocs/op |
| --- | ---: | ---: | ---: | ---: |
| Marshal | 187.5 | 149.5 | 96 B, 5 allocations | 32 B, 1 allocation |
| Unmarshal | 146.2 | 142.3 | 80 B, 1 allocation | 0 B, 0 allocations |

The measured benefit is nested option propagation and fewer allocations on this model. The decode timing ranges overlapped. Extending coverage to optional wrappers, unions, custom formats or the HTTP codecs requires separate behavior and performance evidence. [Benchmark source](../internal/integration/techempower/json_hooks_v2_test.go)
