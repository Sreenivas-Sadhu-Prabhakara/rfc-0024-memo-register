# RFC 40 error envelope inspector

RFC 40, More Comments on the Forthcoming Protocol, by E. Harslem and J. F. Heafner (March 1970), elaborates earlier diagnostic suggestions with explicit error values and a bit-length field, a query/reply sketch, and host availability observations. It is historical protocol discussion, not a modern production recommendation.

Official text read and metadata verified 2026-12-01:
https://www.rfc-editor.org/rfc/rfc40.txt
https://www.rfc-editor.org/info/rfc40
https://www.rfc-editor.org/rfc/rfc40.json

Category/status UNKNOWN; source/stream Legacy. No updates, updated-by, obsoletes or obsoleted-by relationships are listed. References to RFCs 36 and 39 are contextual, not formal update relationships.

Source caveat: the resource-code summary range is printed as 10-0F, inconsistent with the specific-value entries 01 and 02 and with the status range. This inspector uses the specific-value list exclusively. It does not claim an official correction or infer assignments from the contradictory summary.

Three applications inspired by the document:
1. Banking error-envelope contract validation exercises.
2. Cloud telemetry payload-length checks.
3. Network parser field-boundary training.

Selected exercise: an offline Go inspector. It looks up an explicit 8-bit code and compares a declared 16-bit command bit count with a supplied string of 0/1 characters. It reports the assigned class, a paraphrased meaning, actual length, and issues. An unassigned code or length mismatch needs review. Both can be reported on the same envelope. Code values are decimal JSON integers; output renders two-digit hexadecimal.

This exercise uses only the specific assignments: 00 unspecified, 01/02 resource, 10–13 status, and 20–28 content (all hexadecimal). All other values are unassigned in that list. A code may itself mean an unknown command (20) while still being an assigned error code.

The source distinguishes an absent resource (01) from capacity exhaustion (02). Its later-attempt wording for 02 is historical semantics, not a safe modern automatic retry policy. This tool schedules no retries.

Tradeoff: explicit widths and bit counts expose malformed metadata, but do not validate the offending command's semantics. No ERR opcode, byte order, wire encoding, alignment, padding, query/reply implementation, availability detector, NCP stack, or standards compliance is claimed. Zero-length commands are allowed in this exercise without claiming a historical command is valid. The supplied bits are not echoed into the report.

Run at repository root with Go 1.22+:
```sh
go run ./cmd/envelope40 < cmd/envelope40/envelopes.json
go run ./cmd/envelope40 -html < cmd/envelope40/envelopes.json > docs/rfc40/index.html
go test -race ./...
go vet ./...
go build ./...
```

Input: one JSON object with 1–100 uniquely named envelopes. Names must be exact trimmed 1–100 byte strings. code and declared_bits must be explicit non-null integers in 0..255 and 0..65535 respectively. command_bits contains only ASCII 0 and 1, at most 65535 bits; omission defaults to an empty string. No byte alignment is assumed.

The CLI rejects unknown fields, trailing JSON, negative/oversized numbers, invalid labels, nonbinary strings, oversized commands, and total input over 256 KiB. The total-input limit permits a maximal 65535-bit command with metadata. Well-formed envelopes with semantic issues produce a report and zero exit for inspection; passing counts only assignment and length checks. Invalid input produces a nonzero exit.

Tests exercise all 256 code values, class boundaries, exact/non-byte-aligned/mismatching lengths, zero and 65535-bit commands, maximal command input through the CLI, multiple issues, malformed input, and HTML escaping. CI checks generated-report consistency.

Hosted static report: https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc40/
No live Go backend is deployed. Run the CLI for custom input. Source is MIT-licensed under the repository license. Standalone repository creation remains pending: the connector lacks a creation operation, the CLI is signed out, and the browser requires GitHub sign-in; actual source is preserved in the existing public repository.

Covered RFC 40; next RFC 41. RFC 26 was previously flagged Not Issued.
