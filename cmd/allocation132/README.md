# RFC 132: Typographical Error in RFC 107

## Purpose, history and relevance

White corrected the allocation return description in RFC 107: values zero through 127 express fractions in 128ths; a high-order bit of one requests all of the applicable allocation back. The correction highlights how one boundary value can change protocol interpretation. RFC 132 is obsoleted by RFC 154.

[Official RFC Editor text](https://www.rfc-editor.org/rfc/rfc132.txt) · [Current record](https://www.rfc-editor.org/info/rfc132/) · [Metadata](https://www.rfc-editor.org/rfc/rfc132.json)

Verified 18 December 2026: published April 1971; status **UNKNOWN**, source/category **Legacy**. This is a legacy document, with no modern Standards Track category assigned by the record. No errata URL is listed in the metadata.

- updates: RFC107
- updated by: none listed
- obsoletes: none listed
- obsoleted by: RFC154

## Three applications

1. Exercise boundary decoding for a network credit field.
2. Test sentinel values in a banking batch format.
3. Compare compact encodings with explicit tagged fields.

## Selected Go exercise and tradeoffs

A byte decoder returning either a fraction numerator/denominator or an all-allocation flag. It deliberately does not multiply credit quantities, choose rounding, change live allocation or implement NCP. Tests exhaust all 256 byte values, including 127 and 128.

This is an educational offline model inspired by the historical document, not a standards-compliant protocol implementation or a production recommendation. Examples use fictional data. The package is independent and uses only the Go standard library. Input values are explicit arguments to the functions in main.go. The CLI runs a fixed, reproducible demonstration; edit demo() to explore another case. It does not accept user input or run an HTTP backend.

## Run and test

From the repository root with Go 1.22 or newer:

```sh
go run ./cmd/allocation132
go test -race ./cmd/allocation132
go test -race ./...
go vet ./...
go build ./...
```

The CLI emits one JSON value and exits nonzero on demonstration or output errors. The tests in main_test.go cover valid behavior and boundary/error behavior; run them to inspect the exact assertions. The all-byte test in RFC 132 exhausts 256 encodings; RFC 133 covers all 32 condition combinations; RFC 134 checks budget conservation for 0–100 minutes. Small pure functions make policy choices visible but do not test real distributed failures or historical interoperability.

## Actual saved Go output

```json
[{"All":false,"Numerator":0,"Denominator":128},{"All":false,"Numerator":127,"Denominator":128},{"All":true,"Numerator":0,"Denominator":0},{"All":true,"Numerator":0,"Denominator":0}]
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc132/) displays this saved output and explanation. It is static hosting, not a live Go backend.

License: repository MIT license. Covered RFC: 132; next numerical document: 133. Batch completion is tracked separately in research/series-progress.json.
