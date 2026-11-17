#!/usr/bin/env bash
set -euo pipefail
go vet ./...
go test ./... -cover
printf '%s\n' 'Local validation passed.'
