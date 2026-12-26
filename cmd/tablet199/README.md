# RFC 199: Suggestions for a Network Data-Tablet Graphics Protocol

In July 1971 SDC argued for a simple noninteractive graphics base with interactive extensions. Tablet input carries X/Y coordinates, pen state and sometimes timing; raw samples can be much larger than generated drawings. RFC 199 distinguishes single-shot, asynchronous, synchronous and preprocessed input. Its square-window filter accepts a point when either coordinate differs from the last accepted point by at least the window size. It also discusses smoothing, delta encoding, rejected-point counts and stroke bounds. Today the separation of acquisition, preprocessing and rendering helps telemetry and drawing systems.

Official RFC Editor metadata checked 26 December 2026: status **UNKNOWN**, source **Legacy** (no modern standards-track category listed). updates: none listed; updated_by: none listed; obsoletes: none listed; obsoleted_by: none listed. Errata URL: none listed. No listed obsoleting relationship does not establish modern suitability.

[Official text](https://www.rfc-editor.org/rfc/rfc199.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc199.json) · [RFC information](https://www.rfc-editor.org/info/rfc199)

## Applications

- Reduce noisy dashboard pointer samples.
- Explore bandwidth versus precision for cloud telemetry.
- Compare sampling filters for a fictional banking signature capture UI; this does not verify identity.

## Selected exercise and tradeoffs

Choose a square-window stroke filter. Validate all coordinates in 0..65535 and window in 0..65535 before processing; retain the first point, count skipped samples before each accepted point and report trailing skips. Equality at the boundary is accepted. Window zero retains every sample. A 4096-sample ceiling is a lab resource policy. Counts alone are not elapsed time. No smoothing, pen segmentation, wire encoding, recognition or tablet device support; returned coordinates are ordinary JSON, not RFC packets. Filtering saves volume but can discard detail.

Educational offline model inspired by the document, not standards compliance, historical interoperability or a production recommendation. All examples are fictional. Nothing is sent to external systems. This source is MIT licensed under the repository LICENSE.

## Run and check

Go 1.22 or later; standard library only. From repository root:

```sh
go run ./cmd/tablet199
go test -race ./cmd/tablet199
go vet ./cmd/tablet199
bash scripts/check-batch-0199-0208.sh
```

The CLI runs the fixed fault/boundary example below; change inputs in demo() to explore alternatives. Unit tests cover additional error and boundary behavior. expected.json pins the executable result; the batch script verifies it.

```json
{
  "Points": [
    {
      "Point": {
        "X": 100,
        "Y": 100
      },
      "RejectedBefore": 0
    },
    {
      "Point": {
        "X": 103,
        "Y": 100
      },
      "RejectedBefore": 1
    },
    {
      "Point": {
        "X": 105,
        "Y": 104
      },
      "RejectedBefore": 1
    }
  ],
  "TrailingRejected": 0
}
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc199/). Hosting serves this explanation and saved Go output; there is no live Go backend. Next numerical RFC: **200**.
