# AGENTS.md — habibiahmada-terminal

Panduan untuk AI coding assistant yang bekerja pada proyek terminal portfolio ini.

## Konteks Proyek

Membangun **satu Go TUI** (Bubble Tea + Lip Gloss) yang dijalankan melalui:

1. **`npx habibiahmada`** — TUI berjalan di laptop user (local experience)
2. ~~`ssh ssh.habibiahmada.dev`~~: dihentikan 21 November 2026 bersama instance EC2-nya. Jangan membangun ulang server SSH atau menambah `deploy.yml` tanpa permintaan pemilik.

Jangan membuat dua TUI terpisah.

## Aturan Arsitektur

### Wajib

- **Satu TUI core** dipakai oleh `cmd/portfolio` dan `cmd/ssh`
- **Website adalah sumber data.** Proyek, studi kasus, sertifikat, dan open source diambil dari `/api/public/*`; salinan offline di `internal/data/snapshot/` hanya diperbarui lewat `make sync-data`
- **Data tanpa endpoint** (profil, skill, pengalaman, layanan) ditulis di `internal/data/` dan harus sama dengan website: lihat [docs/data-strategy.md](docs/data-strategy.md)
- **npm hanya distribution wrapper** — bukan runtime TUI
- **Pisahkan data dari UI** — TUI membaca data, bukan hard-code di setiap screen
- **Styles terpusat** di `internal/styles/` (Lip Gloss)
- **Komponen reusable** di `internal/components/` (header, sidebar, footer, card, list, modal)

### Jangan

- Membuat TUI A untuk npx dan TUI B untuk SSH
- Over-engineering struktur folder sejak hari pertama
- Mengakses Supabase langsung; aplikasi hanya membaca API publik website
- Menggunakan Node.js/TypeScript untuk logic TUI (hanya npm wrapper)

## Struktur Entry Point

```
cmd/portfolio/main.go  →  npx habibiahmada  →  internal/tui
cmd/ssh/main.go        →  tidak di-deploy  →  internal/tui (sama)
cmd/sync-data/main.go  →  make sync-data  →  internal/data/snapshot
```

## Screens TUI

| Screen | File (target) |
|--------|---------------|
| Root / Home | `internal/tui/app.go`, `home.go` |
| About | `internal/tui/about.go` |
| Projects | `internal/tui/projects.go`, `project_detail.go` |
| Open Source | `internal/tui/open_source.go` |
| Skills | `internal/tui/skills.go` |
| Experience | `internal/tui/experience.go` |
| Certificates | `internal/tui/certificates.go` |
| Services | `internal/tui/services.go` |
| Contact | `internal/tui/contact.go` |
| Keymap | `internal/tui/keymap.go` |

## Navigasi & Input

```
↑ ↓     Navigate
Enter   Select
←       Back
q       Quit
```

## Data Model (Contoh)

```go
type Project struct {
    Name        string
    Description string
    Stack       []string
    GitHub      string
    Live        string
}
```

## Failure Isolation

Kalau Supabase, Vercel, atau internet mati, aplikasi tetap jalan dengan salinan offline. Kegagalan sertifikat atau open source tidak boleh menggagalkan proyek.

## npm Package Flow

```
npx habibiahmada
    → npm package
    → deteksi OS + architecture
    → jalankan Go binary
    → Bubble Tea → TUI
```

Binaries target: linux-amd64, linux-arm64, darwin-x64, darwin-arm64, win-x64.

## Graphify

Sebelum explore codebase dengan grep/file read, gunakan graphify:

```bash
graphify query "..." --graph graphify-out/graph.json
graphify update .
```

Rule Cursor: `.cursor/rules/graphify.mdc` (alwaysApply).

## Skills Proyek

| Skill | Path | Kapan dipakai |
|-------|------|---------------|
| Graphify workflow | `.cursor/skills/graphify-workflow/` | Sebelum explore codebase |
| Go code quality | `.cursor/skills/go-code-quality/` | Saat menulis/mereview Go |
| Bubble Tea TUI | `.cursor/skills/bubble-tea-tui/` | Saat membangun UI terminal |

## Referensi

Semua spesifikasi detail ada di `docs/`. Jangan menambah fitur/tech stack di luar yang terdokumentasi di sana.

| Dokumen | Isi |
|---------|-----|
| [docs/index.md](docs/index.md) | Indeks dokumentasi |
| [docs/user-guide.md](docs/user-guide.md) | Panduan akses terminal (npx) |
| [docs/getting-started.md](docs/getting-started.md) | Setup proyek untuk developer baru |
| [docs/development-guide.md](docs/development-guide.md) | Workflow development |
| [docs/task-list.md](docs/task-list.md) | Task list & roadmap |
