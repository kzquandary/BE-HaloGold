#!/usr/bin/env sh
set -eu

echo "[1/6] Formatting"
test -z "$(gofmt -l .)"

echo "[2/6] GoDoc coverage"
GO111MODULE=off go run ./tools/doccheck/main.go .

echo "[3/6] Dependency verification"
go mod verify

echo "[4/6] Static analysis"
go vet ./...

echo "[5/6] Tests with race detector"
go test -race ./...

echo "[6/6] Build"
go build -trimpath ./cmd/api

echo "All quality gates passed."
