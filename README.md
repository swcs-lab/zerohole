# zerohole

Vue 3 (Vite) in `web/` + Go Fiber in `server/`, packaged as one binary: the built `web/dist` is embedded and served by Fiber.

```bash
make all     # build FE dulu (npm install + vite build), baru BE (go build, CGO_ENABLED=0)
make run     # make all lalu serve di :3000 (override dengan PORT=8080)
```

- API: `GET /api/health` → `{"status":"ok","service":"zerohole","db":"ok"}`
- SQLite (pure Go, `modernc.org/sqlite`), file `zerohole.db` (`DB_PATH` to override); built with `CGO_ENABLED=0`
- Tests: `make test` (Go `go test ./...` + frontend `npm test` / Vitest)
- Frontend dev: `cd web && npm run dev` (proxies `/api` to `http://localhost:3000`)
- `go build` requires `web/dist`; build the frontend first.
- Agent rules and workflows live in `AGENTS.md` and `.agents/`.
# zerohole
