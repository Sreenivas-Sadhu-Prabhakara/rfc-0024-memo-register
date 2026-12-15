# RFC 73: Response to NWG/RFC 67

Steve Crocker wrote this one-page note on 25 September 1970, answering Bill Crowther's suggestion in NWG/RFC #67. He calls the suggestion a good one and then declines to act on it: his current policy is to encourage the most rapid implementation of the protocol in document #1, and the suggested modification should be delayed, because it seems to him most important to gain experience using the network before making changes to the protocol which are not dictated by necessity. He had polled several sites, and reports that sites with NCP implementations under way tended to agree, while sites further behind tended to want the change. On changes in general he is not opposed: he believes changes are necessary to improve the efficiency, provide greater flexibility and guarantee reliability, but suspects clearer ideas will emerge from usage. (The typescript's own header reads "Response to NWM/RFC #67"; the RFC Editor's title corrects it to NWG.)

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc73.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc73.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations, and RFC 73 is one person's policy statement rather than a specification.

## Applications and exercise

Bank API evidence reviews; cloud optimization backlogs; distributed-system experiment planning. Selected: Distinguish necessary changes from optional changes lacking operational observations.

Given a named proposed change, the rule returns `review-necessity` when the change is dictated by necessity, the one ground on which RFC 73 does not delay a change; `gather-operational-evidence` when no necessity is claimed and usage has so far produced no operational observations, which is the delay Crocker asks for; and `review-with-evidence` when no necessity is claimed but observations have emerged from usage and the change can be reviewed against them.

## Boundaries and tradeoffs

The observation count is a modern teaching input, not a quality measure or statistical proof, and nothing here automatically authorizes a change: every path ends in a review by people, as the note itself describes. RFC 73 is an administrative policy note rather than a protocol specification, so this lab is an administrative decision tool, not a protocol implementation or standards compliance. It does not model the protocol in document #1, Crowther's actual suggestion, the poll of sites, or the split Crocker found between sites already implementing and sites further behind.

Modelling choices added by this upgrade, mine rather than the RFC's: the formerly hardcoded CLI input is now data, and the scenario carries a set of named cases so the same rule runs over several proposed changes at once. Each case is one change judged at a single instant, with no history. A negative observation count is rejected per case and recorded in that case's `error` field with its decision left unset, rather than failing the whole report, so a rejected input stays visible on the hosted page beside the accepted ones. Scenario-level validation (case count 1..20, unique trimmed names of 1..100 bytes, no unknown fields, no trailing JSON, input at most 64 KiB) rejects the whole run with a nonzero exit.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/evidence73 < cmd/evidence73/scenario.json
go test -race ./cmd/evidence73
go vet ./cmd/evidence73
go build ./cmd/evidence73
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "Crowther's suggestion in NWG/RFC #67, as RFC 73 found it",
      "necessary": false,
      "samples": 0,
      "decision": "gather-operational-evidence",
      "delayed": true,
      "reason": "no necessity is claimed and no operational observations exist yet, so the change is delayed until experience using the network supplies them"
    },
    {
      "name": "A change dictated by necessity, reviewed on that ground",
      "necessary": true,
      "samples": 0,
      "decision": "review-necessity",
      "delayed": false,
      "reason": "the change is dictated by necessity, so it is reviewed on that ground rather than delayed for usage"
    },
    {
      "name": "An optional change with observations that emerged from usage",
      "necessary": false,
      "samples": 12,
      "decision": "review-with-evidence",
      "delayed": false,
      "reason": "no necessity is claimed, but 12 operational observation(s) have emerged from usage, so the change can be reviewed against them"
    },
    {
      "name": "Rejected: a negative operational observation count",
      "necessary": false,
      "samples": -1,
      "delayed": false,
      "reason": "rejected before the policy was applied",
      "error": "a change cannot have -1 operational observations: negative sample count"
    }
  ]
}
```

The first case is the input this lab used to hardcode inside `main()`; supplied as data it still yields `gather-operational-evidence`, and `TestFormerlyHardcodedCaseStillGathersEvidence` pins that.

Tests are in `model_test.go` (every combination of necessity and observation count the pre-upgrade tests covered plus negative counts, the reason text, per-case independence, and the scenario rejections: empty case list, far too many cases, blank, whitespace, untrimmed, over-long and duplicate names, and the 20-case and 100-byte boundaries) and `main_test.go` (the committed sample's computed values, HTML rendering and escaping, unknown fields, trailing JSON, oversized input, wrong types, a positional argument and output write errors).

Regenerate the page with `go run ./cmd/evidence73 -html < cmd/evidence73/scenario.json > docs/rfc73/index.html`. The [hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc73/) is static saved Go output, not a live backend.
