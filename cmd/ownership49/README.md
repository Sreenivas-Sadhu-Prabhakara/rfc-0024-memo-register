# RFC 49 ownership guard — partial implementation

Inspired by Meyer's 25 April 1970 discussion of preventing a process from using another user's socket identity. This educational equality check trusts supplied labels; it performs no authentication or real authorization. It intentionally implements no privileged exceptions.

Uses: banking session-ownership tests; cloud tenant-isolation exercises; distributed endpoint ownership checks. Tradeoff: exact ownership is simple, but delegation requires a separately designed authenticated policy.

Run `printf '{"actor":"bob","owner":"alice","operation":"send"}' | go run ./cmd/ownership49` and `go test ./cmd/ownership49`.

Official text: https://www.rfc-editor.org/rfc/rfc49.txt . Retrieved metadata: Unknown, Legacy, no update or obsolescence relationships. The document discusses interrupts, opaque payloads, temporary queuing and competing remote-login designs; it is historical discussion, not production guidance.

MIT inherited from repository. Validation and hosting pending; do not mark complete.
