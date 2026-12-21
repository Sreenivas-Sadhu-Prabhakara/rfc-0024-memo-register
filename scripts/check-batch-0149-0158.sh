#!/usr/bin/env bash
set -euo pipefail
go run ./cmd/agenda149 | diff -u cmd/agenda149/expected.json -
go run ./cmd/queue150 | diff -u cmd/queue150/expected.json -
go run ./cmd/reorder151 | diff -u cmd/reorder151/expected.json -
go run ./cmd/readiness152 | diff -u cmd/readiness152/expected.json -
go run ./cmd/rollout153 | diff -u cmd/rollout153/expected.json -
go run ./cmd/boundary154 | diff -u cmd/boundary154/expected.json -
go run ./cmd/roster155 | diff -u cmd/roster155/expected.json -
go run ./cmd/deploygate156 | diff -u cmd/deploygate156/expected.json -
go run ./cmd/submission157 | diff -u cmd/submission157/expected.json -
go run ./cmd/control158 | diff -u cmd/control158/expected.json -
