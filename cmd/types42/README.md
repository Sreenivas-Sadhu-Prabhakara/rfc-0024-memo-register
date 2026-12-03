# RFC 42 message type namespaces lab

RFC 42, Message Data Types, by E. I. Ancona (31 March 1970), proposes reserving a message's first byte for type metadata while leaving actual type agreement open. It discusses shared types, sender-local and receiver-local meanings, and adapters that could preserve existing applications or translate representations.

Official text read and metadata verified 2026-12-03:
https://www.rfc-editor.org/rfc/rfc42.txt
https://www.rfc-editor.org/info/rfc42/
https://www.rfc-editor.org/rfc/rfc42.json

Category/status UNKNOWN; source/stream Legacy. No updates, updated-by, obsoletes or obsoleted-by relationships are listed. This is a historical proposal; its example numbers are not presented as agreed network-wide allocations.

Three applications inspired by its ideas:
1. Banking integration payload-type ownership diagnostics.
2. Cloud event envelope namespace checks.
3. Distributed-system adapter validation exercises.

Selected exercise: an offline Go prefix inspector using one possible convention from the text. Prefix 00 chooses the receiver's local type registry and 01 chooses the sender's. Each requires a second byte for the local number. Local zero preserves an unchecked payload. The lab also validates type 02 payloads as 7-bit ASCII. All other top-level bytes are unsupported, including the text's EBCDIC, teletype, table and graphics examples. No translation table is loaded or executed.

Host-local definitions use a number, name and validation rule: ascii7, utf8 or opaque. UTF-8 validation is a modern teaching addition, not a historical type assignment. The same local number can have different meanings at different hosts. The fixture demonstrates local 7 as ASCII at core-bank and opaque bytes at api-gateway: 00 07 FF is unchecked under the receiver's rule, whereas 01 07 FF fails the sender's ASCII check. Payload bytes are always preserved.

Tradeoff: type metadata gives receivers a dispatch point, but the numeric tag alone cannot establish shared semantics or compatibility. Explicit ownership avoids a global-number assumption. This tool validates byte syntax only, without converting characters or numbers, negotiating representations, translating EBCDIC, implementing NCP framing, or claiming historical compliance. Validated means only the selected rule passed; unchecked is never reported as validated. These historical conventions are not production recommendations.

Run from repository root with Go 1.22+:
```sh
go run ./cmd/types42 < cmd/types42/messages.json
go run ./cmd/types42 -html < cmd/types42/messages.json > docs/rfc42/index.html
go test -race ./...
go vet ./...
go build ./...
```

Input: one JSON object with 1–20 hosts and 1–100 messages. Host names are unique trimmed 1–100 byte strings; message names follow the same rule. Each host has up to 100 local type definitions numbered 1..255, unique within that host. Local zero is reserved by the exercise and cannot be overridden. Type names are trimmed 1–100 byte labels; duplicate type names are allowed because the numeric key determines lookup. Sender/receiver must name configured hosts.

message_hex is unspaced even-length hexadecimal with a maximum of 8192 characters (4096 bytes). Empty, odd-length, nonhex and truncated prefixes produce a malformed row. Unknown local numbers or unsupported top-level bytes produce unsupported rows, with no guessed fallback. Empty payloads are allowed. Missing message_hex defaults to empty and is malformed. An ASCII rule permits bytes 0..127, including control bytes; it does not assert printable text.

Unknown JSON fields, trailing values, input above 64 KiB, oversized frames, invalid registries and invalid host references are scenario errors with a nonzero exit. Well-formed scenarios containing malformed/unsupported/invalid-payload messages return an inspection report and zero exit. No network data is sent.

Tests cover namespace ownership in both directions, every ASCII payload byte, UTF-8 validity, local zero and 255, exact prefix stripping, frame limits, malformed messages, unsupported table commands, registry validation, CLI input errors and HTML escaping. CI checks generated-report consistency.

Hosted static report: https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc42/
No live Go backend is deployed. Run the CLI for custom input. Source is MIT-licensed under the repository license. Standalone repository creation remains pending: the connector lacks a creation operation, the CLI is signed out, and the browser requires GitHub sign-in; actual source is preserved in the existing public repository.

Covered RFC 42; next RFC 43. RFC 26 was previously flagged Not Issued.
