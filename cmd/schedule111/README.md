# RFC 111: Pressure from the Chairman

Steve Crocker of UCLA wrote two pages under that heading on 31 March 1971. It was time, he said, to set serious schedules for the implementation of NCPs and Telnets, and John Heafner of Rand had agreed to monitor each site's progress and test its implementation. Network Liaison Contacts were made responsible for preparing a schedule and informing John; John was made responsible for prodding Host teams to produce the requisite schedule, software and documentation, for testing the advertised implementations, and for probing and understanding the reasons for unseemly delays -- and was thereby, the note adds, now the right person to complain to about ambiguities, insufficiencies and misunderstandings of the protocols. The note demands dates for seven things and publishes not one schedule.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc111.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc111.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy, author S.D. Crocker; **updates: RFC 107**; **updated_by: RFC 130**; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

Item (a) is explicitly an NCP per Document #1 *as modified by RFC 107*, which is the relationship the metadata records; RFC 130 is the later note that updates this one. A sibling lab, `cmd/readiness101`, keeps the RFC 101 readiness register from the Urbana meeting of the month before: who had an IMP connected and whose NCP ran, as reported round the table. This lab modifies nothing there and repeats none of its milestone logic. Its question is a different one: per-site schedules against seven named deliverables, and the one person made responsible for collecting them.

## Applications and exercise

Three modern uses of the same shape: tracking a staged rollout where each team files its own dates against a fixed list of deliverables; dependency-aware delivery plans, where a date for a dependent item earlier than its dependency's date is worth a second look; and supplier or vendor onboarding registers, where the headline is who has not returned the form at all.

Selected: an **implementation schedule tracker**. Input is the seven deliverables, a set of sites each with its liaison contact and its filed dates (any deliverable may be unfiled), an as-of date and the target date the chairman is pressing for. Per site it reports which deliverables have filed dates, **which are missing entirely** -- the headline, since the note exists to extract schedules from sites that have not filed one -- the latest filed date, any date already behind the as-of date, which is a missed commitment rather than a plan, and any date beyond the target. Per deliverable it reports how many sites have filed, the earliest and latest dates filed, and the sites yet to file. It flags **questionable ordering** where a Telnet date precedes the site's NCP date, and it closes with a **chase list** naming the sites with unfiled deliverables or missed commitments, each with its liaison contact, because RFC 111 makes exactly that someone's job.

RFC 111 inspires an administrative tool rather than a wire protocol: it defines nothing to put on a wire, it demands dates and names a monitor, so the exercise computes over filings, not octets.

The seven deliverables and their stable keys:

| Key | Letter as published | Item |
|---|---|---|
| `ncp` | (a) | implementation of an NCP according to Document #1 as modified by RFC 107 |
| `user_telnet` | (b) | a user-Telnet enabling local users to login to foreign Hosts |
| `server_telnet` | (c) | a server-Telnet enabling foreign users to login on your Host |
| `connecting_doc` | (d) | documentation of the mechanism for connecting to and logging in to your Host |
| `accounts_doc` | (e) | documentation of the mechanism for obtaining job numbers, passwords, etc. |
| `services_doc` | (f) | documentation of the services available on your Host |
| `regular_operation` | (e) a second time, as published | regular operation at advertised hours |

**The duplicate label is in the source, not a typo here.** RFC 111 letters its final item "(e)" a second time rather than "(g)", so two of the seven items carry the letter (e). The lab reproduces the letters as published and does not silently renumber them; the quirk is reported in the JSON as `source_quirk` and on the HTML page. Because the letters are not unique, every filing is keyed by the stable key in the table above -- those keys are this lab's own invention -- so the duplicate letter cannot create an ambiguity in the data. A scenario must list exactly those seven keys.

The rules the tracker applies:

- Dates are plain `YYYY-MM-DD`, parsed in UTC, and must round-trip, so `1971-4-15` and `1971-02-30` are rejected while a real leap day such as `1972-02-29` is accepted.
- A deliverable with no entry in a site's `filed` map is **missing entirely**. A site with none of the seven filed is reported as having filed no schedule at all.
- A filed date **strictly before** the as-of date is a missed commitment. A date **equal** to the as-of date is due that day and is not missed.
- A filed date after the target date is reported as beyond target.
- A `user_telnet` or `server_telnet` date earlier than the same site's `ncp` date is **questionable ordering**. Equal dates are not flagged, and a site that filed no NCP date cannot be checked.
- The chase list holds sites with unfiled deliverables or missed commitments. Questionable ordering alone does not chase a site, though it is listed as a reason once the site is on the list for something else.
- Missing filings, missed commitments, beyond-target dates and questionable ordering are findings, not errors: the report is still produced and the exit status is zero.

`plan` returns an error, and never panics, for: no sites; more than 50 sites; a blank site name; a blank or absent liaison contact; any date that fails to parse, whether as-of, target or filed; a filed date for a deliverable key that does not exist; a duplicate site name; no deliverables; a deliverable list that is not exactly the seven, whether by length, an unknown key or the same key twice; and a missing or blank as-of date.

## Boundaries and tradeoffs

**The dates are illustrative and are mine, not history.** RFC 111 asks every site for a schedule and publishes none, so no row in `scenario.json` can be transcribed from the note; every site, liaison and date there is constructed to exercise the tracker. The `transcribed` field exists for symmetry with sibling labs and is `false` on every row. Liaison contacts are written as roles, "UCLA network liaison contact" and the like, because the note does not say who held them; the only person it names is John Heafner of Rand, the monitor.

**The ordering check is my inference, not the note's requirement.** RFC 111 states no ordering among the seven items at all. The lab infers that both Telnets depend on the NCP of item (a) and therefore reports a Telnet dated before the NCP as questionable, never as an error and never as grounds on its own for chasing a site, since a site may have had good reasons for the dates it filed.

The duplicate `(e)` label is reproduced rather than corrected, as described above, and the stable keys that work around it are mine.

The as-of date and the target are inputs, never the system clock, so a given scenario always yields the same report and the committed HTML page regenerates byte for byte.

Also mine, and marked as such: the seven keys and their paraphrased text, the 50-site cap, the decision that a date equal to the as-of date is not yet missed, the beyond-target column, and the chase-list triggers.

The tracker verifies nothing. It cannot tell a filed date from a met one, nor a schedule from a plausible fiction, which is exactly why RFC 111 asked John Heafner to test the advertised implementations rather than read the schedules. It models no dependency beyond the one Telnet-on-NCP inference, does not weight the seven items, does not track revisions to a filed date, and learns nothing about whether a site replied at all beyond the absence of filings.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/schedule111 < cmd/schedule111/scenario.json
go test -race ./cmd/schedule111
go vet ./cmd/schedule111
go build ./cmd/schedule111
```

The page is regenerated with `go run ./cmd/schedule111 -html < cmd/schedule111/scenario.json > docs/rfc111/index.html`.

Actual executed Go output:

```json
{
  "as_of": "1971-04-15",
  "target": "1971-09-01",
  "source_quirk": "RFC 111 letters its final item \"(e)\" a second time rather than \"(g)\", so two of the seven items carry the label (e). The letters are reproduced as published; each deliverable also carries a stable key, and the tracker keys every filing by that, never by letter.",
  "sites": [
    {
      "name": "UCLA-NMC",
      "liaison": "UCLA network liaison contact",
      "filed": [
        {
          "key": "ncp",
          "date": "1971-04-15"
        },
        {
          "key": "user_telnet",
          "date": "1971-05-03"
        },
        {
          "key": "server_telnet",
          "date": "1971-05-17"
        },
        {
          "key": "connecting_doc",
          "date": "1971-05-24"
        },
        {
          "key": "accounts_doc",
          "date": "1971-05-24"
        },
        {
          "key": "services_doc",
          "date": "1971-06-07"
        },
        {
          "key": "regular_operation",
          "date": "1971-06-21"
        }
      ],
      "missing": [],
      "complete": true,
      "nothing_filed": false,
      "latest_filed_date": "1971-06-21",
      "missed_commitments": [],
      "beyond_target": [],
      "questionable_ordering": [],
      "transcribed_from_rfc111": false
    },
    {
      "name": "SRI-ARC",
      "liaison": "SRI-ARC network liaison contact",
      "filed": [
        {
          "key": "ncp",
          "date": "1971-04-19"
        },
        {
          "key": "user_telnet",
          "date": "1971-05-10"
        },
        {
          "key": "server_telnet",
          "date": "1971-06-01"
        },
        {
          "key": "connecting_doc",
          "date": "1971-06-14"
        },
        {
          "key": "accounts_doc",
          "date": "1971-06-14"
        }
      ],
      "missing": [
        "services_doc",
        "regular_operation"
      ],
      "complete": false,
      "nothing_filed": false,
      "latest_filed_date": "1971-06-14",
      "missed_commitments": [],
      "beyond_target": [],
      "questionable_ordering": [],
      "transcribed_from_rfc111": false
    },
    {
      "name": "UCSB",
      "liaison": "UCSB network liaison contact",
      "filed": [
        {
          "key": "ncp",
          "date": "1971-06-01"
        },
        {
          "key": "user_telnet",
          "date": "1971-05-03"
        },
        {
          "key": "server_telnet",
          "date": "1971-06-15"
        },
        {
          "key": "connecting_doc",
          "date": "1971-06-28"
        },
        {
          "key": "accounts_doc",
          "date": "1971-07-05"
        },
        {
          "key": "services_doc",
          "date": "1971-07-05"
        },
        {
          "key": "regular_operation",
          "date": "1971-08-02"
        }
      ],
      "missing": [],
      "complete": true,
      "nothing_filed": false,
      "latest_filed_date": "1971-08-02",
      "missed_commitments": [],
      "beyond_target": [],
      "questionable_ordering": [
        "user_telnet is dated 1971-05-03, before the NCP date 1971-06-01, though user_telnet depends on the NCP"
      ],
      "transcribed_from_rfc111": false
    },
    {
      "name": "UTAH",
      "liaison": "Utah network liaison contact",
      "filed": [
        {
          "key": "ncp",
          "date": "1971-02-15"
        },
        {
          "key": "user_telnet",
          "date": "1971-03-29"
        },
        {
          "key": "connecting_doc",
          "date": "1971-07-12"
        }
      ],
      "missing": [
        "server_telnet",
        "accounts_doc",
        "services_doc",
        "regular_operation"
      ],
      "complete": false,
      "nothing_filed": false,
      "latest_filed_date": "1971-07-12",
      "missed_commitments": [
        {
          "key": "ncp",
          "date": "1971-02-15"
        },
        {
          "key": "user_telnet",
          "date": "1971-03-29"
        }
      ],
      "beyond_target": [],
      "questionable_ordering": [],
      "transcribed_from_rfc111": false
    },
    {
      "name": "MIT-MULTICS",
      "liaison": "MIT-Multics network liaison contact",
      "filed": [],
      "missing": [
        "ncp",
        "user_telnet",
        "server_telnet",
        "connecting_doc",
        "accounts_doc",
        "services_doc",
        "regular_operation"
      ],
      "complete": false,
      "nothing_filed": true,
      "missed_commitments": [],
      "beyond_target": [],
      "questionable_ordering": [],
      "transcribed_from_rfc111": false
    },
    {
      "name": "RAND",
      "liaison": "RAND network liaison contact",
      "filed": [
        {
          "key": "ncp",
          "date": "1971-04-26"
        },
        {
          "key": "user_telnet",
          "date": "1971-05-24"
        },
        {
          "key": "server_telnet",
          "date": "1971-07-19"
        },
        {
          "key": "services_doc",
          "date": "1971-08-16"
        },
        {
          "key": "regular_operation",
          "date": "1971-11-01"
        }
      ],
      "missing": [
        "connecting_doc",
        "accounts_doc"
      ],
      "complete": false,
      "nothing_filed": false,
      "latest_filed_date": "1971-11-01",
      "missed_commitments": [],
      "beyond_target": [
        {
          "key": "regular_operation",
          "date": "1971-11-01"
        }
      ],
      "questionable_ordering": [],
      "transcribed_from_rfc111": false
    }
  ],
  "deliverables": [
    {
      "key": "ncp",
      "source_label": "(a)",
      "text": "implementation of an NCP according to Document #1 as modified by RFC 107",
      "sites_filed": 5,
      "sites_total": 6,
      "earliest_filed": "1971-02-15",
      "latest_filed": "1971-06-01",
      "sites_yet_to_file": [
        "MIT-MULTICS"
      ]
    },
    {
      "key": "user_telnet",
      "source_label": "(b)",
      "text": "implementation of a user-Telnet enabling local users to login to foreign Hosts",
      "sites_filed": 5,
      "sites_total": 6,
      "earliest_filed": "1971-03-29",
      "latest_filed": "1971-05-24",
      "sites_yet_to_file": [
        "MIT-MULTICS"
      ]
    },
    {
      "key": "server_telnet",
      "source_label": "(c)",
      "text": "implementation of a server-Telnet enabling foreign users to login on your Host",
      "sites_filed": 4,
      "sites_total": 6,
      "earliest_filed": "1971-05-17",
      "latest_filed": "1971-07-19",
      "sites_yet_to_file": [
        "UTAH",
        "MIT-MULTICS"
      ]
    },
    {
      "key": "connecting_doc",
      "source_label": "(d)",
      "text": "documentation of the mechanism for connecting to and logging in to your Host",
      "sites_filed": 4,
      "sites_total": 6,
      "earliest_filed": "1971-05-24",
      "latest_filed": "1971-07-12",
      "sites_yet_to_file": [
        "MIT-MULTICS",
        "RAND"
      ]
    },
    {
      "key": "accounts_doc",
      "source_label": "(e)",
      "text": "documentation of the mechanism for obtaining job numbers, passwords, etc. to your Host",
      "sites_filed": 3,
      "sites_total": 6,
      "earliest_filed": "1971-05-24",
      "latest_filed": "1971-07-05",
      "sites_yet_to_file": [
        "UTAH",
        "MIT-MULTICS",
        "RAND"
      ]
    },
    {
      "key": "services_doc",
      "source_label": "(f)",
      "text": "documentation of the services available on your Host",
      "sites_filed": 3,
      "sites_total": 6,
      "earliest_filed": "1971-06-07",
      "latest_filed": "1971-08-16",
      "sites_yet_to_file": [
        "SRI-ARC",
        "UTAH",
        "MIT-MULTICS"
      ]
    },
    {
      "key": "regular_operation",
      "source_label": "(e) as published, the seventh item",
      "text": "regular operation at advertised hours",
      "sites_filed": 3,
      "sites_total": 6,
      "earliest_filed": "1971-06-21",
      "latest_filed": "1971-11-01",
      "sites_yet_to_file": [
        "SRI-ARC",
        "UTAH",
        "MIT-MULTICS"
      ]
    }
  ],
  "chase_list": [
    {
      "site": "SRI-ARC",
      "liaison": "SRI-ARC network liaison contact",
      "reasons": [
        "2 deliverable(s) unfiled: services_doc, regular_operation"
      ]
    },
    {
      "site": "UTAH",
      "liaison": "Utah network liaison contact",
      "reasons": [
        "4 deliverable(s) unfiled: server_telnet, accounts_doc, services_doc, regular_operation",
        "2 commitment(s) already past as of 1971-04-15: ncp 1971-02-15, user_telnet 1971-03-29"
      ]
    },
    {
      "site": "MIT-MULTICS",
      "liaison": "MIT-Multics network liaison contact",
      "reasons": [
        "has filed no schedule at all"
      ]
    },
    {
      "site": "RAND",
      "liaison": "RAND network liaison contact",
      "reasons": [
        "2 deliverable(s) unfiled: connecting_doc, accounts_doc"
      ]
    }
  ],
  "complete_sites": 2,
  "sites_with_nothing_filed": 1,
  "missed_commitments": 2,
  "sites_with_questionable_ordering": 1
}
```

Tests are in `model_test.go`: a site with all seven filed reported complete, a site missing exactly two reported with exactly those two, the missed-commitment boundary one day either side of the as-of date and on it, the Telnet-before-NCP flag and its reverse, per-deliverable earliest and latest, the chase list holding exactly the sites with findings, a leap-day scenario, the fifty-site cap from both sides, HTML escaping, and every rejection listed above. No test reads the system clock.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc111/) is static saved Go output, not a live backend. Source, tests and instructions: <https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register>.
