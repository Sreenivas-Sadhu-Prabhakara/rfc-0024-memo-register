# RFC 41 message freshness inspector

RFC 41, IMP-IMP Teletype Communication, by John Melvin (30 March 1970), addresses operational messages whose age was unclear across time zones. It requests timestamp tagging using 24-hour time and a zone designation. It is an operational communication note, not an implementable network protocol.

Official text read and metadata verified 2026-12-02:
https://www.rfc-editor.org/rfc/rfc41.txt
https://www.rfc-editor.org/info/rfc41
https://www.rfc-editor.org/rfc/rfc41.json

Category/status UNKNOWN; source/stream Legacy. No updates, updated-by, obsoletes or obsoleted-by relationships are listed.

Modern lesson: operators need temporal context before deciding how to respond. A time of day without a date or explicit timezone leaves message age uncertain.

Three applications inspired by the note:
1. Banking operations incident-message freshness exercises.
2. Cloud alerts exchanged across regional support teams.
3. Distributed log and handover timestamp triage.

Selected exercise: an offline Go inspector. A supplied reference timestamp and maximum age make the result reproducible. Each dated message timestamp is normalized to UTC and classified as within window, outside window, future, or invalid. No current machine time or local timezone is consulted. Messages and examples are synthetic.

The modern timestamp syntax, date requirement, validation, and inclusive age window are exercise choices; RFC 41 specifies no JSON or wire encoding and no normative response deadline. The original note's wording about which messages need tags is left as written; this tool inspects every supplied message without claiming an operational mandate.

Run at repository root with Go 1.22+:
```sh
go run ./cmd/freshness41 < cmd/freshness41/messages.json
go run ./cmd/freshness41 -html < cmd/freshness41/messages.json > docs/rfc41/index.html
go test -race ./...
go vet ./...
go build ./...
```

Input: one JSON object with reference, explicit max_age_seconds (0..604800), and 1–100 messages. Each message has a unique trimmed 1–100 byte name and sent_at. Omitted sent_at defaults to empty and is reported invalid.

Accepted timestamps are a deliberate second-precision subset: YYYY-MM-DDTHH:MM:SSZ or YYYY-MM-DDTHH:MM:SS±HH:MM, years 0001..9998, uppercase T/Z, and valid calendar/time values. Fractional seconds, leap seconds, zone abbreviations, missing offsets, offsets beyond 23:59, and the unknown-offset marker -00:00 are rejected. Numeric offsets convey instants; the tool does not validate named timezones or daylight-saving rules. This is not a full RFC 3339 compliance claim or a separate RFC-series lesson.

Age is reference Unix seconds minus sent Unix seconds. Nonnegative age up to and including the chosen limit is within window. Larger age is outside window; negative age is future. Signed second arithmetic avoids time.Duration saturation on very old timestamps. Invalid messages have no calculated age; they are never silently treated as fresh.

Invalid reference, names, limits, message counts, unknown JSON fields, trailing JSON or input above 64 KiB cause a nonzero exit. An individual invalid message timestamp is reported in an otherwise valid report with zero exit for inspection.

Tradeoff: explicit instants and a reproducible threshold clarify operational context, but do not prove clock accuracy, authenticity, network delay, event order, or response urgency. Future timestamps require investigation rather than an assumed cause. The tool sends no messages and suppresses no alerts. Historical teletype conventions are not production recommendations or standards-compliance claims.

Tests cover equivalent offsets, date crossing, age boundaries, future times, missing/unknown zones, invalid calendars, leap dates, old-date arithmetic, scenario errors and HTML escaping. CI checks generated-report consistency.

Hosted static report: https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc41/
No live Go backend is deployed. Run the CLI for custom input. Source is MIT-licensed under the repository license. Standalone repository creation remains pending: the connector lacks a creation operation, the CLI is signed out, and the browser requires GitHub sign-in; actual source is preserved in the existing public repository.

Covered RFC 41; next RFC 42. RFC 26 was previously flagged Not Issued.
