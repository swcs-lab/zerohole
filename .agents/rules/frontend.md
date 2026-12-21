# Frontend rules (Vue 3 + Vite, folder `web/`)

- Tailwind v4 via `@tailwindcss/vite` plugin + `@import "tailwindcss";` in `src/style.css`. No `tailwind.config.js`, no `postcss.config.js`.
- State: `pinia` store, server data through `@pinia/colada` (`useQuery` / `useMutation`). No manual `fetch` inside components.
- HTTP: only the shared `ky` instance in `src/api/client.js` (`prefixUrl: '/api'`). Never axios, never bare fetch.
- Animation: GSAP, imported per component; kill it in `onUnmounted` when it targets elements that can unmount.
- Dev proxy: Vite proxies `/api` to `http://localhost:3000`; run the Go server alongside `npm run dev`.
## Tests are mandatory
- Every component, composable, store and helper ships a Vitest test (`*.test.js` next to the file). Runner: `npm test` (jsdom).
- Mock at the network edge (`vi.stubGlobal('fetch', ...)`), not the module under test — `src/api/client.js` and `src/composables/useHealth.js` are tested through real `ky`.
- Components get `data-testid` on states that tests assert; async states are checked with `flushPromises` + `vi.waitFor`.
- Call `vi.unstubAllGlobals()` in `afterEach`.

- Output is `web/dist`, which the Go binary embeds. Keep `build.outDir` default.
