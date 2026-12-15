# RFC 104: Link 191

Jon Postel and Charley Crocker of UCLA wrote one paragraph on 25 February 1971. At the Network meeting at the University of Illinois it had been agreed to reserve a link for use in measurements, and the link chosen was the highest unassigned link — which was incorrectly calculated to be number 223. The correct number is 191. Link 191 was therefore assigned for measurement use, and use of it was to be cleared with the Liaison Officer at the Network Measurement Center (NMC). That is the whole note: a correction to a single number, published so that everyone reserved the same link.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc104.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc104.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Picking the highest free number out of a bounded space, from a table of reserved blocks, is still routine work: allocating a port or port range that nothing else claims; handing out an ID or tenant-shard range from a fixed-width identifier space; auditing a reserved-range table to find out which blocks are genuinely free and which two registries disagree about.

Selected exercise: a **highest-unassigned-link calculator**. Input is a link-number space (a first and last number) plus named reserved or assigned ranges, each labelled with the authority or purpose that claims it. The tool removes those ranges from the space, lists what remains free, and reports the highest unassigned link. It then accepts named **readings** — each naming the subset of ranges that one particular calculation took into account — and reports the highest unassigned link each reading yields, with the difference in links between consecutive readings. Two readings that differ by one overlooked block land on two different answers, which is the point.

The published numbers differ by `223 - 191 = 32`. A correction of exactly 32 links is consistent with a block of 32 links having been left out of the first calculation. That is an observation the two numbers support on their own, not a claim about what RFC 104 says.

## Boundaries and tradeoffs

- **RFC 104 gives no reason for the miscalculation.** The cause is not recorded in the document. The 32-link observation above is arithmetic, not an explanation, and nothing in this lab explains how the first calculation went wrong.
- **RFC 104 gives no link assignment table.** Every range in `scenario.json` is an illustrative reconstruction invented for this lab, chosen so that the two readings reproduce the published arithmetic. The labels ("host-to-host traffic links", "site experiment links", the two high blocks) are mine, not 1971 assignments. The 0–255 space is the 8-bit link field of the era; the contents of that field are not.
- Running this reserves no link, registers nothing and contacts nothing. The reading mechanism — the idea that a calculation is defined by the subset of ranges it counted — is also mine; RFC 104 describes no such procedure.
- The model is structural only. It does not know what a link means, how links were allocated, or who the Liaison Officer was. Overlaps are counted once and touching ranges merge, so the answer depends on coverage rather than on how the table is split up. Arithmetic is integer throughout.
- A reading that leaves no free link at all is a result, not an error: it reports no highest unassigned link. Differences are computed between consecutive readings in input order, so the ordering of the readings is part of the input.
- Rejected with an error, not a guess: an empty space (first above last), a negative first number, a space over 65536 links, no ranges, over 100 ranges, a blank range or reading name, a duplicate range name, a range outside the space, a range whose start exceeds its end, a reading naming a range that does not exist, no readings, and over 20 readings.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/link104 < cmd/link104/scenario.json
go test -race ./cmd/link104
go vet ./cmd/link104
go build ./cmd/link104
```

Actual executed Go output:

```json
{
  "space": {
    "first": 0,
    "last": 255
  },
  "space_links": 256,
  "ranges": [
    {
      "name": "Host-to-host traffic links (illustrative)",
      "start": 0,
      "end": 63,
      "claim": "Illustrative reconstruction: regular host-to-host use"
    },
    {
      "name": "Site experiment links (illustrative)",
      "start": 64,
      "end": 95,
      "claim": "Illustrative reconstruction: per-site experiments"
    },
    {
      "name": "Block 192-223 (illustrative)",
      "start": 192,
      "end": 223,
      "claim": "Illustrative reconstruction: the 32-link block the first calculation did not count"
    },
    {
      "name": "Top block 224-255 (illustrative)",
      "start": 224,
      "end": 255,
      "claim": "Illustrative reconstruction: reserved, never available for measurement"
    }
  ],
  "all_ranges": {
    "name": "Every declared range",
    "ranges": [
      "Host-to-host traffic links (illustrative)",
      "Site experiment links (illustrative)",
      "Block 192-223 (illustrative)",
      "Top block 224-255 (illustrative)"
    ],
    "assigned_links": 160,
    "free_links": 96,
    "free_ranges": [
      {
        "start": 96,
        "end": 191,
        "links": 96
      }
    ],
    "highest_unassigned_link": 191
  },
  "readings": [
    {
      "name": "First calculation, as reported in RFC 104",
      "note": "Block 192-223 not taken into account; yields 223",
      "ranges": [
        "Host-to-host traffic links (illustrative)",
        "Site experiment links (illustrative)",
        "Top block 224-255 (illustrative)"
      ],
      "assigned_links": 128,
      "free_links": 128,
      "free_ranges": [
        {
          "start": 96,
          "end": 223,
          "links": 128
        }
      ],
      "highest_unassigned_link": 223
    },
    {
      "name": "Corrected calculation",
      "note": "Block 192-223 taken into account; yields 191",
      "ranges": [
        "Host-to-host traffic links (illustrative)",
        "Site experiment links (illustrative)",
        "Block 192-223 (illustrative)",
        "Top block 224-255 (illustrative)"
      ],
      "assigned_links": 160,
      "free_links": 96,
      "free_ranges": [
        {
          "start": 96,
          "end": 191,
          "links": 96
        }
      ],
      "highest_unassigned_link": 191
    }
  ],
  "differences": [
    {
      "from": "First calculation, as reported in RFC 104",
      "to": "Corrected calculation",
      "from_highest_unassigned_link": 223,
      "to_highest_unassigned_link": 191,
      "difference_links": 32
    }
  ]
}
```

Tests are in `model_test.go`: the 223-versus-191 case asserting both numbers and the 32-link correction, overlapping ranges counted once, adjacent ranges merging, a range covering the whole space, the top of the space free versus assigned by a single-link range, a reading counting nothing, HTML escaping, and every rejection listed above.

Regenerate the page with `go run ./cmd/link104 -html < cmd/link104/scenario.json > docs/rfc104/index.html`. The [hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc104/) is static saved Go output, not a live backend; custom inputs run through the CLI.
