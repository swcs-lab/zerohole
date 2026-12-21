# AGENTS.md

Instructions for agents working in this repo. Read this before editing.

## What this is

`zerohole` — Vue 3 SPA (`web/`) embedded into a Go Fiber binary (`main.go` + `server/`).
One binary serves both the frontend and the JSON API.

## Layout

```
main.go                  bootstrap only: go:embed all:web/dist → config → server.New → Listen
server/                  Go backend, layered (SOLID)
  app.go                 composition root: wires concrete deps into interfaces
  config/                env settings
  repository/            SQLite via modernc.org/sqlite (pure Go, no cgo)
  service/               business logic + DTOs (no Fiber imports)
  handler/               HTTP handlers, declare the interfaces they consume
  router/                route + static/SPA middleware registration
web/                     Vue 3 + Vite
  src/api/client.js      single ky instance (prefix: <origin>/api)
  src/composables/       Pinia Colada queries/mutations (useHealth)
  src/App.vue            starter screen: Tailwind + Pinia Colada health query + GSAP intro
.agents/                 rules, skills, scripts, workflows (see below)
```

## Commands

```bash
make all            # build FE first (npm install + vite build), then BE (CGO_ENABLED=0 go build)
make build          # alias make all
make test           # go test ./... && (cd web && npm test)
make vet            # gofmt check + go vet ./...
make run            # make all then run on :3000 (PORT, DB_PATH to override)
.agents/scripts/build.sh
.agents/scripts/dev.sh   # Go server + Vite dev (proxies /api → :3000)
```

`go build` embeds `web/dist`, so the frontend must be built first. `bin/`, `web/node_modules/`, `web/dist/` are gitignored.

## Stack

- Backend: Fiber v2, `modernc.org/sqlite` (pure Go), standard library otherwise. No ORM.
- Frontend: Vue 3 (`<script setup>`), Vite, Tailwind v4 (`@tailwindcss/vite`), Pinia, `@pinia/colada`, `ky`, GSAP, Vitest + `@vue/test-utils` (jsdom).

## Non-negotiables

- **Pure Go**: cgo is disabled (`CGO_ENABLED=0`) in every build path. No cgo dependency may be added; SQLite stays on `modernc.org/sqlite`. Verify with `CGO_ENABLED=0 go build ./...`.
- **Unit tests are mandatory** on both sides. New Go function/route → `*_test.go` in the same package (stdlib `testing`, injected stubs, `app.Test`). New Vue component/composable/store → `*.test.js` next to it (Vitest, mock at the network edge with `fetch`, not the module under test). `make test` must pass.
- Table/feature addition → add tests for the new query/handler, and keep layering: repository → service → handler → composition root.

## Rules (full text in `.agents/`)

- `gofmt -l .` empty and `go vet ./...` clean before every commit.
- Backend: inside-out layering, dependencies passed via constructors, interfaces declared by the consumer, no globals. Details: `.agents/rules/backend.md`.
- Frontend: only the shared `ky` client for HTTP, Pinia Colada for server state, Tailwind utilities for styling, no axios. Details: `.agents/rules/frontend.md`.
- Run `make test` before claiming anything works; then verify with `.agents/skills/build-verify/SKILL.md` (build → smoke test `/`, `/api/health`, SPA fallback, `/api/nope` 404).
- Workflows: `.agents/workflows/new-feature.md`, `.agents/workflows/commit-on-finish.md` (commit menjelang sesi selesai, tanpa push), `.agents/workflows/update-release.md` (push/tag/rilis saat diminta).
- Commit menjelang sesi selesai lewat `.agents/workflows/commit-on-finish.md`; jangan push di sana. Push/tag/rilis hanya lewat `.agents/workflows/update-release.md` saat user minta.
- Do not commit generated or installed artifacts (`bin/`, `web/dist/`, `web/node_modules/`). Commit messages: Conventional Commits, imperatif, satu perubahan logis per commit.

## Conventions

- API routes under `/api`; unknown API paths return JSON 404, everything else returns `index.html`.
- JSON field names: snake_case only if the external contract demands it; otherwise plain lowerCamel/`json` tags as written.
- Never disable the embed or add a separate frontend server in production.
