# Workflow: new feature

1. Design the API route first (`/api/...`), name the JSON shapes.
2. Backend, inside out: schema/query in `server/repository` (pure Go SQLite) → DTO + logic in `server/service` with the interface the handler needs → `server/handler` → route in `server/app.go`.
3. Write the Go unit tests as you go: repository test with a `t.TempDir()` DB, service test with a stub, handler/router test through `app.Test`, wiring test in `server/app_test.go`.
4. Frontend: query/mutation in `src/composables/` using `@pinia/colada` + the `ky` client; store only for client state. Ship a Vitest test next to every new file (mock `fetch`, not the module).
5. UI with Tailwind utilities; GSAP only where motion carries meaning; add `data-testid` to states tests assert.
6. Verify with `make test` + the `build-verify` skill, then update `AGENTS.md` if commands or structure changed.
