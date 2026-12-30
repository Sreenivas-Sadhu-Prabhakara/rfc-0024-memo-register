#!/usr/bin/env bash
set -euo pipefail
go run ./cmd/contract209 | diff -u cmd/contract209/expected.json -
go run ./cmd/credit210 | diff -u cmd/credit210/expected.json -
go run ./cmd/distribution211 | diff -u cmd/distribution211/expected.json -
go run ./cmd/revision212 | diff -u cmd/revision212/expected.json -
go run ./cmd/units213 | diff -u cmd/units213/expected.json -
go run ./cmd/checkpoint214 | diff -u cmd/checkpoint214/expected.json -
go run ./cmd/budget215 | diff -u cmd/budget215/expected.json -
go run ./cmd/abbrev216 | diff -u cmd/abbrev216/expected.json -
go run ./cmd/migration217 | diff -u cmd/migration217/expected.json -
go run ./cmd/ownership218 | diff -u cmd/ownership218/expected.json -
