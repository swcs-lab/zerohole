# Workflow: commit-on-finish

Dijalankan **menjelang sesi chat selesai** (setelah pekerjaan user selesai
dikerjakan dan diverifikasi), supaya semua perubahan tercatat dan
`.agents/workflows/update-release.md` bisa langsung push tanpa working tree kotor.
Trigger: "selesai", user menyatakan terima kasih/done, atau sebelum menutup
jawaban akhir.

```mermaid
flowchart TD
    A([Sesi hampir selesai]) --> B[git status --short<br/>+ git diff --stat]
    B --> C{Ada perubahan<br/>belum di-commit?}
    C -- tidak --> Z([Lapor: working tree bersih])
    C -- ya --> D{Ada perubahan Go<br/>atau Vue?}
    D -- ya --> E[Verifikasi: go test + npm test<br/>+ build web + CGO_ENABLED=0 go build<br/>+ smoke test + gofmt/vet]
    D -- tidak --> F
    E --> F[Pastikan tidak ada bin/, web/dist/,<br/>web/node_modules/ yang ikut ter-stage]
    F --> G[Tulis pesan Conventional Commit:<br/>type scope: ringkasan<br/>+ body daftar perubahan]
    G --> H[git add -A<br/>git commit -m pesan]
    H --> I{Commit sukses?}
    I -- tidak --> J[Perbaiki masalah<br/>mis. pre-commit hook]
    J --> G
    I -- ya --> K([Lapor daftar perubahan<br/>+ hash commit; TIDAK push])
```

## 1. Lihat semua perubahan
```bash
git status --short
git diff --stat
```
Kalau tidak ada perubahan → lapor "working tree bersih, tidak ada commit",
selesai.

## 2. Verifikasi sebelum commit
Kalau yang berubah adalah kode Go atau Vue (lihat skill
`.agents/skills/build-verify/SKILL.md`):
```bash
gofmt -l .          # harus kosong
go vet ./...
go test ./...       # wajib lulus
(cd web && npm test)   # wajib lulus
(cd web && npm run build)
CGO_ENABLED=0 go build -o bin/server .
PORT=3100 ./bin/server &   # lalu smoke test, lalu kill
curl -s localhost:3100/api/health # {"status":"ok","service":"zerohole","db":"ok"}
curl -s -o /dev/null -w '%{http_code}\n' localhost:3100/
curl -s -o /dev/null -w '%{http_code}\n' localhost:3100/orders/1   # SPA fallback, 200
curl -s localhost:3100/api/nope                                     # 404 JSON
```
Kalau yang berubah hanya dokumen (`.agents/`, `AGENTS.md`, `README.md`),
cukup cek link/ perintah di dalamnya masih sesuai kode — tanpa build.

Kalau perubahan menyentuh `web/package.json` atau `server/config`, pastikan
`Makefile`, `AGENTS.md`, dan `.agents/scripts/` masih cocok dengan perintah baru
sebelum commit.

## 3. Pastikan yang di-stage hanya sumber
Yang boleh di-commit: `main.go`, `server/**`, `web/src/**`, `web/index.html`,
`web/public/**`, `web/package.json`, `web/package-lock.json`,
`web/vite.config.js`, `go.mod`, `go.sum`, `Makefile`, `AGENTS.md`, `README.md`,
`.gitignore`, `.agents/**`.
Yang tidak boleh: `bin/`, `web/dist/`, `web/node_modules/`, `.DS_Store`
(seharusnya sudah di `.gitignore` — cek `git status`).

## 4. Commit dengan Conventional Commits
Format: `<type>(<scope>): <ringkasan ≤ 72 karakter>`, body berisi daftar
perubahan (bullet) dan alasan singkat.

- `type`: `feat` · `fix` · `docs` · `refactor` · `chore` · `style` · `test`.
  Breaking change: `feat!:` / `fix!:` + `BREAKING CHANGE:` di body.
- `scope`: `api`, `server`, `web`, `embed`, `agents`, `docs`, `release`.
- Badan commit wajib mencatat **apa saja yang berubah** per file/folder supaya
  catatan perubahan di chat dan GitHub Release konsisten.

Contoh:
```bash
git add -A
git commit -m "feat(api): tambah route payment intent" \
  -m "- server/handler/payment.go: handler + interface PaymentService
- server/service/payment.go: logika create intent
- server/app.go: wiring route /api/payments
- web/src/composables/usePayments.js: query Pinia Colada"
```

## 5. Setelah commit
- **Jangan push** di workflow ini. Push + tag + release dikerjakan oleh
  `.agents/workflows/update-release.md` saat user minta rilis.
- Laporkan ke user: daftar perubahan ringkas (apa, file mana), hash commit,
  dan status verifikasi (apa yang dijalankan, apa yang dilewati).
- Kalau user memang minta "update release"/"silahkan di release"/"push",
  lanjutkan langsung ke `.agents/workflows/update-release.md`.
