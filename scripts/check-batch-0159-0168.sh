#!/usr/bin/env bash
set -euo pipefail
go run ./cmd/catalog160 | diff -u cmd/catalog160/expected.json -
go run ./cmd/sockets161 | diff -u cmd/sockets161/expected.json -
go run ./cmd/stub162 | diff -u cmd/stub162/expected.json -
go run ./cmd/framing163 | diff -u cmd/framing163/expected.json -
go run ./cmd/revision164 | diff -u cmd/revision164/expected.json -
go run ./cmd/service165 | diff -u cmd/service165/expected.json -
go run ./cmd/commands166 | diff -u cmd/commands166/expected.json -
go run ./cmd/namespace167 | diff -u cmd/namespace167/expected.json -
go run ./cmd/distribution168 | diff -u cmd/distribution168/expected.json -
