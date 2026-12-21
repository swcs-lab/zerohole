---
name: build-verify
description: Run the test suites, build the Vue bundle, embed it into a pure-Go binary, and smoke-test the served app. Use before every commit or when checking that the binary serves the frontend.
---

# build-verify

0. Tests first: `go test ./...` and `(cd web && npm test)` — both must pass.
1. `cd web && npm run build` — must produce `web/dist/index.html` + `web/dist/assets/*`.
2. `cd .. && CGO_ENABLED=0 go build -o bin/server .` (pure Go; must succeed with cgo disabled) — fails if `web/dist` is missing.
3. Start it on a scratch port: `PORT=3100 ./bin/server &`.
4. Smoke test:
   - `curl -s localhost:3100/api/health` → `{"status":"ok","service":"zerohole","db":"ok"}`
   - `curl -s -o /dev/null -w '%{http_code}' localhost:3100/` → `200`
   - `curl -s -o /dev/null -w '%{http_code}' localhost:3100/anything` → `200` (SPA fallback)
   - `curl -s localhost:3100/api/nope` → `{"error":"not found"}` 404
5. Kill the server. Report any failing step verbatim.
