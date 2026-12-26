# RFC 206: A User TELNET Description of an Initial Implementation

RFC 206 documents UCSB Online System User TELNET, including virtual-teletype mappings, invoking a remote system, escaping locally and resuming an existing connection. It explicitly warns that breaking network connections does not necessarily log the user out remotely. Character adaptation and the separation of local UI state, transport state and remote-session state remain relevant to modern console tooling. Its implementation description and historical TELNET environment are not production access recommendations.

Official RFC Editor metadata checked 26 December 2026: status **UNKNOWN**, source **Legacy** (no modern standards-track category listed). updates: none listed; updated_by: none listed; obsoletes: none listed; obsoleted_by: none listed. Errata URL: none listed. No listed obsoleting relationship does not establish modern suitability.

[Official text](https://www.rfc-editor.org/rfc/rfc206.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc206.json) · [RFC information](https://www.rfc-editor.org/info/rfc206)

## Applications

- Audit disconnect-without-logout scenarios for an administrative banking console.
- Test detach/resume behavior in a cloud console UI.
- Teach the difference between transport teardown and application cleanup.

## Selected exercise and tradeoffs

Choose an offline session lifecycle reducer for connect, login, escape, resume, logout and disconnect events. Starting disconnected, a connection may attach or detach locally without ending the modeled remote login. Disconnect preserves the observed remote login state; a disconnect before logout therefore signals possible remaining remote state. Invalid transitions fail without mutation. The reducer deliberately does not reconnect a previously used session; start a new object for a new connection. No actual authentication, terminal mapping, sockets, keepalive or remote logout; login events are supplied evidence, not proof. Simple explicit state avoids conflating detach and logout but cannot discover a real remote session.

Educational offline model inspired by the document, not standards compliance, historical interoperability or a production recommendation. All examples are fictional. Nothing is sent to external systems. This source is MIT licensed under the repository LICENSE.

## Run and check

Go 1.22 or later; standard library only. From repository root:

```sh
go run ./cmd/session206
go test -race ./cmd/session206
go vet ./cmd/session206
bash scripts/check-batch-0199-0208.sh
```

The CLI runs the fixed fault/boundary example below; change inputs in demo() to explore alternatives. Unit tests cover additional error and boundary behavior. expected.json pins the executable result; the batch script verifies it.

```json
{
  "State": "disconnected",
  "Used": true,
  "RemoteLoggedIn": true
}
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc206/). Hosting serves this explanation and saved Go output; there is no live Go backend. Next numerical RFC: **207**.
