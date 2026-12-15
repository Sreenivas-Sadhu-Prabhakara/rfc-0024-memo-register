# RFC 94: Some thoughts on Network Graphics

Harslem and Heafner of RAND replied in February 1971 to RFC 86's proposed network graphics data stream. They endorsed its method of interpreting data structures into display order codes, but argued the proposal was drawn too narrowly around a minimal terminal talking to a remote computational facility, and should be broadened to describe more general things, with smart programs at both ends of the connection.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc94.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc94.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. RFC 94 comments on RFC 86, which `cmd/graphics86` decodes; that commentary relationship is not recorded as a formal updates link. These are historical documents, not production protocol recommendations.

## Applications and exercise

Device capability negotiation between a client and a rendering service; sprite and instancing cost analysis in a graphics pipeline; feature-matrix review of a proposed interchange format against a fleet of hardware. Selected: Report which nodes a proposed display language restricts, what the union of declared hardware features leaves out of it, and what transmitting symbol definitions once with instances afterwards saves in bytes against full expansion.

RFC 94's concrete complaints about RFC 86's point, vector and character repertoire drive the first half: it excludes line type mode and intensity control, its maximum symbol sizes are too small for RAND's large characters, symbol origins are the centroid rather than the lower left corner of a virtual rectangle enclosing the symbol, the beam may not be advanced to the next character position under mode control for plotting, and a 7-bit ASCII is insufficient. A node declares the features its hardware has and marks the subset it requires; a required feature the proposal omits makes that node restricted. Extension 1, that the display language should encompass the union of current and anticipated network graphics hardware, is the union column: every declared feature across all nodes, and which union members the proposal is missing.

Extension 3, transmit definitions of graphics and then instances of their use, drives the second half. Define a resistor once and then send instances naming the definition with attributes, in the form `Item Name (position, size, intensity, scaling, labeling, rotation, ...)`. The lab compares the bytes for a drawing sent fully expanded, where every use carries all its primitives, against one definition plus one attribute list per instance, and computes the break-even use count above which defining first wins. A tie falls to defining: at exactly the break-even count the definition costs no more, so the symbol counts as worth defining.

## Boundaries and tradeoffs

The byte costs are supplied input, not measurements of any real display hardware, and the sample figures are illustrative. No graphics are drawn and no stream is decoded, which `cmd/graphics86` covers separately. RFC 94 proposes no concrete wire format, so none is invented here: primitives and instances are counted in supplied bytes rather than encoded. Feature names are opaque strings compared exactly, so the model cannot tell that one node's feature partly covers another's, and it does not model RFC 94's other extensions: logical as well as pictorial representation, static/dynamic partitioning, context-driven interpretation, or the data reconfiguration service of its alternate proposal. A restricted node and a symbol below its break-even are findings, not errors. Educational model, not historical compliance.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/capability94 < cmd/capability94/nodes.json
go test -race ./cmd/capability94
go vet ./cmd/capability94
go build ./cmd/capability94
```

Actual executed Go output:

```json
{
  "proposal": [
    "display characters",
    "display point",
    "draw vector",
    "execute list",
    "move beam"
  ],
  "nodes": [
    {
      "name": "RAND video graphics system",
      "declares": [
        "move beam",
        "draw vector",
        "display point",
        "display characters",
        "execute list",
        "line type mode",
        "intensity control",
        "large character size",
        "lower left symbol origin",
        "beam advance under mode control",
        "8-bit character set"
      ],
      "requires": [
        "move beam",
        "draw vector",
        "display characters",
        "intensity control",
        "large character size",
        "lower left symbol origin",
        "beam advance under mode control"
      ],
      "excluded_required": [
        "intensity control",
        "large character size",
        "lower left symbol origin",
        "beam advance under mode control"
      ],
      "restricted": true
    },
    {
      "name": "IMLAC PDS-1 minimal terminal",
      "declares": [
        "move beam",
        "draw vector",
        "display point",
        "display characters",
        "execute list"
      ],
      "requires": [
        "move beam",
        "draw vector",
        "display point",
        "display characters"
      ],
      "excluded_required": [],
      "restricted": false
    },
    {
      "name": "Utah anticipated hardware",
      "declares": [
        "move beam",
        "draw vector",
        "display point",
        "display characters",
        "execute list",
        "line type mode",
        "intensity control",
        "rotation",
        "scaling"
      ],
      "requires": [
        "draw vector",
        "line type mode"
      ],
      "excluded_required": [
        "line type mode"
      ],
      "restricted": true
    },
    {
      "name": "IBM 2250 display station",
      "declares": [
        "move beam",
        "draw vector",
        "display point",
        "display characters",
        "execute list",
        "line type mode",
        "8-bit character set"
      ],
      "requires": [
        "move beam",
        "draw vector",
        "display characters",
        "execute list"
      ],
      "excluded_required": [],
      "restricted": false
    }
  ],
  "features": [
    {
      "name": "8-bit character set",
      "in_proposal": false,
      "declared_by": [
        "RAND video graphics system",
        "IBM 2250 display station"
      ],
      "required_by": []
    },
    {
      "name": "beam advance under mode control",
      "in_proposal": false,
      "declared_by": [
        "RAND video graphics system"
      ],
      "required_by": [
        "RAND video graphics system"
      ]
    },
    {
      "name": "display characters",
      "in_proposal": true,
      "declared_by": [
        "RAND video graphics system",
        "IMLAC PDS-1 minimal terminal",
        "Utah anticipated hardware",
        "IBM 2250 display station"
      ],
      "required_by": [
        "RAND video graphics system",
        "IMLAC PDS-1 minimal terminal",
        "IBM 2250 display station"
      ]
    },
    {
      "name": "display point",
      "in_proposal": true,
      "declared_by": [
        "RAND video graphics system",
        "IMLAC PDS-1 minimal terminal",
        "Utah anticipated hardware",
        "IBM 2250 display station"
      ],
      "required_by": [
        "IMLAC PDS-1 minimal terminal"
      ]
    },
    {
      "name": "draw vector",
      "in_proposal": true,
      "declared_by": [
        "RAND video graphics system",
        "IMLAC PDS-1 minimal terminal",
        "Utah anticipated hardware",
        "IBM 2250 display station"
      ],
      "required_by": [
        "RAND video graphics system",
        "IMLAC PDS-1 minimal terminal",
        "Utah anticipated hardware",
        "IBM 2250 display station"
      ]
    },
    {
      "name": "execute list",
      "in_proposal": true,
      "declared_by": [
        "RAND video graphics system",
        "IMLAC PDS-1 minimal terminal",
        "Utah anticipated hardware",
        "IBM 2250 display station"
      ],
      "required_by": [
        "IBM 2250 display station"
      ]
    },
    {
      "name": "intensity control",
      "in_proposal": false,
      "declared_by": [
        "RAND video graphics system",
        "Utah anticipated hardware"
      ],
      "required_by": [
        "RAND video graphics system"
      ]
    },
    {
      "name": "large character size",
      "in_proposal": false,
      "declared_by": [
        "RAND video graphics system"
      ],
      "required_by": [
        "RAND video graphics system"
      ]
    },
    {
      "name": "line type mode",
      "in_proposal": false,
      "declared_by": [
        "RAND video graphics system",
        "Utah anticipated hardware",
        "IBM 2250 display station"
      ],
      "required_by": [
        "Utah anticipated hardware"
      ]
    },
    {
      "name": "lower left symbol origin",
      "in_proposal": false,
      "declared_by": [
        "RAND video graphics system"
      ],
      "required_by": [
        "RAND video graphics system"
      ]
    },
    {
      "name": "move beam",
      "in_proposal": true,
      "declared_by": [
        "RAND video graphics system",
        "IMLAC PDS-1 minimal terminal",
        "Utah anticipated hardware",
        "IBM 2250 display station"
      ],
      "required_by": [
        "RAND video graphics system",
        "IMLAC PDS-1 minimal terminal",
        "IBM 2250 display station"
      ]
    },
    {
      "name": "rotation",
      "in_proposal": false,
      "declared_by": [
        "Utah anticipated hardware"
      ],
      "required_by": []
    },
    {
      "name": "scaling",
      "in_proposal": false,
      "declared_by": [
        "Utah anticipated hardware"
      ],
      "required_by": []
    }
  ],
  "union": [
    "8-bit character set",
    "beam advance under mode control",
    "display characters",
    "display point",
    "draw vector",
    "execute list",
    "intensity control",
    "large character size",
    "line type mode",
    "lower left symbol origin",
    "move beam",
    "rotation",
    "scaling"
  ],
  "union_missing_from_proposal": [
    "8-bit character set",
    "beam advance under mode control",
    "intensity control",
    "large character size",
    "line type mode",
    "lower left symbol origin",
    "rotation",
    "scaling"
  ],
  "restricted_nodes": 2,
  "drawing": "Circuit schematic, 43 symbol instances",
  "symbols": [
    {
      "name": "resistor",
      "primitives": 8,
      "uses": 24,
      "expanded_bytes": 960,
      "defined_bytes": 348,
      "saved_bytes": 612,
      "saved_percent": 63.75,
      "break_even_uses": 3,
      "worth_defining": true
    },
    {
      "name": "capacitor",
      "primitives": 4,
      "uses": 12,
      "expanded_bytes": 240,
      "defined_bytes": 178,
      "saved_bytes": 62,
      "saved_percent": 25.833333333333332,
      "break_even_uses": 5,
      "worth_defining": true
    },
    {
      "name": "transistor",
      "primitives": 14,
      "uses": 1,
      "expanded_bytes": 70,
      "defined_bytes": 108,
      "saved_bytes": -38,
      "saved_percent": -54.285714285714285,
      "break_even_uses": 2,
      "worth_defining": false
    },
    {
      "name": "ground tick",
      "primitives": 2,
      "uses": 6,
      "expanded_bytes": 60,
      "defined_bytes": 92,
      "saved_bytes": -32,
      "saved_percent": -53.333333333333336,
      "worth_defining": false
    }
  ],
  "totals": {
    "expanded_bytes": 1330,
    "defined_bytes": 726,
    "saved_bytes": 604,
    "saved_percent": 45.41353383458647,
    "unprofitable_symbols": 2
  }
}
```

Regenerate the hosted page with `go run ./cmd/capability94 -html < cmd/capability94/nodes.json > docs/rfc94/index.html`.

The sample proposal is RFC 86's actual repertoire of move beam, draw vector, display point, display characters and execute list. Two of the four nodes are restricted: RAND's by intensity control, large character size, lower left symbol origin and beam advance under mode control, and Utah's by line type mode alone. Of the symbols, the resistor saves 612 of 960 bytes (63.8%) over 24 uses, the transistor used once costs 38 bytes more than expanding it, and the ground tick never pays off at all because a 12-byte instance costs more than the two 5-byte primitives it replaces.

Input is one JSON object with a proposal feature list, 1..50 nodes, at most 200 symbol definitions and an optional drawing. Primitive counts are 1..100000, byte costs 0..1000000 and use counts 0..100000, keeping byte totals inside int64. Rejected: no nodes, more than 50 nodes, a blank or untrimmed node, feature, symbol or drawing name, a duplicate node or symbol name, a node requiring a feature it does not declare, a drawing supplied with no definitions, a use of an undefined symbol, a zero or negative primitive count, a negative byte cost and a negative use count. Unknown fields, trailing JSON and input over 64 KiB are rejected by the CLI.

Tests are table-driven in model_test.go and assert concrete values: a node restricted by exactly one excluded feature, a fully supported node, a union no single node declares alone, break-even at the exact tie and one use either side of it, a symbol used once flagged as not worth defining, saving percentages against hand-computed figures, byte totals that are not representable in float64 to prove integer arithmetic, and every rejection above. Byte counts are int64 throughout; the percentage is one final division, never an accumulated float.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc94/) is static saved Go output, not a live backend.
