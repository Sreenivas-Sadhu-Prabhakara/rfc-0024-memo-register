# RFC 99: Network Meeting

On 22 February 1971 P. Karp of MITRE circulated a one-page note announcing the next Network Working Group meeting: Atlantic City, New Jersey, coincident with the SJCC, in the Wicker Room of the Dennis Hotel, reserved as a single continuous booking from Sunday 16 May at 8:00 pm through Thursday 20 May at 6:00 pm. A block of hotel rooms could not be reserved, so MITRE handled reservations centrally in an attempt to place every attendee in the same hotel, and prospective attendees were asked to contact Karp's secretary by telephone. The note is pure meeting logistics; it specifies nothing about the network itself.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc99.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc99.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; **updated_by: RFC 116**; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Room-booking conflict detection in a shared-calendar system; conference scheduling against a venue's held hours; block-booking and per-night occupancy forecasting for an event's hotel desk. Selected: a meeting room-window and reservation planner that takes the single held window, a set of named sessions and a set of attendee reservations, and reports which sessions fall outside the window, which sessions collide in the one room, how much of the window is actually scheduled, which attendees' stays do not cover the sessions they are expected at, how many booked centrally versus independently, and the per-night occupancy across the meeting.

RFC 99 inspires an administrative tool rather than a wire protocol: it defines no message, field or state machine, so there is nothing here to decode or simulate on the wire — the only machine-checkable content in the note is a room booking and a reservation arrangement.

## Boundaries and tradeoffs

From RFC 99: the venue (the Wicker Room of the Dennis Hotel, Atlantic City), the booked window (16 May 1971 20:00 through 20 May 1971 18:00), the fact that the booking is one continuous hold rather than a set of day bookings, and the central-reservation arrangement through MITRE. Everything else in `scenario.json` is illustrative and invented for this lab: the announcement lists no agenda, no sessions and no attendees, and the named individuals in it are not used as scenario data. The sample's over-running closing plenary and its colliding pair of Tuesday sessions were chosen by me to make both findings visible.

Rules I chose, all mine rather than the RFC's:

- **Overlap boundary.** Intervals are half-open `[start, end)`. A session that ends exactly when the next starts does not collide; one minute of real intersection does. Each colliding pair is reported once, in input order, never once per direction.
- **Occupancy night.** A stay occupies the night of arrival and does not occupy the departure night, so an *n*-night stay fills the nights dated arrival through departure minus one. A same-day arrival and departure occupies no night. Every night the booked window spans is listed even if nobody books it, and a night outside the window is listed when an attendee occupies it.
- **Attendee presence.** Reservations carry dates, not times, so an attendee is treated as present from the start of the arrival date to the end of the departure date. A session is covered only if it starts no earlier than that and ends no later.
- **Window utilisation.** Scheduled time is the union of the sessions clipped to the window, so overlapping sessions are not double-counted and an over-run adds nothing. The raw percentage is reported but is deliberately labelled over-strict on the page: the window runs continuously from Sunday evening to Thursday evening, so it spans four nights during which nothing could plausibly be scheduled. The idle figure is mostly overnight and meal time, not waste, and the percentage should not be read as a measure of how well the room was used.
- **Stay limit.** 60 nights, my bound, purely to keep the per-night loop finite.

A session outside the window, a collision and an uncovered stay are findings, not errors: the report still renders. All date and time arithmetic is pure. Plain `YYYY-MM-DDTHH:MM` timestamps and `YYYY-MM-DD` dates are parsed in UTC; no system clock, time zone or locale is consulted, so the same input always yields byte-identical output and the generated page is stable.

Rejected inputs: a booking whose end is not after its start, no sessions, more than 50 sessions, a blank or duplicate session name, a session whose end is not after its start, any timestamp or date that fails to parse, more than 200 attendees, a departure before the arrival, a requested night count that disagrees with the dates, a stay over the night limit, and an expectation naming a session the scenario does not contain.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/meeting99 < cmd/meeting99/scenario.json
go test -race ./cmd/meeting99
go vet ./cmd/meeting99
go build ./cmd/meeting99
```

Actual executed Go output:

```json
{
  "venue": "The Wicker Room, Dennis Hotel, Atlantic City, New Jersey (RFC 99)",
  "booking": {
    "start": "1971-05-16T20:00",
    "end": "1971-05-20T18:00"
  },
  "sessions": [
    {
      "name": "Opening session and introductions",
      "start": "1971-05-16T20:00",
      "end": "1971-05-16T22:00",
      "minutes": 120,
      "inside_window": true,
      "minutes_before_window": 0,
      "minutes_past_window": 0
    },
    {
      "name": "Host-host protocol review",
      "start": "1971-05-17T09:00",
      "end": "1971-05-17T12:00",
      "minutes": 180,
      "inside_window": true,
      "minutes_before_window": 0,
      "minutes_past_window": 0
    },
    {
      "name": "Terminal handling discussion",
      "start": "1971-05-17T11:00",
      "end": "1971-05-17T13:00",
      "minutes": 120,
      "inside_window": true,
      "minutes_before_window": 0,
      "minutes_past_window": 0
    },
    {
      "name": "Data transfer and file access",
      "start": "1971-05-18T09:00",
      "end": "1971-05-18T12:30",
      "minutes": 210,
      "inside_window": true,
      "minutes_before_window": 0,
      "minutes_past_window": 0
    },
    {
      "name": "Graphics display protocol",
      "start": "1971-05-19T14:00",
      "end": "1971-05-19T17:00",
      "minutes": 180,
      "inside_window": true,
      "minutes_before_window": 0,
      "minutes_past_window": 0
    },
    {
      "name": "Closing plenary and action items",
      "start": "1971-05-20T16:00",
      "end": "1971-05-20T19:30",
      "minutes": 210,
      "inside_window": false,
      "minutes_before_window": 0,
      "minutes_past_window": 90
    }
  ],
  "sessions_outside_window": 1,
  "collisions": [
    {
      "first": "Host-host protocol review",
      "second": "Terminal handling discussion",
      "overlap_minutes": 60
    }
  ],
  "window_utilisation": {
    "window_minutes": 5640,
    "scheduled_minutes": 870,
    "idle_minutes": 4770,
    "raw_percent": 15.425531914893616
  },
  "uncovered_expectations": [
    {
      "attendee": "Attendee D",
      "session": "Host-host protocol review",
      "reason": "arrives 1971-05-18, after the session starts 1971-05-17T09:00"
    },
    {
      "attendee": "Attendee E",
      "session": "Graphics display protocol",
      "reason": "departs 1971-05-18, before the session ends 1971-05-19T17:00"
    }
  ],
  "booked_centrally": 4,
  "booked_independently": 3,
  "nights": [
    {
      "date": "1971-05-16",
      "occupancy": 4,
      "busiest": false
    },
    {
      "date": "1971-05-17",
      "occupancy": 5,
      "busiest": false
    },
    {
      "date": "1971-05-18",
      "occupancy": 5,
      "busiest": false
    },
    {
      "date": "1971-05-19",
      "occupancy": 6,
      "busiest": true
    },
    {
      "date": "1971-05-20",
      "occupancy": 3,
      "busiest": false
    }
  ],
  "busiest_night": "1971-05-19",
  "busiest_night_occupancy": 6
}
```

Tests are in model_test.go: table-driven and deterministic, with no test reading the system clock. They cover a session exactly filling the window, one starting a minute early and one ending a minute late with their exact minute figures, the half-open overlap boundary in both directions, a colliding pair reported once, merged-union idle time, an attendee arriving after an expected session and another departing before one ends, per-night occupancy over a multi-night stay with the arrival night counted and the departure night excluded, and every rejection above.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc99/) is static saved Go output, not a live backend.
