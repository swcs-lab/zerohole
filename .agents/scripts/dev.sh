#!/usr/bin/env bash
# Run Go server (:3000, serves last build) and Vite dev server (:5173, proxies /api) together.
set -euo pipefail
cd "$(dirname "$0")/../.."
trap 'kill 0' EXIT
PORT="${PORT:-3000}" CGO_ENABLED=0 go run . &
(cd web && npm run dev)
