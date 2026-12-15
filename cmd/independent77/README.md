# RFC 77: Network Meeting Report

Postel reported on 20 November 1970 from three Network Working Group meetings held at the Fall Joint Computer Conference in Houston on 16, 17 and 18 November, chaired by Steve Crocker. The sessions opened with a list of topics of concern and then ranged over Host-Host protocol rework, the immediate need for a TELNET specification, documentation and the Network Information Center, graphics protocols, network accounting, half versus full duplex and line versus character oriented consoles, logger protocol, and how to find the end of a transmitted file. The report ends with the attendance list for the three sessions.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc77.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc77.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank independent test evidence; cloud release assurance; distributed interoperability review. Selected: Require distinct supplied builder/reviewer labels and passing evidence.

The first topic of concern listed at the meetings reads: "A site or group should be designated as protocol testers. As NCP's are implemented they should be subjected to comprehensive testing by an independent group." The report also records that RAND and UCSB had tested their own NCP implementations the week before and that things worked well, which is exactly the self-review case the concern is about. This lab keeps a register of submitted test evidence and decides which entries count. Each named entry carries the group that built the implementation, the group that reviewed it, and whether the review passed. An entry counts only when the two group labels are both present and different and the review is recorded as passing.

## Boundaries and tradeoffs

This is an administrative tool, not a protocol implementation: RFC 77 is a meeting report, and there is nothing in it to implement. The register compares labels and does not authenticate them, so it cannot show that two differently named groups are genuinely independent of each other, nor stop a group filing its own evidence under a second name. No test suite is executed by the predicate; the passing flag is a claim the submitter makes. The rule is all-or-nothing, with no notion of partial coverage, of which protocol version was tested, or of when the test happened.

RFC 77 names no designated tester, defines no evidence format and sets no acceptance rule. The register, its fields and the accept/refuse rule are this lab's invention, read out of the meeting's first topic of concern rather than specified by it. Two further modelling choices were added in this upgrade, and are also mine rather than the RFC's. The formerly hardcoded evidence record is now supplied as data, and a run carries several named entries so one report can compare them. A group label must be trimmed and at most 100 bytes. An entry the validation refuses is reported in place as an `error` on that entry, instead of failing the whole run; a malformed scenario envelope (no cases, more than twenty, or a blank, untrimmed, overlong or duplicate case name) still exits nonzero. That keeps the committed sample able to show a rejection on the hosted page. Educational model, not historical compliance.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/independent77 < cmd/independent77/scenario.json
go test -race ./cmd/independent77
go vet ./cmd/independent77
go build ./cmd/independent77
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "An independent group tested the NCP and the review passed",
      "builder": "team-a",
      "reviewer": "team-b",
      "passed": true,
      "independent": true,
      "accepted": true
    },
    {
      "name": "A site that tested its own NCP implementation",
      "builder": "UCLA - CCN",
      "reviewer": "UCLA - CCN",
      "passed": true,
      "independent": false,
      "accepted": false
    },
    {
      "name": "Independent reviewer, but the review did not pass",
      "builder": "SDC",
      "reviewer": "MITRE",
      "passed": false,
      "independent": true,
      "accepted": false
    },
    {
      "name": "Rejected: no reviewing group was named",
      "builder": "Raytheon",
      "reviewer": "",
      "passed": true,
      "independent": false,
      "accepted": false,
      "error": "missing identity"
    }
  ]
}
```

Tests are in `model_test.go` and `main_test.go`. They keep every case the pre-upgrade test covered (distinct groups with a passing review, a self-review, an independent review that did not pass, and empty evidence) and add a self-review that fails both halves, labels differing only by case, the 100 byte label boundary, each missing identity, untrimmed and overlong labels, entry independence within a run, and the scenario-envelope rejections. `TestFormerlyHardcodedCase` pins the record that used to live in `main()`. Harness tests cover the committed sample's computed values, unknown fields, trailing JSON, a wrong JSON type, oversized input, HTML escaping and output write errors.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc77/) is static saved Go output, not a live backend.
