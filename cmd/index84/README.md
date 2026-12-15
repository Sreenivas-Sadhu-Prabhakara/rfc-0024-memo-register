# RFC 84: List of NWG/RFC's 1-80

J. B. North published this catalogue on 23 December 1970, the first index of the series: for each note from NWG/RFC 1 to 80 it prints the number, a date, the NIC accession number the archive filed it under, the title, and the authors with their sites. Two numbers, 14 and 26, are printed as never issued.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc84.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc84.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Document-register integrity checks in a bank's records system; accession-number auditing in an archive or asset catalogue; release-note and ticket-index reconciliation in cloud operations. Selected: audit the catalogue against itself for gaps in the declared range, numbers listed twice, numbers outside the range, NIC numbers claimed by more than one RFC, dates that disagree with their neighbours, and per-site and per-author entry counts. RFC 84 describes no wire format, so it inspires an administrative tool rather than a protocol implementation.

## Boundaries and tradeoffs

The whole printed list is transcribed: 78 entries, every number from 1 to 80 that the note actually catalogues. The declared range is 1 to 80, as the title states; 14 and 26 are printed as never issued, carry neither a date nor a NIC number, and so appear as the two gaps rather than as entries. Findings therefore reflect the full list, not a subset. Three transcription decisions are visible in the output: RFC 59 prints no site for Edwin W. Meyer Jr., recorded as `unstated` rather than inferred from his other entries; RFC 79's `(MAC` has an unclosed parenthesis, read as MAC; and the month-only dates of RFC 18 and RFC 31 are anchored to the first of their month.

The out-of-order date check is a neighbour heuristic, not a correction. The catalogue is ordered by number and was never meant to be chronological, so a flag means only that two adjacent dates disagree: one genuinely misplaced date flags two rows, itself and the neighbour it contradicts, and undated entries are skipped so they neither anchor nor break a run. RFC 31's February 1968 is flagged this way and is far more likely a printing slip for 1970 than a 1968 document. Author names are counted exactly as printed, so S. Crocker and Steve Crocker count separately; that is reported, not merged. Gaps, repeats, out-of-range numbers and shared NIC numbers are findings, never errors. Educational model, not historical compliance.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/index84 < cmd/index84/entries.json
go test -race ./cmd/index84
go vet ./cmd/index84
go build ./cmd/index84
```

Actual executed Go output:

```json
{
  "declared_first": 1,
  "declared_last": 80,
  "declared_numbers": 80,
  "listed_entries": 78,
  "distinct_numbers_in_range": 78,
  "dated_entries": 75,
  "undated_entries": 3,
  "gaps": [
    14,
    26
  ],
  "duplicate_rfc_numbers": [],
  "out_of_range_numbers": [],
  "duplicate_nic_numbers": [],
  "out_of_order_dates": [
    {
      "rfc": 3,
      "date": "1969-04-09",
      "previous_dated": "RFC 2 (1969-04-09)",
      "next_dated": "RFC 4 (1969-03-24)",
      "note": "later than the entry after it"
    },
    {
      "rfc": 4,
      "date": "1969-03-24",
      "previous_dated": "RFC 3 (1969-04-09)",
      "next_dated": "RFC 5 (1969-06-02)",
      "note": "earlier than the entry before it"
    },
    {
      "rfc": 5,
      "date": "1969-06-02",
      "previous_dated": "RFC 4 (1969-03-24)",
      "next_dated": "RFC 6 (1969-04-10)",
      "note": "later than the entry after it"
    },
    {
      "rfc": 6,
      "date": "1969-04-10",
      "previous_dated": "RFC 5 (1969-06-02)",
      "next_dated": "RFC 7 (1969-05-05)",
      "note": "earlier than the entry before it"
    },
    {
      "rfc": 8,
      "date": "1969-05-05",
      "previous_dated": "RFC 7 (1969-05-05)",
      "next_dated": "RFC 9 (1969-05-01)",
      "note": "later than the entry after it"
    },
    {
      "rfc": 9,
      "date": "1969-05-01",
      "previous_dated": "RFC 8 (1969-05-05)",
      "next_dated": "RFC 10 (1969-07-29)",
      "note": "earlier than the entry before it"
    },
    {
      "rfc": 12,
      "date": "1969-08-26",
      "previous_dated": "RFC 11 (1969-08-01)",
      "next_dated": "RFC 13 (1969-08-20)",
      "note": "later than the entry after it"
    },
    {
      "rfc": 13,
      "date": "1969-08-20",
      "previous_dated": "RFC 12 (1969-08-26)",
      "next_dated": "RFC 15 (1969-09-25)",
      "note": "earlier than the entry before it"
    },
    {
      "rfc": 15,
      "date": "1969-09-25",
      "previous_dated": "RFC 13 (1969-08-20)",
      "next_dated": "RFC 16 (1969-08-27)",
      "note": "later than the entry after it"
    },
    {
      "rfc": 16,
      "date": "1969-08-27",
      "previous_dated": "RFC 15 (1969-09-25)",
      "next_dated": "RFC 17 (1969-08-27)",
      "note": "earlier than the entry before it"
    },
    {
      "rfc": 22,
      "date": "1969-10-17",
      "previous_dated": "RFC 21 (1969-10-17)",
      "next_dated": "RFC 23 (1969-10-16)",
      "note": "later than the entry after it"
    },
    {
      "rfc": 23,
      "date": "1969-10-16",
      "previous_dated": "RFC 22 (1969-10-17)",
      "next_dated": "RFC 24 (1969-11-21)",
      "note": "earlier than the entry before it"
    },
    {
      "rfc": 24,
      "date": "1969-11-21",
      "previous_dated": "RFC 23 (1969-10-16)",
      "next_dated": "RFC 25 (1969-10-30)",
      "note": "later than the entry after it"
    },
    {
      "rfc": 25,
      "date": "1969-10-30",
      "previous_dated": "RFC 24 (1969-11-21)",
      "next_dated": "RFC 27 (1969-12-06)",
      "note": "earlier than the entry before it"
    },
    {
      "rfc": 30,
      "date": "1970-02-04",
      "previous_dated": "RFC 29 (1970-01-19)",
      "next_dated": "RFC 31 (1968-02)",
      "note": "later than the entry after it"
    },
    {
      "rfc": 31,
      "date": "1968-02",
      "previous_dated": "RFC 30 (1970-02-04)",
      "next_dated": "RFC 32 (1969-01-31)",
      "note": "earlier than the entry before it"
    },
    {
      "rfc": 52,
      "date": "1970-07-01",
      "previous_dated": "RFC 51 (1970-05-04)",
      "next_dated": "RFC 53 (1970-06-09)",
      "note": "later than the entry after it"
    },
    {
      "rfc": 53,
      "date": "1970-06-09",
      "previous_dated": "RFC 52 (1970-07-01)",
      "next_dated": "RFC 54 (1970-06-18)",
      "note": "earlier than the entry before it"
    },
    {
      "rfc": 62,
      "date": "1970-08-03",
      "previous_dated": "RFC 61 (1970-07-17)",
      "next_dated": "RFC 63 (1970-07-31)",
      "note": "later than the entry after it"
    },
    {
      "rfc": 63,
      "date": "1970-07-31",
      "previous_dated": "RFC 62 (1970-08-03)",
      "next_dated": "RFC 65 (1970-08-29)",
      "note": "earlier than the entry before it"
    },
    {
      "rfc": 65,
      "date": "1970-08-29",
      "previous_dated": "RFC 63 (1970-07-31)",
      "next_dated": "RFC 66 (1970-08-26)",
      "note": "later than the entry after it"
    },
    {
      "rfc": 66,
      "date": "1970-08-26",
      "previous_dated": "RFC 65 (1970-08-29)",
      "next_dated": "RFC 68 (1970-08-31)",
      "note": "earlier than the entry before it"
    },
    {
      "rfc": 70,
      "date": "1970-10-15",
      "previous_dated": "RFC 69 (1970-09-22)",
      "next_dated": "RFC 71 (1970-09-25)",
      "note": "later than the entry after it"
    },
    {
      "rfc": 71,
      "date": "1970-09-25",
      "previous_dated": "RFC 70 (1970-10-15)",
      "next_dated": "RFC 72 (1970-09-28)",
      "note": "earlier than the entry before it"
    },
    {
      "rfc": 72,
      "date": "1970-09-28",
      "previous_dated": "RFC 71 (1970-09-25)",
      "next_dated": "RFC 73 (1970-09-25)",
      "note": "later than the entry after it"
    },
    {
      "rfc": 73,
      "date": "1970-09-25",
      "previous_dated": "RFC 72 (1970-09-28)",
      "next_dated": "RFC 74 (1970-10-16)",
      "note": "earlier than the entry before it"
    },
    {
      "rfc": 74,
      "date": "1970-10-16",
      "previous_dated": "RFC 73 (1970-09-25)",
      "next_dated": "RFC 75 (1970-10-14)",
      "note": "later than the entry after it"
    },
    {
      "rfc": 75,
      "date": "1970-10-14",
      "previous_dated": "RFC 74 (1970-10-16)",
      "next_dated": "RFC 76 (1970-10-28)",
      "note": "earlier than the entry before it"
    },
    {
      "rfc": 77,
      "date": "1970-11-20",
      "previous_dated": "RFC 76 (1970-10-28)",
      "next_dated": "RFC 79 (1970-11-16)",
      "note": "later than the entry after it"
    },
    {
      "rfc": 79,
      "date": "1970-11-16",
      "previous_dated": "RFC 77 (1970-11-20)",
      "next_dated": "RFC 80 (1970-12-01)",
      "note": "earlier than the entry before it"
    }
  ],
  "site_counts": [
    {
      "name": "UCLA",
      "entries": 41
    },
    {
      "name": "MAC",
      "entries": 7
    },
    {
      "name": "BBN",
      "entries": 6
    },
    {
      "name": "RAND",
      "entries": 5
    },
    {
      "name": "HARV",
      "entries": 4
    },
    {
      "name": "LINC",
      "entries": 4
    },
    {
      "name": "ARC",
      "entries": 3
    },
    {
      "name": "SDC",
      "entries": 3
    },
    {
      "name": "SRI",
      "entries": 3
    },
    {
      "name": "UCSB",
      "entries": 3
    },
    {
      "name": "UTAH",
      "entries": 2
    },
    {
      "name": "ILL",
      "entries": 1
    },
    {
      "name": "unstated",
      "entries": 1
    }
  ],
  "author_counts": [
    {
      "name": "S. Crocker (UCLA)",
      "entries": 14
    },
    {
      "name": "Steve Crocker (UCLA)",
      "entries": 10
    },
    {
      "name": "J. Postel (UCLA)",
      "entries": 6
    },
    {
      "name": "E. Harslem (RAND)",
      "entries": 5
    },
    {
      "name": "J. Heafner (RAND)",
      "entries": 5
    },
    {
      "name": "Vint Cerf (UCLA)",
      "entries": 5
    },
    {
      "name": "G. Deloche (UCLA)",
      "entries": 4
    },
    {
      "name": "Dave Walden (BBN)",
      "entries": 3
    },
    {
      "name": "M. Elie (UCLA)",
      "entries": 3
    },
    {
      "name": "Bill English (ARC)",
      "entries": 2
    },
    {
      "name": "J. White (UCSB)",
      "entries": 2
    },
    {
      "name": "John E. Kreznar (SDC)",
      "entries": 2
    },
    {
      "name": "John Newkirk (HARV)",
      "entries": 2
    },
    {
      "name": "Mike Kraley (HARV)",
      "entries": 2
    },
    {
      "name": "A. Bhushan (MAC)",
      "entries": 1
    },
    {
      "name": "A. G. Nemeth (LINC)",
      "entries": 1
    },
    {
      "name": "A. Kandsberg (SDC)",
      "entries": 1
    },
    {
      "name": "A. Shohani (SDC)",
      "entries": 1
    },
    {
      "name": "B. Duvall (SRI)",
      "entries": 1
    },
    {
      "name": "Bob Flegal (UTAH)",
      "entries": 1
    },
    {
      "name": "C. Stephen Carr (UTAH)",
      "entries": 1
    },
    {
      "name": "Daniel Borrow (BBN)",
      "entries": 1
    },
    {
      "name": "Dave Black (HARV)",
      "entries": 1
    },
    {
      "name": "Dietrich Vedder (MAC)",
      "entries": 1
    },
    {
      "name": "E. I. Ancona (LINC)",
      "entries": 1
    },
    {
      "name": "E. Shapiro (SRI)",
      "entries": 1
    },
    {
      "name": "E. W. Meyer Jr. (MAC)",
      "entries": 1
    },
    {
      "name": "Ed Belove (HARV)",
      "entries": 1
    },
    {
      "name": "Edwin W. Meyer Jr. (MAC)",
      "entries": 1
    },
    {
      "name": "Edwin W. Meyer Jr. (unstated)",
      "entries": 1
    },
    {
      "name": "Edwin W. Meyer, Jr. (MAC)",
      "entries": 1
    },
    {
      "name": "G. Gregg (UCSB)",
      "entries": 1
    },
    {
      "name": "G. Grossman (ILL)",
      "entries": 1
    },
    {
      "name": "J. Bouknight (ILL)",
      "entries": 1
    },
    {
      "name": "J. Madden (ILL)",
      "entries": 1
    },
    {
      "name": "J. Newkirk (HARV)",
      "entries": 1
    },
    {
      "name": "J. Rulifson (SRI)",
      "entries": 1
    },
    {
      "name": "John Melvin (ARC)",
      "entries": 1
    },
    {
      "name": "Jon Postel (UCLA)",
      "entries": 1
    },
    {
      "name": "Lamar G. Farquar (UTAH)",
      "entries": 1
    },
    {
      "name": "M. Kraley (HARV)",
      "entries": 1
    },
    {
      "name": "M. Wingfield (UCLA)",
      "entries": 1
    },
    {
      "name": "R. Long (SDC)",
      "entries": 1
    },
    {
      "name": "R.D. Bressler (MAC)",
      "entries": 1
    },
    {
      "name": "Richard Kalin (LINC)",
      "entries": 1
    },
    {
      "name": "Robert Kahn (BBN)",
      "entries": 1
    },
    {
      "name": "Stephen M. Wolfe (UCLA)",
      "entries": 1
    },
    {
      "name": "T. P. Skinner (MAC)",
      "entries": 1
    },
    {
      "name": "Tjaart Schipper (UCLA)",
      "entries": 1
    },
    {
      "name": "V. Cerf (UCLA)",
      "entries": 1
    },
    {
      "name": "W. Crowther (BBN)",
      "entries": 1
    },
    {
      "name": "William R. Sutherland (LINC)",
      "entries": 1
    }
  ],
  "busiest_sites": [
    {
      "name": "UCLA",
      "entries": 41
    },
    {
      "name": "MAC",
      "entries": 7
    },
    {
      "name": "BBN",
      "entries": 6
    }
  ],
  "total_findings": 32
}
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc84/) is static saved Go output, not a live backend; regenerate it with `go run ./cmd/index84 -html < cmd/index84/entries.json > docs/rfc84/index.html`, which CI checks for drift.
