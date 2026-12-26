# RFC 205: NETCRT - a character display protocol

RFC 205 describes NETCRT for accessing UCLA CCN URSA through a virtual character display with a local buffer, cursor and keyboard. It supports server commands, readback and local/control states; buffered commands require care when synchronizing a server break. Its distinction between blanking the display and erasing the buffer is particularly useful today for stateful terminal and dashboard tests. The complete document also defines command encodings and screen-size negotiation, which this lab does not implement.

Official RFC Editor metadata checked 26 December 2026: status **UNKNOWN**, source **Legacy** (no modern standards-track category listed). updates: none listed; updated_by: none listed; obsoletes: none listed; obsoleted_by: none listed. Errata URL: none listed. No listed obsoleting relationship does not establish modern suitability.

[Official text](https://www.rfc-editor.org/rfc/rfc205.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc205.json) · [RFC information](https://www.rfc-editor.org/info/rfc205)

## Applications

- Test keyboard versus server ownership in a banking operations console.
- Teach blank-versus-erase behavior in terminal dashboards.
- Model bounded buffer updates for cloud status displays.

## Selected exercise and tradeoffs

Choose a printable-ASCII screen model with typed local/control transitions. Keyboard input is permitted only in local state; server cursor/write/blank/local operations require control state. Transmit switches to control, Reset switches to local, and blanking preserves stored text. Screen bounds are at most 80 columns by 50 rows as a lab policy. Writes validate the entire input and bounds before mutating state; no wrap, newline, wire opcodes, reverse-break synchronization or remote job entry. This reduced state model is inspectable but cannot interoperate with NETCRT.

Educational offline model inspired by the document, not standards compliance, historical interoperability or a production recommendation. All examples are fictional. Nothing is sent to external systems. This source is MIT licensed under the repository LICENSE.

## Run and check

Go 1.22 or later; standard library only. From repository root:

```sh
go run ./cmd/screen205
go test -race ./cmd/screen205
go vet ./cmd/screen205
bash scripts/check-batch-0199-0208.sh
```

The CLI runs the fixed fault/boundary example below; change inputs in demo() to explore alternatives. Unit tests cover additional error and boundary behavior. expected.json pins the executable result; the batch script verifies it.

```json
{
  "Text": "READY   JOB OK  ",
  "Cursor": 14
}
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc205/). Hosting serves this explanation and saved Go output; there is no live Go backend. Next numerical RFC: **206**.
