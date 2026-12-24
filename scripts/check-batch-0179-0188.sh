#!/usr/bin/env bash
set -euo pipefail
go run ./cmd/links179 | diff -u cmd/links179/expected.json -
go run ./cmd/questionnaire180 | diff -u cmd/questionnaire180/expected.json -
go run ./cmd/modestack181 | diff -u cmd/modestack181/expected.json -
go run ./cmd/bibliography182 | diff -u cmd/bibliography182/expected.json -
go run ./cmd/mapping183 | diff -u cmd/mapping183/expected.json -
go run ./cmd/grid184 | diff -u cmd/grid184/expected.json -
go run ./cmd/copies185 | diff -u cmd/copies185/expected.json -
go run ./cmd/execute186 | diff -u cmd/execute186/expected.json -
go run ./cmd/reassembly187 | diff -u cmd/reassembly187/expected.json -
go run ./cmd/agenda188 | diff -u cmd/agenda188/expected.json -
