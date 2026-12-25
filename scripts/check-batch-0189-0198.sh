#!/usr/bin/env bash
set -euo pipefail
go run ./cmd/spool189 | diff -u cmd/spool189/expected.json -
go run ./cmd/parity190 | diff -u cmd/parity190/expected.json -
go run ./cmd/display191 | diff -u cmd/display191/expected.json -
go run ./cmd/capabilities192 | diff -u cmd/capabilities192/expected.json -
go run ./cmd/evidence193 | diff -u cmd/evidence193/expected.json -
go run ./cmd/bits194 | diff -u cmd/bits194/expected.json -
go run ./cmd/schema195 | diff -u cmd/schema195/expected.json -
go run ./cmd/printer196 | diff -u cmd/printer196/expected.json -
go run ./cmd/duplex197 | diff -u cmd/duplex197/expected.json -
go run ./cmd/checkout198 | diff -u cmd/checkout198/expected.json -
