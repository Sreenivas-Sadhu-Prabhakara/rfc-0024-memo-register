# RFC 51 descriptor checklist — partial coverage

M. Elie's May 1970 proposal describes a Network Interchange Language and an abstract network machine, separating environment, data declarations, control and operations. Its front-end placement goals address interaction delay and network traffic. Official PDF/scanned source: https://www.rfc-editor.org/info/rfc51/ . RFC Editor displays Unknown status. This document is issued; a missing .txt is not an unissued number.

This educational Go tool checks only that four supplied description strings are nonblank. It is not a NIL parser, type checker, translator, code executor or compliance implementation. Uses: banking integration descriptor checklists; cloud execution manifests; distributed front-end design reviews. Tradeoff: presence checks are cheap but cannot establish semantic validity.

Run `printf '{}' | go run ./cmd/descriptor51`; run `go test -race ./cmd/descriptor51`. Missing sections produce JSON, not an error exit. Malformed JSON and input over 64 KiB fail. Unknown JSON fields are ignored by this initial version. MIT inherited from repository.

Full scanned-document review and formal relationship verification remain pending; do not advance the completed series checkpoint based on this partial exercise alone.
