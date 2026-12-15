# RFC 67: Proposed Change to Host/IMP Spec to Eliminate Marking

Crowther wrote from BBN to carry an observation Dave Walden made before he left for Norway: one simple change to the Host/IMP specifications would eliminate all "marking" problems. Separate the leader from the text of a regular message and send them as two consecutive messages instead of one packed message, in both the IMP-to-Host and Host-to-IMP directions, and the text then starts on a word boundary no matter what the word lengths of the machines involved. BBN could see no disadvantages, a sampling of Host reactions ran from neutral to wildly enthusiastic, and BBN tentatively planned to implement it. The note closes by asking anyone who sees a flaw to contact BBN quickly, since a new version of the IMP program was already in the works. The text carries no date; RFC Editor metadata lists January 1970.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc67.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc67.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank API migration readiness; cloud protocol rollout review; distributed release coordination. Selected: Check seven elapsed logical days of notice and readiness of every listed participant.

RFC 67 states the coordination problem that rides along with the change: it "will involve Host program changes, and … the new release must be scheduled to coincide with those changes", so BBN proposed providing modified Host spec text "along with a one week notice of the new release". This lab computes that release gate. Each named case gives the day the notice went out, the day the new IMP release is scheduled for, and every Host whose program must change with it. The release may proceed only when a full week of notice has elapsed and every listed Host is ready; the report also shows how many days of notice actually ran, how many Hosts are ready, and which conditions held the release back.

The gate is pure. Days are plain integers on a logical calendar supplied entirely by the input, and nothing reads the system clock, so every run and every test is deterministic.

## Boundaries and tradeoffs

A modern release-policy tool inspired by the coordination note, not a protocol. All-Hosts-ready and a non-empty roster are teaching choices: one unready Host holds the whole release, because the leader-and-text split is not backwards compatible with a Host still expecting one packed message, and a roster with nobody on it counts as not ready rather than trivially ready. Integer logical days, with no calendar, weekends, time zones, notice-delivery delay or automated deployment. The lab does not implement the leader-and-text split itself: there is no Host/IMP message format and no word-boundary arithmetic here. Educational exercise, not historical standards compliance.

Two modelling choices were added in this upgrade. A run now carries several named cases, read from standard input, so one report can compare releases; before the upgrade a single case was hardcoded in `main()` and nothing was read from standard input. Each Host on a roster now carries a name alongside its readiness flag, so the report can say which Host is holding the release. A case the validation refuses is reported in place, as an `error` on that case, instead of failing the whole run; a malformed scenario envelope (no cases, more than twenty, or a blank, untrimmed, over-long or duplicate case name) still exits nonzero. That keeps the committed sample able to show a rejection on the hosted page.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/release67 < cmd/release67/scenario.json
go test -race ./cmd/release67
go vet ./cmd/release67
go build ./cmd/release67
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "One week notice, both Hosts have changed their programs",
      "notice_day": 0,
      "release_day": 7,
      "notice_days_given": 7,
      "notice_sufficient": true,
      "hosts": [
        {
          "host": "ucla-sigma-7",
          "ready": true
        },
        {
          "host": "sri-940",
          "ready": true
        }
      ],
      "hosts_total": 2,
      "hosts_ready": 2,
      "release_may_proceed": true,
      "reason": "a full week of notice and every listed Host ready, so the release can be scheduled to coincide with the Host changes"
    },
    {
      "name": "Six days is short of the one week notice RFC 67 proposes",
      "notice_day": 0,
      "release_day": 6,
      "notice_days_given": 6,
      "notice_sufficient": false,
      "hosts": [
        {
          "host": "ucla-sigma-7",
          "ready": true
        }
      ],
      "hosts_total": 1,
      "hosts_ready": 1,
      "release_may_proceed": false,
      "reason": "the notice ran 6 day(s), short of the one week notice RFC 67 proposes, so the release is held"
    },
    {
      "name": "Ample notice, but one Host has not changed its program",
      "notice_day": 3,
      "release_day": 17,
      "notice_days_given": 14,
      "notice_sufficient": true,
      "hosts": [
        {
          "host": "ucla-sigma-7",
          "ready": true
        },
        {
          "host": "ucsb-360-75",
          "ready": false
        },
        {
          "host": "utah-pdp-10",
          "ready": true
        }
      ],
      "hosts_total": 3,
      "hosts_ready": 2,
      "release_may_proceed": false,
      "reason": "Host program changes are still outstanding at ucsb-360-75, so the release is held"
    },
    {
      "name": "Rejected: the release is dated before the notice went out",
      "notice_day": 9,
      "release_day": 4,
      "notice_days_given": 0,
      "notice_sufficient": false,
      "hosts": [
        {
          "host": "sri-940",
          "ready": true
        }
      ],
      "hosts_total": 1,
      "hosts_ready": 1,
      "release_may_proceed": false,
      "reason": "rejected before the gate was evaluated",
      "error": "notice day 9 and release day 4: invalid dates"
    }
  ]
}
```

Tests are in `model_test.go` and `main_test.go`. They pin the formerly hardcoded input (notice day 0, release day 7, two ready Hosts, answer true) both through a direct call and through the new scenario input, and keep every case the pre-upgrade tests covered: the six-day and seven-day notice boundary, an unready Host, an empty roster and backward dates. They add the same-day notice, a long notice, an all-unready roster, the explanation text, case independence, and the rejections the new input needs: empty case list, more than twenty cases, blank, untrimmed, over-long and duplicate case names, negative and backward days, blank, untrimmed, over-long and duplicate Host names, more than 100 Hosts and the 100-Host boundary. Harness tests pin the committed sample's computed values, unknown fields, trailing JSON, a non-integer day, oversized input, HTML escaping and output write errors.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc67/) is static saved Go output, not a live backend.
