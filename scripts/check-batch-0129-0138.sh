#!/usr/bin/env bash
set -euo pipefail
go run ./cmd/directory129 | diff -u cmd/directory129/expected.json -
go run ./cmd/readiness130 | diff -u cmd/readiness130/expected.json -
go run ./cmd/migration131 | diff -u cmd/migration131/expected.json -
go run ./cmd/allocation132 | diff -u cmd/allocation132/expected.json -
go run ./cmd/recovery133 | diff -u cmd/recovery133/expected.json -
go run ./cmd/agenda134 | diff -u cmd/agenda134/expected.json -
go run ./cmd/escape135 | diff -u cmd/escape135/expected.json -
go run ./cmd/accounting136 | diff -u cmd/accounting136/expected.json -
go run ./cmd/nvt137 | diff -u cmd/nvt137/expected.json -
go run ./cmd/transpose138 | diff -u cmd/transpose138/expected.json -
