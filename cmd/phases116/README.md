# RFC 116: Structure of the May NWG Meeting

S. D. Crocker circulated this one-page note from UCLA on 12 April 1971 to organise the May Network Working Group meeting in Atlantic City around advertised topics instead of open discussion. It divides the time into three phases — site status reports and new-site introductions, current network-wide topics, then new topics — and asks that the reports and position papers behind them be published in RFC form by 1 May 1971. It **updates RFC 99**, which fixed the meeting's room window and reservations; that side is modelled in `cmd/meeting99` in this repository and is not duplicated here.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc116.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc116.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy, author S. D. Crocker; updates: RFC 99; updated_by: RFC 131, RFC 156; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Composing a conference programme from submitted talks and their papers; tracking pre-read compliance before a board or design review; assigning agenda items to a phase and budgeting the time each phase will take. Selected: a three-phase agenda composer with a publication deadline, which budgets phase one, measures every submission against the deadline, reports phase-two and phase-three readiness, and composes the running order with a note on each item that rests on material which came late or never came.

Phase one is status reports from each existing site on its software and hardware development and its use of the network, plus introductions from new sites and agencies presenting their attachment plans; the ILLIAC IV, the List machine and the terminal IMP are reviewed in the same phase. The note assumes each site needs 5 to 10 minutes unless the chairman is notified otherwise, and expects a short written status report as well. Phase two is current network-wide topics such as the NIC, the Form Machine, Telnet and Logger Protocol, where committees prepare reports and any point of view no existing committee represents should be set out in a position paper. Phase three is new topics — the long-range goals of the NWG, operational goals for the next six months, whether the group should have more or less structure — each best opened with an introductory position paper.

RFC 116 inspires an administrative tool rather than a wire protocol: it specifies no bits, no messages and no hosts, only how people and paper are arranged in a room.

## Boundaries and tradeoffs

From the note: the three phases, the 5-to-10-minute per-site allowance, the allowance being overridable when the chairman is notified, the expectation of a short written status report, the phase-two topics named (NIC, Form Machine, Telnet, Logger Protocol), the phase-three topics named, the rule that an unrepresented view belongs in a position paper, the rule that a new topic is best opened with an introductory position paper, and the 1 May 1971 publication deadline.

Mine, and illustrative: the sites in `scenario.json` and which of them are new, the committee names, the submission titles, authors and publication dates, the 1971-04-26 as-of date, the 20-minute Harvard and 15-minute ILLIAC IV notified overrides, the 1..50 collection caps, the 600-minute allowance cap, and the `not_reporting` flag for a site that is listed but takes no slot. The ILLIAC IV, List machine and terminal IMP reviews are modelled as phase-one sites, since the note puts them in that phase but gives them no separate budget; they therefore appear in the written-status-report check alongside the sites, which is this lab's convention, not the note's.

The phase-one total is reported as a range, from the sum at the minimum allowance to the sum at the maximum, because the note gives a range and not a figure; a notified override replaces both ends with the notified value. The deadline boundary is inclusive: a submission published exactly on the deadline counts as on time, and one published the next day is one day late. Dates are parsed as plain `YYYY-MM-DD` UTC calendar days — the round trip rejects sloppy forms such as `1971-5-1` — and both the deadline and the as-of date come from the input, so the same scenario always yields the same report. Nothing reads the system clock, in the model or in the tests.

Late submissions, missing position papers, topics no committee owns and sites that filed no written status report are findings in the report, not errors. `plan` returns an error, never a panic, for: no sites and no topics at all; more than 50 sites or more than 50 topics of either kind; a blank or untrimmed name anywhere (meeting, site, topic, committee, submission title, author or subject); a date that fails to parse; a minimum allowance above the maximum; a non-positive allowance at either end; a non-positive notified override; a submission naming a subject that is neither a listed site nor a listed topic; a submission whose kind is neither `report` nor `position_paper`; a name reused across sites and topics, which would make a submission subject ambiguous; and a missing deadline or as-of date.

It does not schedule clock times, allocate rooms or count occupancy — that is RFC 99's lab — and it does not rank or select topics from suggestions, since the note leaves that to the chairman.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/phases116 < cmd/phases116/scenario.json
go test -race ./cmd/phases116
go vet ./cmd/phases116
go build ./cmd/phases116
```

Actual executed Go output:

```json
{
  "meeting": "May 1971 NWG meeting, Atlantic City",
  "deadline": "1971-05-01",
  "as_of": "1971-04-26",
  "default_allowance": "5-10 minutes a site",
  "phase_one": {
    "sites": [
      {
        "name": "UCLA",
        "new": false,
        "reporting": true,
        "notified": false,
        "min_minutes": 5,
        "max_minutes": 10
      },
      {
        "name": "SRI",
        "new": false,
        "reporting": true,
        "notified": false,
        "min_minutes": 5,
        "max_minutes": 10
      },
      {
        "name": "UCSB",
        "new": false,
        "reporting": true,
        "notified": false,
        "min_minutes": 5,
        "max_minutes": 10
      },
      {
        "name": "University of Utah",
        "new": false,
        "reporting": true,
        "notified": false,
        "min_minutes": 5,
        "max_minutes": 10
      },
      {
        "name": "BBN",
        "new": false,
        "reporting": true,
        "notified": false,
        "min_minutes": 5,
        "max_minutes": 10
      },
      {
        "name": "MIT",
        "new": false,
        "reporting": true,
        "notified": false,
        "min_minutes": 5,
        "max_minutes": 10
      },
      {
        "name": "Harvard",
        "new": false,
        "reporting": true,
        "notified": true,
        "min_minutes": 20,
        "max_minutes": 20
      },
      {
        "name": "Lincoln Laboratory",
        "new": false,
        "reporting": true,
        "notified": false,
        "min_minutes": 5,
        "max_minutes": 10
      },
      {
        "name": "RAND",
        "new": false,
        "reporting": true,
        "notified": false,
        "min_minutes": 5,
        "max_minutes": 10
      },
      {
        "name": "Stanford AI Laboratory",
        "new": true,
        "reporting": true,
        "notified": false,
        "min_minutes": 5,
        "max_minutes": 10
      },
      {
        "name": "ILLIAC IV project review",
        "new": false,
        "reporting": true,
        "notified": true,
        "min_minutes": 15,
        "max_minutes": 15
      },
      {
        "name": "List machine review",
        "new": false,
        "reporting": true,
        "notified": false,
        "min_minutes": 5,
        "max_minutes": 10
      },
      {
        "name": "Terminal IMP review",
        "new": false,
        "reporting": true,
        "notified": false,
        "min_minutes": 5,
        "max_minutes": 10
      },
      {
        "name": "Carnegie Mellon University",
        "new": true,
        "reporting": false,
        "notified": false,
        "min_minutes": 5,
        "max_minutes": 10
      }
    ],
    "sites_expected": 14,
    "sites_reporting": 13,
    "total_min_minutes": 90,
    "total_max_minutes": 145
  },
  "submission_compliance": {
    "on_time": [
      {
        "title": "UCLA status, April 1971",
        "author": "S. D. Crocker",
        "kind": "report",
        "subject": "UCLA",
        "published": "1971-04-20",
        "days_late": 0,
        "on_time": true
      },
      {
        "title": "SRI status and network use",
        "author": "W. Duvall",
        "kind": "report",
        "subject": "SRI",
        "published": "1971-05-01",
        "days_late": 0,
        "on_time": true
      },
      {
        "title": "UCSB software and hardware state",
        "author": "J. White",
        "kind": "report",
        "subject": "UCSB",
        "published": "1971-04-28",
        "days_late": 0,
        "on_time": true
      },
      {
        "title": "BBN status and IMP notes",
        "author": "A. McKenzie",
        "kind": "report",
        "subject": "BBN",
        "published": "1971-04-15",
        "days_late": 0,
        "on_time": true
      },
      {
        "title": "Harvard status report",
        "author": "B. Metcalfe",
        "kind": "report",
        "subject": "Harvard",
        "published": "1971-04-30",
        "days_late": 0,
        "on_time": true
      },
      {
        "title": "ILLIAC IV attachment progress",
        "author": "J. Cole",
        "kind": "report",
        "subject": "ILLIAC IV project review",
        "published": "1971-04-22",
        "days_late": 0,
        "on_time": true
      },
      {
        "title": "NIC services and the functional document",
        "author": "R. Watson",
        "kind": "report",
        "subject": "Network Information Center",
        "published": "1971-04-24",
        "days_late": 0,
        "on_time": true
      },
      {
        "title": "Telnet committee report",
        "author": "T. O'Sullivan",
        "kind": "report",
        "subject": "Telnet",
        "published": "1971-04-29",
        "days_late": 0,
        "on_time": true
      },
      {
        "title": "A view on the Form Machine",
        "author": "A. Shoshani",
        "kind": "position_paper",
        "subject": "Form Machine",
        "published": "1971-04-27",
        "days_late": 0,
        "on_time": true
      },
      {
        "title": "Long range goals of the Network Working Group",
        "author": "S. D. Crocker",
        "kind": "position_paper",
        "subject": "Long range goals of the NWG",
        "published": "1971-04-19",
        "days_late": 0,
        "on_time": true
      }
    ],
    "late": [
      {
        "title": "Utah status note",
        "author": "S. Carr",
        "kind": "report",
        "subject": "University of Utah",
        "published": "1971-05-02",
        "days_late": 1,
        "on_time": false
      },
      {
        "title": "Stanford AI attachment plans",
        "author": "J. Feldman",
        "kind": "report",
        "subject": "Stanford AI Laboratory",
        "published": "1971-05-04",
        "days_late": 3,
        "on_time": false
      },
      {
        "title": "Six month operational goals",
        "author": "A. McKenzie",
        "kind": "position_paper",
        "subject": "Operational goals for the next six months",
        "published": "1971-05-06",
        "days_late": 5,
        "on_time": false
      }
    ],
    "sites_without_a_written_status_report": [
      "MIT",
      "Lincoln Laboratory",
      "RAND",
      "List machine review",
      "Terminal IMP review",
      "Carnegie Mellon University"
    ],
    "deadline_passed_on_as_of_date": false,
    "days_from_as_of_to_deadline": 5
  },
  "phase_two": {
    "committee_report_filed": [
      {
        "name": "Network Information Center",
        "committee": "NIC committee",
        "committee_report": "NIC services and the functional document",
        "state": "committee report filed",
        "material_late_or_absent": false
      },
      {
        "name": "Telnet",
        "committee": "Telnet committee",
        "committee_report": "Telnet committee report",
        "state": "committee report filed",
        "material_late_or_absent": false
      }
    ],
    "committee_but_no_report": [
      {
        "name": "Logger Protocol",
        "committee": "Logger committee",
        "state": "committee report outstanding",
        "material_late_or_absent": true
      }
    ],
    "no_committee": [
      {
        "name": "Form Machine",
        "position_paper": "A view on the Form Machine",
        "state": "no committee; covered by a position paper",
        "material_late_or_absent": false
      }
    ]
  },
  "phase_three": {
    "opened_by_position_paper": [
      {
        "name": "Long range goals of the NWG",
        "position_paper": "Long range goals of the Network Working Group",
        "state": "opened by an introductory position paper",
        "material_late_or_absent": false
      },
      {
        "name": "Operational goals for the next six months",
        "position_paper": "Six month operational goals",
        "position_paper_late": true,
        "state": "opened by an introductory position paper",
        "material_late_or_absent": true
      }
    ],
    "no_introductory_position_paper": [
      {
        "name": "More or less structure for the NWG",
        "state": "no introductory position paper",
        "material_late_or_absent": true
      }
    ]
  },
  "agenda": [
    {
      "order": 1,
      "phase": 1,
      "title": "Status report: UCLA",
      "min_minutes": 5,
      "max_minutes": 10,
      "timed": true
    },
    {
      "order": 2,
      "phase": 1,
      "title": "Status report: SRI",
      "min_minutes": 5,
      "max_minutes": 10,
      "timed": true
    },
    {
      "order": 3,
      "phase": 1,
      "title": "Status report: UCSB",
      "min_minutes": 5,
      "max_minutes": 10,
      "timed": true
    },
    {
      "order": 4,
      "phase": 1,
      "title": "Status report: University of Utah",
      "min_minutes": 5,
      "max_minutes": 10,
      "timed": true,
      "note": "written status report published after the deadline"
    },
    {
      "order": 5,
      "phase": 1,
      "title": "Status report: BBN",
      "min_minutes": 5,
      "max_minutes": 10,
      "timed": true
    },
    {
      "order": 6,
      "phase": 1,
      "title": "Status report: MIT",
      "min_minutes": 5,
      "max_minutes": 10,
      "timed": true,
      "note": "no written status report filed"
    },
    {
      "order": 7,
      "phase": 1,
      "title": "Status report: Harvard",
      "min_minutes": 20,
      "max_minutes": 20,
      "timed": true
    },
    {
      "order": 8,
      "phase": 1,
      "title": "Status report: Lincoln Laboratory",
      "min_minutes": 5,
      "max_minutes": 10,
      "timed": true,
      "note": "no written status report filed"
    },
    {
      "order": 9,
      "phase": 1,
      "title": "Status report: RAND",
      "min_minutes": 5,
      "max_minutes": 10,
      "timed": true,
      "note": "no written status report filed"
    },
    {
      "order": 10,
      "phase": 1,
      "title": "Introduction and attachment plans: Stanford AI Laboratory",
      "min_minutes": 5,
      "max_minutes": 10,
      "timed": true,
      "note": "written status report published after the deadline"
    },
    {
      "order": 11,
      "phase": 1,
      "title": "Status report: ILLIAC IV project review",
      "min_minutes": 15,
      "max_minutes": 15,
      "timed": true
    },
    {
      "order": 12,
      "phase": 1,
      "title": "Status report: List machine review",
      "min_minutes": 5,
      "max_minutes": 10,
      "timed": true,
      "note": "no written status report filed"
    },
    {
      "order": 13,
      "phase": 1,
      "title": "Status report: Terminal IMP review",
      "min_minutes": 5,
      "max_minutes": 10,
      "timed": true,
      "note": "no written status report filed"
    },
    {
      "order": 14,
      "phase": 2,
      "title": "Network Information Center",
      "timed": false
    },
    {
      "order": 15,
      "phase": 2,
      "title": "Telnet",
      "timed": false
    },
    {
      "order": 16,
      "phase": 2,
      "title": "Logger Protocol",
      "timed": false,
      "note": "committee report outstanding"
    },
    {
      "order": 17,
      "phase": 2,
      "title": "Form Machine",
      "timed": false
    },
    {
      "order": 18,
      "phase": 3,
      "title": "Long range goals of the NWG",
      "timed": false
    },
    {
      "order": 19,
      "phase": 3,
      "title": "Operational goals for the next six months",
      "timed": false,
      "note": "introductory position paper published after the deadline"
    },
    {
      "order": 20,
      "phase": 3,
      "title": "More or less structure for the NWG",
      "timed": false,
      "note": "no introductory position paper"
    }
  ]
}
```

Tests are in `model_test.go` and cover the phase-one budget range with a notified override honoured, the deadline boundary in both directions, a site that filed no written status report, a phase-two topic with a committee but no report against one with no committee at all, a phase-three topic lacking its introductory paper, the agenda ordering phase one then two then three, an empty phase in each position, and every rejection listed above.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc116/) is static saved Go output, not a live backend.
