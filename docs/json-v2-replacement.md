# A v2-only generated POST operation

The [echo API](../_testdata/json-v2-replacement/openapi.yml) exercises all four JSON body boundaries in a generated client and server. The client sends a Message, the server decodes it and the handler returns a Message. Both ends use Go's encoding/json/v2. The public model has ordinary Go fields and the two v2 methods. Consumers calling Encode, Decode, MarshalJSON or UnmarshalJSON directly would have to migrate. The checked-in generated package has no jx imports. Ogen's existing shared default HTTP error handler still uses jx.

A method-free defined type allows v2 to encode ordinary struct fields. MarshalJSONTo disables OmitZeroStructFields for this all-required schema. Without that override a caller could turn an empty string, zero and false into an empty object that violates the schema. Child value marshalers still apply. UnmarshalJSONFrom delegates to a fresh struct with pointer fields, checks required fields, then assigns the public value. This costs one pointer slot per field and Go can allocate for each present member. An absent or null required member receives the same field-required diagnostic. A semantic decoding failure leaves the destination unchanged inside the method. A value-level reader can discover a framing error after a method has returned. [Generated model codec](../_testdata/json-v2-replacement/api/oas_json_gen.go)

The transport uses strict v2 defaults, including rejection of duplicate member names and invalid UTF-8. Unknown members on the fixture's open object are skipped. Direct model callers can supply v2 options and custom child codecs. For example, MatchCaseInsensitiveNames enables legacy spellings and StringifyNumbers allows a quoted integer. A caller permitting duplicates can supply a null followed by a valid value for the same field, because the required-field check sees the final decoded projection. Go 1.27's encoding/json legacy options accept case variants. These differences matter when interpreting caller-supplied options. [Executable examples](../internal/integration/jsonv2replacement/fixture_test.go)

The buffered server retains raw request bytes for middleware and DecodeBodyError. It marshals before committing the successful status so an invalid response, including a nil value or invalid UTF-8, can still use the configured error handler. A writer failure after commitment carries ErrResponseSent and suppresses a second response. The generated client retains the response-body drain and close lifecycle. [Request decoding](../_testdata/json-v2-replacement/api/oas_request_decoders_gen.go) · [Response encoding](../_testdata/json-v2-replacement/api/oas_response_encoders_gen.go)

## Run it

Use Go 1.27 with its default JSON implementation enabled. The generator still builds on the repository's baseline Go version. The explicit generator feature experimental/json_v2_replacement and a target Go version of at least 1.27 select this output. Go 1.27 with GOEXPERIMENT=nojsonv2 cannot build the generated package. [Fixture configuration](../_testdata/json-v2-replacement/config.yml)

```sh
go generate ./_testdata/json-v2-replacement
go test ./internal/integration/jsonv2replacement ./gen ./cmd/ogen
go test -run '^$' -bench '^BenchmarkMessage$' -benchtime=300ms -count=3 ./internal/integration/jsonv2replacement
```

The integration package participates in `go test ./...` on Go 1.27 or later with JSON v2 enabled. The tests drive the generated client and server together through an in-memory HTTP transport, inspect the raw request and exercise failed reads of invalid JSON, response closure, and errors on each side of header commitment. They also check the method set, field decoding and unsupported input at the public generator entry point.

## Same-schema comparison

On an Apple M5 with Go 1.27.4, three 300 ms samples used the same three-member object, including an int64 above the exact integer range of float64. Both variants called v2.Marshal and v2.Unmarshal. The control generated the same schema with the replacement feature disabled, selecting the existing jx-backed byte methods. The table reports median time, bytes allocated and allocations per operation. The transport is outside these measurements.

| Operation | Existing jx through v2 | Replacement through v2 |
| --- | --- | --- |
| Marshal | 222.3 ns, 192 B, 6 allocations | 183.1 ns, 128 B, 3 allocations |
| Unmarshal | 180.5 ns, 117 B, 3 allocations | 272.7 ns, 88 B, 5 allocations |

To repeat the control in a disposable checkout, remove the feature's enable line from the fixture config, regenerate, then run only BenchmarkMessage with the command above. The ordinary behavior tests assert the replacement's method set. These timings characterize a small flat model on one machine. Direct jx transport throughput, larger models and network latency need separate measurements.

## Scope of the decision

The mode checks resolved IR before the CLI cleans or writes its target. It accepts one buffered application/json POST with a required request and a single HTTP 200 response using the same non-empty flat object. Fields must be required, ordinary non-null strings, booleans or signed integers with simple member names. Parameters, streaming bodies, unions, optional or nullable fields, format adapters, extra models and validation constraints require a larger design. A consumer choosing this mode would accept a generated method-set break and v2 wire defaults. Generalizing it would require a representation for presence-sensitive members, unions and format adapters as well as separate streaming body and error policies. [Scope check](../gen/json_v2_replacement.go) · [Comparison and alternative proposals](https://github.com/cysp/ogen/pull/1)
