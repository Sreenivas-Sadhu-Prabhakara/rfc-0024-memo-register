# RFC 72: Proposed Moratorium on Changes to Network Protocol

Robert D. Bressler wrote this note from M.I.T./Project MAC on 28 September 1970, in answer to Bill Crowther's RFC 67, which he said raised a far more fundamental issue than the question of marking. Any change to established protocol would disturb hardware and software work that had in places been running for over six months; at Multics the programs were complete or in advanced debugging. His argument was not that the protocol was ideal, but that everyone had agreed it was workable and had begun implementing it, so he proposed a moratorium on most changes for the next six months, or however long it took to get the system running and observe its characteristics. Specifically: no changes that only affect the efficiency or ease of implementation. A major design problem should still be brought forward for consideration, as could issues representing extensions to the existing system, but the details of the present system should not be changed. New ideas remained welcome if offered for later rather than immediate implementation, which Bressler suggested marking by titling such documents "Proposal for Post-Moratorium Changes to ...".

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc72.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc72.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank API change freezes; cloud release governance; distributed schema change review. Selected: Classify changes as deferred or eligible for human review during a freeze.

Each named proposed change carries a type and a flag saying whether the moratorium is in effect, and the lab reports its disposition. A change of type `efficiency` or `ease` is the kind RFC 72 asks sites not to make: it is deferred while the freeze holds, and goes to ordinary `review` once the freeze lifts. A `major-design` problem is the exception the note keeps open (`review-exception`) and an `extension` is the other thing it still invites (`review-extension`), so both go forward whether or not the freeze is on. Any other type is refused, because RFC 72 names these and no more.

## Boundaries and tradeoffs

This is an administrative policy exercise, not a protocol. Review eligibility never means automatic approval: a `review`, `review-exception` or `review-extension` disposition only means the change goes to people, who may still say no. Freeze duration and calendar management are out of scope. It is an educational model, not historical compliance.

Three modelling choices were added in this upgrade and are mine, not the RFC's. First, the formerly hardcoded single change became input: a run now carries up to twenty named cases, each triaged independently, so one report can compare the same change inside and outside the freeze. Second, a change type the note does not name is reported in place, as an `error` on that case, instead of failing the whole run, which lets the committed sample show a rejection on the hosted page; a malformed scenario envelope (no cases, more than twenty, or a blank, untrimmed, overlong or duplicate case name) still exits nonzero. Third, the four disposition names themselves are this lab's vocabulary; RFC 72 describes the outcomes in prose and does not label them.

The lab does no date arithmetic at all. Whether the moratorium is in effect is an input flag per case, never derived from the system clock, so tests are deterministic and the generated page is stable.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/freeze72 < cmd/freeze72/scenario.json
go test -race ./cmd/freeze72
go vet ./cmd/freeze72
go build ./cmd/freeze72
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "An efficiency-only change while the freeze holds: the case this lab shipped with",
      "kind": "efficiency",
      "frozen": true,
      "disposition": "defer"
    },
    {
      "name": "The same efficiency change once the moratorium has lapsed",
      "kind": "efficiency",
      "frozen": false,
      "disposition": "review"
    },
    {
      "name": "A major design problem still comes forward during the freeze",
      "kind": "major-design",
      "frozen": true,
      "disposition": "review-exception"
    },
    {
      "name": "Rejected: a change type RFC 72 does not name",
      "kind": "cosmetic",
      "frozen": true,
      "error": "unknown change type"
    }
  ]
}
```

Regenerate the hosted page with `go run ./cmd/freeze72 -html < cmd/freeze72/scenario.json > docs/rfc72/index.html`; CI checks that the committed page matches.

Tests are in `model_test.go` and `main_test.go`. They cover every disposition for every named change type, both inside and outside the freeze, the formerly hardcoded `efficiency` change under the freeze still answering `defer`, case independence, and every rejection the pre-upgrade test covered: an unnamed change type, a blank type, and near misses that differ only by whitespace or capitalisation. Harness tests pin the committed sample's computed values, scenario-envelope validation, unknown fields, trailing JSON, oversized input, HTML escaping and output write errors.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc72/) is static saved Go output, not a live backend.
