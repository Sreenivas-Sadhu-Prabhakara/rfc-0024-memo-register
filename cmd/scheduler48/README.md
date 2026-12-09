# RFC 48 priority scheduler — implementation in progress

Educational finite-backlog scheduler inspired by RFC 48's proposed output priority: host-to-IMP, control, regular. Preserves FIFO within each class. This is not NCP compliance or a production scheduler. All messages are assumed ready at time zero; dynamic arrivals and starvation are not modeled.

Uses: banking control/data queue experiments; cloud job priority exercises; network output scheduling studies. Strict priority is simple but can starve lower classes under continuous arrivals.

Run from repository root:

```
printf '[{"id":"r1","class":"regular"},{"id":"c1","class":"control"}]' | go run ./cmd/scheduler48
go test -race ./cmd/scheduler48
go vet ./cmd/scheduler48
```

MIT license inherited from repository. Official source: https://www.rfc-editor.org/rfc/rfc48.txt . Status Unknown, Legacy; no listed update or obsolescence relationships in retrieved metadata. Hosting and full RFC coverage remain pending. Do not advance the completed-series checkpoint yet.
