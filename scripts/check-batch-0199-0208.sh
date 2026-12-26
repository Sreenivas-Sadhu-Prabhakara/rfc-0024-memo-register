#!/usr/bin/env bash
set -euo pipefail
go run ./cmd/tablet199 | diff -u cmd/tablet199/expected.json -
go run ./cmd/catalog200 | diff -u cmd/catalog200/expected.json -
go run ./cmd/waitgraph202 | diff -u cmd/waitgraph202/expected.json -
go run ./cmd/retry203 | diff -u cmd/retry203/expected.json -
go run ./cmd/services204 | diff -u cmd/services204/expected.json -
go run ./cmd/screen205 | diff -u cmd/screen205/expected.json -
go run ./cmd/session206 | diff -u cmd/session206/expected.json -
go run ./cmd/agenda207 | diff -u cmd/agenda207/expected.json -
go run ./cmd/cutover208 | diff -u cmd/cutover208/expected.json -
