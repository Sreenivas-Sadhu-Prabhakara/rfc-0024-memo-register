# RFC 58 — Logical Message Synchronization

Skinner (June 1970) highlights loss of logical message synchronization when physical and logical boundaries are independent. Searching for plausible headers can yield false synchronization; flushing buffered traffic safely is also difficult. It raises a design problem rather than prescribing a solution.

Official source: https://www.rfc-editor.org/rfc/rfc58.txt . RFC Editor metadata: UNKNOWN, Legacy; no update or obsoleting relationships recorded in the retrieved metadata.

Applications: banking event framing validation; cloud log corruption experiments; distributed stream boundary teaching. Selected: a bounded streaming decoder.

Educational modern format: unsigned big-endian two-byte BYTE count, then payload, maximum 1024 bytes per frame. This is not a historical RFC 58 format. Output is a JSON list of base64 payloads. The parser handles arbitrary read chunking, rejects truncated headers/payloads and excessive lengths, and stops on errors. It provides no resynchronization or corruption detection guarantee: a changed length may still produce plausible frames. All decoded payloads accumulate in memory, so the per-frame limit does not bound total input memory.

Run from repository root with Go 1.22+:

```sh
printf '\000\003abc' | go run ./cmd/framing58
go test -race ./cmd/framing58
go vet ./cmd/framing58
go build ./cmd/framing58
```

Local Go 1.23.12 race tests, vet and build passed on 14 December 2026. Tests exercise read chunk sizes 1–8, truncated headers and payloads, oversized lengths, and empty streams. Public source is committed; remote CI and hosting have not been verified. RFC 58 remains unfinished until those checks and hosting are complete. RFCs 59–67 remain pending; next resume number is 58.
