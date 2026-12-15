# RFC 101: Notes on the Network Working Group meeting, Urbana, Illinois, February 17-19, 1971

Richard Watson of SRI-ARC wrote up the Network Working Group meeting held at Urbana on 17-19 February 1971. Fifteen IMPs were connected, but far fewer hosts could actually talk to each other, and Thursday morning was given over to each site reporting in turn whether its IMP was connected, whether its NCP ran, and when it expected to be usable. Alex McKenzie of BBN drew up a status form during the day and the site representatives filled it in that evening. The notes also carry experience reports from the sites already using the network (SRI's transfer to a PDP-10 over the Utah PDP-10, UCSB's NCP and RAND's remote job entry against it, Gerry Cole's measurements), the adoption of the RFC 66 logger protocol, and the committees formed for host-host, typewriter-connection, socket-number and data-management work.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc101.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc101.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; **updated_by: RFC 108 and RFC 123**; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

RFC 108 is the attendance list for this same meeting, and a sibling lab decodes it at `cmd/attendance108`; RFC 123 is the later proffered official initial connection protocol. This lab reads the status section of RFC 101 and touches neither of the others.

## Applications and exercise

Three modern uses of the same shape: tracking a staged rollout where each environment declares its own readiness; dependency-blocker analysis, where a release date is the latest date among the things it waits on; and reconciling self-reported integration test results between two teams, where only one side reporting a successful handshake is itself the finding.

Selected exercise: a **network readiness register**. It takes the sites with their IMP and NCP states, estimates, traffic-exchange claims and blocking notes, plus named milestones that require a capability of a set of sites, and reports per-site readiness and self-contradiction, per-milestone blockers with reasons, one-sided exchange claims, and the schedule view (sites with no estimate, and the latest blocker estimate per unmet milestone).

RFC 101 inspires an administrative tool rather than a wire protocol: it specifies nothing to put on a wire, it records who was ready, and the exercise therefore computes over status reports, not octets.

The register's rules:

- An IMP is `none`, `in progress` or `connected`. An NCP is `none`, `in progress` or `working`.
- Readiness is `ready` (IMP connected and NCP working), `ncp in debug`, `imp connected, no ncp`, `imp not connected`, or `contradictory`.
- **An NCP reported working while the IMP is not connected is a contradiction.** It is flagged, and it does not satisfy a milestone requiring `ncp working`; the blocker reason says the claim was not accepted. A contradiction is a finding, not an input error.
- A milestone requires `imp connected` or `ncp working` of a named set of sites. An unmet milestone names each blocking site and why, and carries that site's own estimate.
- A successful exchange is symmetric, so an exchange claim only one side makes is reported as a discrepancy, naming the claimant first and the site that does not confirm it second. Claims both sides make are listed once, not once per direction.
- The earliest a milestone could be met is the **latest** estimate among its blockers. If any blocker gave no estimate, there is no earliest date at all: one unknown makes the whole milestone unschedulable, and the register says so rather than quoting the latest known date as if it bounded anything.

## Boundaries and tradeoffs

Transcribed from the RFC 101 status section: BBN TENEX, Case Western Reserve, Harvard, SRI-ARC, MIT Multics, Utah, both Lincoln Laboratory machines, UCSB, RAND, UCLA Sigma-7, the University of Illinois, CMU, SRI-AI, Stanford-AI and Computer Corporation of America, together with their notes. Estimates are my conversion of the intervals the sites gave ("three or four weeks", "two to three months") into dates measured from the close of the meeting, taking the later end of a range; the meeting recorded intervals, not dates, so every estimate here is mine and none is a quotation. The milestone "RAND runs remote job entry on the UCSB 360/75" restates something the meeting reports as already working; the other two milestones are mine.

Constructed, and marked `"transcribed": false` in the input and "constructed" on the page: the IMP states for SDC and MIT Dynamic Modeling, which the notes do not report (both are recorded here as connected so their NCP work is not read as a contradiction), and "Example node", which exists only to exercise the contradiction and one-sided-claim findings and is not a 1971 site. The two constructed milestones are named as such. Note also that the notes print "LINCOLN LABORATORY, 360/97" in the status section but "the 360/67 at Lincoln Lab" in the later list of service facilities; this lab uses 360/67.

The "as of" date is an input, never the system clock, so results are reproducible and the saved page is stable. Dates are plain `YYYY-MM-DD` strings parsed with `time.Parse` in UTC, and a date that does not round-trip through that format is rejected, so `1971-2-19` and `1971-02-29` are both errors while `1972-02-29` is not. Day counts are exact differences between UTC midnights.

The register takes every claim at face value and verifies nothing. It cannot tell a working NCP from a reported one, cannot reach a host, and treats a site's own blocking note as prose to pass through. Its only check is claims against each other: IMP against NCP, and one site's exchange claim against the other's. Mapping a readiness level onto a milestone capability is a modelling choice of mine; RFC 101 defines no such vocabulary.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/readiness101 < cmd/readiness101/scenario.json
go test -race ./cmd/readiness101
go vet ./cmd/readiness101
go build ./cmd/readiness101
```

The saved page is regenerated with `go run ./cmd/readiness101 -html < cmd/readiness101/scenario.json > docs/rfc101/index.html`.

Actual executed Go output:

```json
{
  "as_of": "1971-02-19",
  "sites": [
    {
      "name": "BBN, TENEX project",
      "imp": "connected",
      "ncp": "in progress",
      "readiness": "ncp in debug",
      "estimate": "1971-02-28",
      "days_from_as_of": 9,
      "blocking_note": "final stage of incorporating the NCP in TENEX; a connection to Utah was attempted and bugs were found",
      "transcribed_from_rfc101": true
    },
    {
      "name": "SDC (360/65, ADEPT)",
      "imp": "connected",
      "ncp": "in progress",
      "readiness": "ncp in debug",
      "estimate": "1971-04-02",
      "days_from_as_of": 42,
      "blocking_note": "in the debug phase, expecting the NCP up in four to six weeks; IMP state not reported at the meeting",
      "transcribed_from_rfc101": false
    },
    {
      "name": "Case Western Reserve University",
      "imp": "connected",
      "ncp": "none",
      "readiness": "imp connected, no ncp",
      "estimate": "1971-05-19",
      "days_from_as_of": 89,
      "blocking_note": "IMP connected about a month; no NCP yet, planning to use the Harvard NCP; up in two to three months",
      "transcribed_from_rfc101": true
    },
    {
      "name": "Harvard",
      "imp": "connected",
      "ncp": "in progress",
      "readiness": "ncp in debug",
      "estimate": "1971-04-19",
      "days_from_as_of": 59,
      "blocking_note": "PDP-1 and PDP-10 on the IMP; the PDP-10 NCP is in final debugging; up in one to two months",
      "transcribed_from_rfc101": true
    },
    {
      "name": "SRI-ARC",
      "imp": "connected",
      "ncp": "in progress",
      "readiness": "ncp in debug",
      "estimate": "1971-03-19",
      "days_from_as_of": 28,
      "blocking_note": "converting from the XDS 940 to a PDP-10; will use the BBN TENEX NCP; up in three or four weeks",
      "transcribed_from_rfc101": true
    },
    {
      "name": "MIT Dynamic Modeling (PDP-10)",
      "imp": "connected",
      "ncp": "in progress",
      "readiness": "ncp in debug",
      "estimate": "1971-03-31",
      "days_from_as_of": 40,
      "blocking_note": "expects an NCP working by March; IMP state not reported at the meeting",
      "transcribed_from_rfc101": false
    },
    {
      "name": "MIT Multics",
      "imp": "connected",
      "ncp": "in progress",
      "readiness": "ncp in debug",
      "estimate": "1971-03-19",
      "days_from_as_of": 28,
      "blocking_note": "connected to the IMP; NCP in final debug in four weeks; as a service machine, checkout only at off hours",
      "transcribed_from_rfc101": true
    },
    {
      "name": "Utah",
      "imp": "connected",
      "ncp": "in progress",
      "readiness": "ncp in debug",
      "estimate": "1971-03-19",
      "days_from_as_of": 28,
      "blocking_note": "NCP written in Euler and run interpretively, debugging with BBN; has connected to and logged into itself",
      "transcribed_from_rfc101": true
    },
    {
      "name": "Lincoln Laboratory, TX-2",
      "imp": "in progress",
      "ncp": "none",
      "readiness": "imp not connected",
      "estimate": "1971-04-15",
      "days_from_as_of": 55,
      "blocking_note": "testing the IMP interface; errors found in Lincoln hardware, message-ID errors remain; NCP with logger by April 15",
      "transcribed_from_rfc101": true
    },
    {
      "name": "Lincoln Laboratory, 360/67",
      "imp": "connected",
      "ncp": "working",
      "readiness": "ready",
      "blocking_note": "IMP interface completed last month; NCP and logger working; regular service planned for April",
      "transcribed_from_rfc101": true
    },
    {
      "name": "UCSB",
      "imp": "connected",
      "ncp": "working",
      "readiness": "ready",
      "blocking_note": "NCP since October, running as an independent batch job; some hardware interface bugs uncovered in normal-hours use",
      "transcribed_from_rfc101": true
    },
    {
      "name": "RAND",
      "imp": "connected",
      "ncp": "working",
      "readiness": "ready",
      "blocking_note": "360/65; the NCP is a resident user process in 8K bytes and has no logger; using the UCSB 360/75 remote job entry",
      "transcribed_from_rfc101": true
    },
    {
      "name": "UCLA, Sigma-7",
      "imp": "connected",
      "ncp": "in progress",
      "readiness": "ncp in debug",
      "estimate": "1971-03-01",
      "days_from_as_of": 10,
      "blocking_note": "NCP in final debugging; expects NCP, logger and typewriter connection program by March 1",
      "transcribed_from_rfc101": true
    },
    {
      "name": "University of Illinois (ILLIAC IV)",
      "imp": "in progress",
      "ncp": "none",
      "readiness": "imp not connected",
      "blocking_note": "the IMP is not yet connected to their PDP-11; ILLIAC IV hardware and software expected in the fall",
      "transcribed_from_rfc101": true
    },
    {
      "name": "CMU (PDP-10/50)",
      "imp": "connected",
      "ncp": "none",
      "readiness": "imp connected, no ncp",
      "blocking_note": "IMP connected; planning to use the Harvard NCP; no representative at the meeting",
      "transcribed_from_rfc101": true
    },
    {
      "name": "SRI-AI project",
      "imp": "none",
      "ncp": "none",
      "readiness": "imp not connected",
      "blocking_note": "planning to run TENEX in the fall; no representative at the meeting",
      "transcribed_from_rfc101": true
    },
    {
      "name": "Stanford-AI",
      "imp": "none",
      "ncp": "none",
      "readiness": "imp not connected",
      "blocking_note": "not connected yet, expects to be on by summer; no representative at the meeting",
      "transcribed_from_rfc101": true
    },
    {
      "name": "Computer Corporation of America",
      "imp": "none",
      "ncp": "none",
      "readiness": "imp not connected",
      "blocking_note": "project just started on a node for the 10-12 bit laser store; installation planned during 1972",
      "transcribed_from_rfc101": true
    },
    {
      "name": "Example node (constructed, not a 1971 site)",
      "imp": "in progress",
      "ncp": "working",
      "readiness": "contradictory",
      "contradiction": "NCP reported working while the IMP is \"in progress\"",
      "estimate": "1971-03-15",
      "days_from_as_of": 24,
      "blocking_note": "invented to exercise the register: it claims a working NCP over an unconnected IMP, and claims an exchange UCSB does not confirm",
      "transcribed_from_rfc101": false
    }
  ],
  "milestones": [
    {
      "name": "RAND runs remote job entry on the UCSB 360/75",
      "requires": "ncp working",
      "sites": [
        "UCSB",
        "RAND"
      ],
      "met": true,
      "blockers": [],
      "earliest_possible_note": "met as of 1971-02-19"
    },
    {
      "name": "Logger protocol demonstration (constructed milestone)",
      "requires": "ncp working",
      "sites": [
        "Lincoln Laboratory, 360/67",
        "UCLA, Sigma-7",
        "Harvard",
        "Example node (constructed, not a 1971 site)"
      ],
      "met": false,
      "blockers": [
        {
          "site": "UCLA, Sigma-7",
          "reason": "NCP in progress (NCP in final debugging; expects NCP, logger and typewriter connection program by March 1)",
          "estimate": "1971-03-01"
        },
        {
          "site": "Harvard",
          "reason": "NCP in progress (PDP-1 and PDP-10 on the IMP; the PDP-10 NCP is in final debugging; up in one to two months)",
          "estimate": "1971-04-19"
        },
        {
          "site": "Example node (constructed, not a 1971 site)",
          "reason": "NCP reported working while the IMP is \"in progress\", so the claim is not accepted (invented to exercise the register: it claims a working NCP over an unconnected IMP, and claims an exchange UCSB does not confirm)",
          "estimate": "1971-03-15"
        }
      ],
      "earliest_possible": "1971-04-19",
      "earliest_possible_note": "the latest estimate among the blockers"
    },
    {
      "name": "Every site still bringing up an IMP is connected (constructed milestone)",
      "requires": "imp connected",
      "sites": [
        "University of Illinois (ILLIAC IV)",
        "Lincoln Laboratory, TX-2",
        "Stanford-AI"
      ],
      "met": false,
      "blockers": [
        {
          "site": "University of Illinois (ILLIAC IV)",
          "reason": "IMP in progress (the IMP is not yet connected to their PDP-11; ILLIAC IV hardware and software expected in the fall)"
        },
        {
          "site": "Lincoln Laboratory, TX-2",
          "reason": "IMP in progress (testing the IMP interface; errors found in Lincoln hardware, message-ID errors remain; NCP with logger by April 15)",
          "estimate": "1971-04-15"
        },
        {
          "site": "Stanford-AI",
          "reason": "IMP none (not connected yet, expects to be on by summer; no representative at the meeting)"
        }
      ],
      "earliest_possible_note": "no earliest date: at least one blocker gave no estimate"
    }
  ],
  "one_sided_exchange_claims": [
    {
      "a": "Example node (constructed, not a 1971 site)",
      "b": "UCSB"
    }
  ],
  "mutual_exchange_claims": [
    {
      "a": "SRI-ARC",
      "b": "Utah"
    },
    {
      "a": "RAND",
      "b": "UCSB"
    }
  ],
  "sites_without_an_estimate": [
    "Lincoln Laboratory, 360/67",
    "UCSB",
    "RAND",
    "University of Illinois (ILLIAC IV)",
    "CMU (PDP-10/50)",
    "SRI-AI project",
    "Stanford-AI",
    "Computer Corporation of America"
  ],
  "ready_sites": 3,
  "contradictions": 1,
  "unmet_milestones": 2
}
```

Tests are table-driven and deterministic, and none reads the system clock: every scenario supplies its own as-of date. They cover each readiness level, the contradiction and its refusal to satisfy a milestone, a met milestone, an unmet milestone naming exactly the blocking sites, the latest-estimate selection and what a blocker with no estimate does to it, the overdue flag, a 1972 leap day and the rejection of 1971-02-29, the sites-without-an-estimate list, one-sided and mutual exchange claims, HTML escaping, the inclusive 50-site and 20-milestone bounds, and every rejection.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc101/) is static saved Go output, not a live backend; custom inputs run through the CLI.
