#!/usr/bin/env bash
set -euo pipefail
go run ./cmd/workshop169 | diff -u cmd/workshop169/expected.json -
go run ./cmd/index170 | diff -u cmd/index170/expected.json -
go run ./cmd/transparent171 | diff -u cmd/transparent171/expected.json -
go run ./cmd/rename172 | diff -u cmd/rename172/expected.json -
go run ./cmd/papers173 | diff -u cmd/papers173/expected.json -
go run ./cmd/inventory174 | diff -u cmd/inventory174/expected.json -
go run ./cmd/layout175 | diff -u cmd/layout175/expected.json -
go run ./cmd/packing176 | diff -u cmd/packing176/expected.json -
go run ./cmd/coordinates177 | diff -u cmd/coordinates177/expected.json -
go run ./cmd/attention178 | diff -u cmd/attention178/expected.json -
