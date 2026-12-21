# Backend rules (Go + Fiber, folder `server/`)

- Layering, one job per package:
  - `server/config` — settings from env only (`config.Load()`: `PORT`, `DB_PATH`).
  - `server/repository` — SQLite access. Driver is `modernc.org/sqlite` (pure Go).
  - `server/service` — business logic + DTOs, no Fiber imports.
  - `server/handler` — HTTP layer. Depends on an interface it declares itself (`HealthChecker`), never on the concrete service.
  - `server/router` — route/middleware registration, incl. the SPA static mount.
  - `server/app.go` — composition root: the only place wiring concrete implementations.
- Root `main.go` is bootstrap only: `go:embed all:web/dist`, `config.Load()`, `server.New(...)`, `Listen`.
  - The embed stays at root because `go:embed` cannot reference `../`.
- Every new dependency enters a layer through a constructor param (`NewX(dep)`); no package-level singletons or globals.
- API routes live under `/api`. Unknown `/api/*` returns JSON 404; everything else falls back to `index.html`.
- `go build` needs `web/dist` to exist — run the frontend build first.

## Pure Go (no cgo)
- `CGO_ENABLED=0` is used in `Makefile` and `.agents/scripts/*`. Never add a cgo driver or any dependency requiring cgo; SQLite must stay `modernc.org/sqlite`.
- Dependency choice: pure-Go standard library first, then pure-Go modules. Prove it builds with `CGO_ENABLED=0 go build ./...`.

## Tests are mandatory
- Every non-trivial Go function/route ships a unit test in the same package (`*_test.go`), stdlib `testing` only (no testify).
- Deps are injected, so tests use small stubs (`stubPinger`, `stubChecker`) and `fiber.App.Test` with `httptest` — no real network, no real DB file outside `t.TempDir()`.
- `server/app_test.go` is the wiring check; router/handler/service/repository each keep their own tests.
- Run before commit: `gofmt -l .` (empty), `go vet ./...`, `go test ./...`.
