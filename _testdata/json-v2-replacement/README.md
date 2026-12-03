# Generated POST client and server comparison

The two commits on `explore/json-v2-replacement-diff` show the generated package before and after enabling the JSON v2 backend from [draft PR #3](https://github.com/cysp/ogen/pull/3). The first commit adds the jx output. Its immediate successor replaces only generated Go files. Both runs use the same [OpenAPI document](openapi.yml), package name, target Go version of 1.27, and disabled OpenTelemetry. The [jx configuration](jx.yml) and [v2 configuration](v2.yml) differ by one enabled feature.

The replacement adds a Go 1.27 build constraint to all 15 generated files. That accounts for all differences in nine files. The remaining six change the model codec, the four HTTP body encoders and decoders, and the handler's treatment of a response that has already been committed. The public model struct declaration stays the same. Its methods change in `oas_json_gen.go`.

## Reproduce

From a disposable checkout of the comparison branch, fetch the generator commit from the fork and build it once. The two output snapshots were produced with Go 1.27.4.

```sh
git fetch origin explore/json-v2-replacement
generator=72b4dc0b5cd19bc6879121b7f16dece37d84a231
scratch=$(mktemp -d)
git archive "$generator" | tar -x -C "$scratch"
(cd "$scratch" && GOTOOLCHAIN=go1.27.4 go build -o "$scratch/ogen-compare" ./cmd/ogen)

cd _testdata/json-v2-replacement
"$scratch/ogen-compare" --clean --package api --target api --config jx.yml openapi.yml
cp -R api "$scratch/jx"
"$scratch/ogen-compare" --clean --package api --target api --config v2.yml openapi.yml
diff -ru "$scratch/jx" api
```

The jx snapshot also reproduces byte-for-byte using the [main-branch generator](https://github.com/cysp/ogen/tree/cd24cc5e1acb68035f90e64b58309dc1b08febea). The v2 snapshot reproduces the [fixture committed in PR #3](https://github.com/cysp/ogen/tree/72b4dc0b5cd19bc6879121b7f16dece37d84a231/_testdata/json-v2-replacement/api).
