#!/usr/bin/env bash
# Build the embedded bundle into bin/server. Pure Go: cgo is disabled on purpose.
set -euo pipefail
cd "$(dirname "$0")/../.."
(cd web && npm install && npm run build)
CGO_ENABLED=0 go build -o bin/server .
