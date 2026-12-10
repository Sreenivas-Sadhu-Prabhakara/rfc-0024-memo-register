# RFC 48 priority scheduler

Educational finite-backlog scheduler inspired by RFC 48's proposed output priority: host-to-IMP, control, regular. Preserves FIFO within each class. This is not NCP compliance or a production scheduler. All messages are assumed ready at time zero; dynamic arrivals and starvation are not modeled.

Uses: banking control/data queue experiments; cloud job priority exercises; network output scheduling studies. Strict priority is simple but can starve lower classes under continuous arrivals.

Run from repository root:

```
printf '[{"id":"r1","class":"regular"},{"id":"c1","class":"control"}]' | go run ./cmd/scheduler48
go test -race ./cmd/scheduler48
go vet ./cmd/scheduler48
```

MIT license inherited from repository. Official source: https://www.rfc-editor.org/rfc/rfc48.txt . Status Unknown, Legacy; no listed update or obsolescence relationships in retrieved metadata. Public static output: https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc48/ . Local race tests, vet and build passed again; build used -buildvcs=false for this workspace. Output order h1,c1,c2,r1 was checked. Hosting serves saved actual Go output, not a running backend. RFC 48 (21 April 1970) consolidates protocol design preferences and sketches an illustrative NCP architecture, including prioritized output scheduling and layered responsibilities. Its discussion is historical and incomplete. Standalone repository creation remains unavailable through this connector; this existing public repository supplies the MIT license.
