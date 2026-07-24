#!/usr/bin/env sh
set -eu
cp -n .env.example .env 2>/dev/null || true
go run ./cmd/api migrate up
go run ./cmd/api seed
go run ./cmd/api serve
