#!/usr/bin/env bash
set -euo pipefail
go run ./cmd/mapping139 | diff -u cmd/mapping139/expected.json -
go run ./cmd/reading140 | diff -u cmd/reading140/expected.json -
go run ./cmd/jobgate141 | diff -u cmd/jobgate141/expected.json -
go run ./cmd/timeout142 | diff -u cmd/timeout142/expected.json -
go run ./cmd/ordering143 | diff -u cmd/ordering143/expected.json -
go run ./cmd/federation144 | diff -u cmd/federation144/expected.json -
go run ./cmd/credit145 | diff -u cmd/credit145/expected.json -
go run ./cmd/projection146 | diff -u cmd/projection146/expected.json -
go run ./cmd/socket147 | diff -u cmd/socket147/expected.json -
go run ./cmd/padding148 | diff -u cmd/padding148/expected.json -
