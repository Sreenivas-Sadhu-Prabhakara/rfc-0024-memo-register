# RFC 50 scoped identity exercise

RFC 50 (30 April 1970), Comments on the Meyer Proposal, supports instance identifiers while allowing applications to ignore them when only user identity matters. It also discusses typed data, ASCII, interrupt control, temporary queueing and standard versus experimental UCC. Official source: https://www.rfc-editor.org/rfc/rfc50.txt . Retrieved metadata: Unknown, Legacy; no update or obsolescence relationships.

This educational Go comparison demonstrates user-level versus instance-level equality. Uses: bank worker identity tests; cloud replica grouping; distributed process routing exercises. Ignoring instance improves grouping but cannot distinguish replicas. This is not authentication, authorization or a historical socket encoding. Input values are synthetic labels.

Run `go run ./cmd/identity50`; test `go test -race ./cmd/identity50`. Expected output has same_user=true and same_instance=false. MIT inherited from repository. Validation and hosting pending.
