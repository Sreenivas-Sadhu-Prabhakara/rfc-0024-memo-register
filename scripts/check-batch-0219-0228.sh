#!/usr/bin/env bash
set -euo pipefail
go run ./cmd/index219 | diff -u cmd/index219/expected.json -
go run ./cmd/append221 | diff -u cmd/append221/expected.json -
go run ./cmd/matrix222 | diff -u cmd/matrix222/expected.json -
go run ./cmd/schedule223 | diff -u cmd/schedule223/expected.json -
go run ./cmd/placement224 | diff -u cmd/placement224/expected.json -
go run ./cmd/buttons225 | diff -u cmd/buttons225/expected.json -
go run ./cmd/mnemonic226 | diff -u cmd/mnemonic226/expected.json -
go run ./cmd/rates227 | diff -u cmd/rates227/expected.json -
go run ./cmd/padding228 | diff -u cmd/padding228/expected.json -
