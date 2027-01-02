# RFC 229 — host-name registry audit (partial)
Official text and metadata: https://www.rfc-editor.org/info/rfc229/ (read 2 January 2027).
Postel's 22 September 1971 proposal provides eight-character standard host names and alternate names keyed by site numbers. The original category is D.3; current RFC Editor status is Unknown, Legacy stream. RFC236 obsoletes it. No Updates, Updated by, or Obsoletes relationships are listed; Related #226 in the original is not an Updates relationship.

Before DNS, a shared naming table helped people identify remote hosts. Today the useful lesson is registry consistency and alias ownership, rather than adoption of this obsolete naming scheme.
Uses: audit an internal service inventory; detect alias collisions before a rename; compare registry revisions.

Selected exercise: deterministic duplicate site/name and name-length audit. Case-insensitive comparison, byte-length checking and nonnegative site IDs are explicit teaching policies, not historical compliance. The sample includes a deliberately conflicting CCN alias. This tool implements no DNS, resolver or NCP and is not a production recommendation. It checks only the supplied registry and does not prove real ownership. Empty registries are accepted.

From repository root with Go 1.22+:
```sh
go run ./cmd/names229
go test -race ./cmd/names229
go vet ./cmd/names229
```
Expected demo output (manually derived, NOT executed):
```
duplicate name CCN: sites 65 and 3
```
Tests cover valid entries, case-insensitive alias collisions, duplicate sites, invalid lengths and the eight-byte boundary. No usable Go compiler was found in this run, so tests and demo remain unexecuted. No hosted report or live backend is claimed. Source is covered by the repository MIT license.
