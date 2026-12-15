# RFC 68: acknowledgment scope
Official text: https://www.rfc-editor.org/rfc/rfc68.txt
Official record: https://www.rfc-editor.org/info/rfc68/

Elie (31 August 1970) questioned whether an IMP acknowledgment established complete, correct host receipt. He proposed host-driven continue/cease acknowledgments, negative acknowledgment and retransmission. This illustrates why transport receipt and business completion must be distinguished. The current official page lists Unknown, Legacy, with no update or obsoleting relationships displayed.

Applications: banking API receipt-versus-commit teaching; cloud ingestion backpressure; distributed retry lifecycle inspection. Selected: a symbolic acknowledgment state model.

The model permits one outstanding message, preserves pending status on repeat/timeout, pauses after acknowledged receipt with no capacity, and resumes on continue. A three-attempt budget is a modern teaching addition. Attempts count across the whole demo, not per-message. No payload, checksum, actual retransmission, sequence number, duplicate suppression or payment commit is implemented. No standards compliance or production safety is claimed.

Run from repository root:
```sh
go run ./cmd/receipt68
go test -race ./cmd/receipt68
go vet ./cmd/receipt68
go build ./cmd/receipt68
```
Tests cover the pause/resume lifecycle, retry budget and invalid events without state mutation. Local execution is unavailable in this turn; remote validation and hosting remain to be verified. RFC 68 is partial, not complete. Target batch 68–77; next unfinished number 68.
