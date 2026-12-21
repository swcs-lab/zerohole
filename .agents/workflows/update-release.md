# Workflow: update-release

Dijalankan saat user minta rilis/push ("update release", "silahkan di release",
"push"). **Bukan** bagian dari commit-on-finish.

```mermaid
flowchart TD
    A([User minta rilis/push]) --> B[git status --short]
    B --> C{Working tree kotor?}
    C -- ya --> D[Jalankan commit-on-finish dulu<br/>atau lapor dan minta keputusan]
    C -- tidak --> E[Verifikasi: gofmt -l . + go vet ./...<br/>+ build-verify]
    D --> E
    E --> F{Verifikasi lolos?}
    F -- tidak --> G([Stop: lapor error, jangan push])
    F -- ya --> H[git pull --rebase origin main]
    H --> I{Perlu tag rilis?}
    I -- ya --> J[git tag -a vX.Y.Z -m ringkasan]
    J --> K
    I -- tidak --> K[git push origin main --tags]
    K --> L{Push sukses?}
    L -- tidak --> M[Perbaiki masalah auth/konflik<br/>lalu ulangi]
    M --> K
    L -- ya --> N([Lapor: branch, tag, hash,<br/>daftar perubahan])
```

## 1. Pastikan working tree bersih
```bash
git status --short
```
Kalau ada perubahan belum di-commit, jalankan
`.agents/workflows/commit-on-finish.md` dulu (tanpa push), lalu lanjut.

## 2. Verifikasi ulang (wajib sebelum push)
```bash
gofmt -l .          # harus kosong
go vet ./...
go test ./...
(cd web && npm test)
(cd web && npm run build)
CGO_ENABLED=0 go build -o bin/server .
```
Smoke test sesuai `.agents/skills/build-verify/SKILL.md`. Kalau gagal → **stop**,
lapor error, jangan push.

## 3. Sinkronkan dengan remote
```bash
git pull --rebase origin main
```
Kalau ada konflik: selesaikan, `git rebase --continue`, jalankan ulang
verifikasi langkah 2, lalu lanjut.

## 4. Push (dan tag kalau rilis)
Push biasa:
```bash
git push origin main
```
Rilis berversi (SemVer, tag anotasi):
```bash
git tag -a v0.2.0 -m "v0.2.0: ringkasan perubahan"
git push origin main --tags
```
Tag hanya dibuat kalau user minta rilis berversi; jangan bikin tag untuk
sekadar push.

## 5. Kalau user minta GitHub Release
```bash
gh release create v0.2.0 --title "v0.2.0" --generate-notes
```
Release notes = rangkuman commit sejak tag sebelumnya; pastikan cocok dengan
daftar perubahan yang dilaporkan di chat.

## 6. Setelah push
- Lapor ke user: branch, tag (kalau ada), hash commit, URL remote, dan hasil
  verifikasi.
- Remote: `https://github.com/swcs-lab/zerohole.git` (branch `main`).
