# RFC 76: Connection-By-Name: User-Oriented Protocol

J. Bouknight, J. Madden and G. Grossman wrote this note at the University of Illinois Center for Advanced Computation on 28 October 1970, as the Center prepared to join the ARPA network early in 1971 as the first of a small class of nodes that are a port to the network only, borrowing all their computing power from other hosts such as ILLIAC IV. Their users were not data communications people, and in designing the port facility the authors found that the greatest confusion arose over having to deal with network protocol at what they called the "nitty-gritty" level of sockets and links, when those same users already referred to a disk, a line printer or a file by name in their own systems. The note therefore proposes two control-link extensions so a user can connect by name, and attaches a preliminary terminal user control language for the Center's PDP-11 port.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc76.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc76.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations, and RFC 76 is a proposal from one site that was never adopted in this form.

## Applications and exercise

Bank service catalogs; cloud service discovery teaching; distributed symbolic endpoint lookup. Selected: Resolve an exact symbolic name in an in-memory directory.

The exchange the note proposes is a request for socket number for this label, `<RFSNL> <my socket #> <0> <label>`, sent on the control link, answered by one of three acknowledgements: `<AORP> <desired socket #> <your socket #>`, the user, device or process exists and is available; `<AORN> <desired socket #> <your socket #>`, it exists but is not currently available for connection; or `<AORN> <0> <your socket #>`, no such user, device or process exists. The lookup lives at the destination host because only that host knows its own socket-number space at any given instant, which is the note's argument against the "telephone book" approach of each user keeping socket numbers. A `<label>` is a device name or a `<usercode>/<filename>` pair, and the note proposes a standard device set: `LP`, `CR`, `CP`, `PTR`, `PTP`, `MT`, `DSK`, `TTY`. This lab is the responding host's lookup: for each named case it takes a directory of labels the host has published, each with the socket number it would answer with, and resolves one requested label against it.

## Boundaries and tradeoffs

No RFSNL/AORP encoding, dynamic availability, name grammar, DNS, retries or authentication. The lab does not carry the requesting host's own socket number, does not distinguish the note's two `<AORN>` forms — "exists but unavailable" and "does not exist" are one outcome here — and has no notion of availability changing over time or of the `QUEUE` retries in the appendix's control language. It implements none of the PDP-11 terminal user control language, and nothing in it dials a socket. Missing names fail closed. Educational model, not historical compliance.

Matching is exact, byte for byte: no trimming and no case folding, so `lp` does not find the published `LP`, and `LP ` with a trailing space does not either. RFC 76's own `<char>` set for a label is upper-case letters, digits, the full stop and the comma, which makes case folding tempting; folding is deliberately not done here, because it would be a modern addition rather than the note's rule. The cost is false negatives: a label that differs from the published one only by case or surrounding space is reported as unresolved, exactly as an unknown label is, and `TestMatchingIsExact` pins that. This lab is an administrative directory lookup, not a protocol implementation.

Modelling choices added by this upgrade, and mine rather than the RFC's. The request that used to be hardcoded inside `main()` is now data: a scenario carries a set of named cases, each with its own directory and requested label, so one report can show several lookups and the committed sample pins the page. The directory is a JSON object, which carries no order, so it is echoed sorted by label. A directory of more than 50 entries is refused per case and recorded in that case's `error` field, rather than failing the whole report, as is a label that does not resolve, so a rejection stays visible on the hosted page beside the answers. Scenario-envelope validation — between 1 and 20 cases, with unique trimmed names of 1 to 100 bytes — rejects the whole run with a nonzero exit, as do unknown fields, trailing JSON and input over 64 KiB.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/names76 < cmd/names76/scenario.json
go test -race ./cmd/names76
go vet ./cmd/names76
go build ./cmd/names76
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "bank-api: the request this lab shipped with",
      "label": "bank-api",
      "directory": [
        {
          "label": "bank-api",
          "socket": "sandbox-endpoint"
        }
      ],
      "socket": "sandbox-endpoint"
    },
    {
      "name": "GROSSMAN/ALPHA: the usercode/filename label from the sample dialogue",
      "label": "GROSSMAN/ALPHA",
      "directory": [
        {
          "label": "DSK",
          "socket": "socket-17"
        },
        {
          "label": "GROSSMAN/ALPHA",
          "socket": "socket-45"
        },
        {
          "label": "LP",
          "socket": "socket-21"
        }
      ],
      "socket": "socket-45"
    },
    {
      "name": "Rejected: lp in lower case does not match the published LP",
      "label": "lp",
      "directory": [
        {
          "label": "DSK",
          "socket": "socket-17"
        },
        {
          "label": "LP",
          "socket": "socket-21"
        }
      ],
      "error": "no socket number was returned: unresolved name"
    },
    {
      "name": "Rejected: TECO is published with no socket number behind it",
      "label": "TECO",
      "directory": [
        {
          "label": "DSK",
          "socket": "socket-17"
        },
        {
          "label": "TECO",
          "socket": ""
        }
      ],
      "error": "no socket number was returned: unresolved name"
    }
  ]
}
```

The first case is the request the pre-upgrade lab hardcoded in `main()`: the label `bank-api` against the one-entry directory `{"bank-api": "sandbox-endpoint"}`. Supplied as input it still returns `sandbox-endpoint`, and `TestFormerlyHardcodedBankAPIStillResolvesSandboxEndpoint` pins that.

Tests are in `model_test.go` (the cases the pre-upgrade test covered — a published label resolving, a blank label, an unpublished label — plus a published label with no socket number behind it, exact matching against case and space variants, directory sorting and rendering, the 50-entry directory boundary, case independence, and the scenario rejections: empty case list, far too many cases, blank, whitespace, untrimmed, over-long and duplicate names) and `main_test.go` (the committed sample's computed values, HTML rendering and escaping, unknown fields, wrong directory and socket types, trailing JSON, oversized input and output write errors).

Regenerate the page with `go run ./cmd/names76 -html < cmd/names76/scenario.json > docs/rfc76/index.html`. The [hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc76/) is static saved Go output, not a live backend.
