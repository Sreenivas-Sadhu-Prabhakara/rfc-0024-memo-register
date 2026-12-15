# RFC 85: Network Working Group meeting

Steve Crocker wrote this one-page announcement at U.C.L.A. on 28 December 1970. It records the meeting policy the Network Working Group had agreed at Houston that November — general meetings approximately every three months, the Spring and Fall ones synchronized to the Joint Computer Conferences, the rest moved around to spread the burden of hosting and expose the group to the various sites — and fixes the next meeting for 17, 18 and 19 February at the Illini Union, University of Illinois, with prospective attendees asked to contact Phyllis Ewing by the end of January and to arrive sometime on the seventeenth.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc85.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc85.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Working-group and standards-body meeting scheduling; release-train cadence planning; conference-anchored event calendars with rotating venues. Selected: a meeting-cadence planner that projects the next meetings from a policy, snaps the Spring and Fall slots to supplied conference anchors while reporting the drift, derives and checks RSVP deadlines, flags off-cadence gaps, and proposes a host for every unanchored meeting by picking the site that has hosted least recently. RFC 85 is an administrative announcement, so it inspires an administrative tool rather than a wire protocol.

## Boundaries and tradeoffs

"Approximately every three months" is imprecise, so the cadence tolerance is an input and is printed on every report rather than guessed by the tool. The conference anchor dates are supplied as input too: the tool knows nothing about any Joint Computer Conference, and the candidate sites' hosting record is illustrative input, not a historical record. The as-of date is an input and the system clock is never read, so the same input always yields the same report. Cadence runs from the date a meeting actually starts, so an anchored meeting's drift carries into the next interval instead of being corrected away. Month arithmetic uses Go's calendar normalization, so an interval from the 29th, 30th or 31st into a shorter month lands in the following month. Educational model, not historical compliance.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/cadence85 < cmd/cadence85/meetings.json
go test -race ./cmd/cadence85
go vet ./cmd/cadence85
go build ./cmd/cadence85
```

Actual executed Go output:

```json
{
  "as_of": "1971-01-15",
  "interval_months": 3,
  "tolerance_days": 7,
  "rsvp_lead_days": 17,
  "scheduled_meetings": 2,
  "projected_meetings": 5,
  "flagged_meetings": 1,
  "meetings": [
    {
      "sequence": 1,
      "name": "Houston general meeting",
      "start": "1970-11-17",
      "end": "1970-11-19",
      "projected": false,
      "anchored": false,
      "drift_days": 0,
      "host": "Fall Joint Computer Conference, Houston",
      "host_proposed": false,
      "rsvp_by": "1970-10-31",
      "flags": [
        "RSVP deadline passed"
      ]
    },
    {
      "sequence": 2,
      "name": "Illini Union general meeting",
      "start": "1971-02-17",
      "end": "1971-02-19",
      "projected": false,
      "anchored": false,
      "drift_days": 0,
      "host": "University of Illinois",
      "host_proposed": false,
      "rsvp_by": "1971-01-31",
      "gap_days": 92,
      "cadence_deviation_days": 0,
      "flags": []
    },
    {
      "sequence": 3,
      "name": "Spring Joint Computer Conference 1971",
      "start": "1971-05-18",
      "end": "1971-05-20",
      "projected": true,
      "anchored": true,
      "anchor": "Spring Joint Computer Conference 1971",
      "naive_start": "1971-05-17",
      "drift_days": 1,
      "host": "Atlantic City",
      "host_proposed": false,
      "rsvp_by": "1971-05-01",
      "gap_days": 90,
      "cadence_deviation_days": 1,
      "flags": []
    },
    {
      "sequence": 4,
      "name": "Projected meeting 4",
      "start": "1971-08-18",
      "end": "1971-08-20",
      "projected": true,
      "anchored": false,
      "naive_start": "1971-08-18",
      "drift_days": 0,
      "host": "Massachusetts Institute of Technology",
      "host_proposed": true,
      "rsvp_by": "1971-08-01",
      "gap_days": 92,
      "cadence_deviation_days": 0,
      "flags": []
    },
    {
      "sequence": 5,
      "name": "Fall Joint Computer Conference 1971",
      "start": "1971-11-16",
      "end": "1971-11-18",
      "projected": true,
      "anchored": true,
      "anchor": "Fall Joint Computer Conference 1971",
      "naive_start": "1971-11-18",
      "drift_days": -2,
      "host": "Las Vegas",
      "host_proposed": false,
      "rsvp_by": "1971-10-30",
      "gap_days": 90,
      "cadence_deviation_days": -2,
      "flags": []
    },
    {
      "sequence": 6,
      "name": "Projected meeting 6",
      "start": "1972-02-16",
      "end": "1972-02-18",
      "projected": true,
      "anchored": false,
      "naive_start": "1972-02-16",
      "drift_days": 0,
      "host": "University of Utah",
      "host_proposed": true,
      "rsvp_by": "1972-01-30",
      "gap_days": 92,
      "cadence_deviation_days": 0,
      "flags": []
    },
    {
      "sequence": 7,
      "name": "Spring Joint Computer Conference 1972",
      "start": "1972-05-16",
      "end": "1972-05-18",
      "projected": true,
      "anchored": true,
      "anchor": "Spring Joint Computer Conference 1972",
      "naive_start": "1972-05-16",
      "drift_days": 0,
      "host": "Atlantic City",
      "host_proposed": false,
      "rsvp_by": "1972-04-29",
      "gap_days": 90,
      "cadence_deviation_days": 0,
      "flags": []
    }
  ]
}
```

The sample policy is RFC 85's own: a three-month target, a 17-day RSVP lead (17 February minus 17 days is 31 January, the memo's "end of January"), the Houston meeting of November 1970 and the Illini Union meeting of 17–19 February 1971 as the meetings already scheduled, and a fixed as-of date of 15 January 1971 — the point from which the memo was looking forward. Against that date the Houston RSVP has passed and the Illini one has not. Tests are in model_test.go and cover year-boundary projection, anchor snapping in both directions, RSVP arithmetic across a month boundary, passed and unpassed deadlines, flagged and unflagged cadence gaps, host rotation including sites that have never hosted, 29 February 2024, and every rejection.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc85/) is static saved Go output, not a live backend.
