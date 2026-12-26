# Panduan Development

Alur harian: ubah kode, `make dev`, coba di terminal, `make lint`, commit di branch.

## Menjalankan

```bash
make dev
```

Untuk mengubah sesuatu, keluar dengan `q` lalu jalankan lagi. Untuk membaca data dari website lokal:

```bash
PORTFOLIO_API_URL=http://localhost:3000 make dev
```

## Mengubah data

| Data | Caranya |
|------|---------|
| Proyek, studi kasus, sertifikat, open source | Ubah di website, tunggu live, lalu `make sync-data` |
| Profil, skill, pengalaman, layanan | Ubah file di `internal/data/`, samakan dengan website |

Jangan mengedit `internal/data/snapshot/*.json` dengan tangan, karena akan tertimpa oleh sinkronisasi berikutnya. Penjelasan lengkap ada di [data-strategy.md](data-strategy.md).

## Mengubah tampilan

Tiap halaman punya satu file di `internal/tui/`. Daftarnya ada di [pages.md](pages.md). Bagian yang dipakai berulang ada di `internal/components/`.

### Menambah halaman

1. Tambah konstanta `Screen` di `app.go`.
2. Tambahkan ke `ScreenNames` dan `menuItems`.
3. Buat `internal/tui/<nama>.go` dengan method `render<Nama>Content()`.
4. Tambah `case` di `renderContent()`.
5. Tambah test dan baris baru di [pages.md](pages.md).

## Styling

Styles terpusat di `internal/styles/styles.go`:

```go
styles.TitleStyle      // Judul halaman
styles.SubtitleStyle   // Subjudul
styles.SelectedStyle   // Item menu terpilih
styles.NormalStyle     // Teks biasa
styles.BorderStyle     // Border panel
styles.MutedStyle      // Teks secondary
styles.LinkStyle       // URL / link
```

Gunakan styles ini, jangan hard-code warna di screen.

## Ilustrasi & Visual Identity

Panduan lengkap: [tui-illustration.md](tui-illustration.md).

Ringkasan:

- **Signature art**: kotak terminal `>_ HABIBI TERMINAL`, variant wide / compact / mini
- **Responsif**: breakpoint lebar terminal, graceful degradation di < 40 col
- **Splash**: animasi startup ≤ 2 detik, skip di terminal kecil
- **Assets**: `internal/assets/art/*.txt`, render via `components/illustration.go`

## Quality Checks

```bash
# Format kode
make fmt
# atau: gofmt -w -s .

# Static analysis
make vet
# atau: go vet ./...

# Semua test
make test
# atau: go test ./...

# Semua sekaligus
make lint
```

## Build dan rilis

`make build` menghasilkan binary lima platform di `dist/`. Langkah rilis ada di [deployment.md](deployment.md).

## Konvensi Kode

### Arsitektur

- **Satu aplikasi**: `internal/tui/` adalah satu-satunya TUI
- **Data terpisah dari UI**: halaman membaca dari `internal/data/`, bukan hard-code
- **Entry point tipis**: `cmd/` hanya bootstrap, tidak ada logic UI

### Go

- Ikuti standar di skill `.cursor/skills/go-code-quality/SKILL.md`
- Package `internal/` tidak diimport dari luar module
- Error handling eksplisit di entry point (`cmd/`)

### TUI

- Ikuti pola Bubble Tea: `Init`, `Update`, `View`
- Keyboard handling di `keymap.go`
- Layout: Header → Sidebar + Content → Footer

## Debugging

### TUI tidak render

Pastikan terminal cukup besar (min ~80×24). Bubble Tea butuh `WindowSizeMsg` sebelum render penuh.

### Data tidak terbaru

Kalau muncul tanda offline, tekan `R`. Kalau tetap gagal, coba alamat API-nya:

```bash
curl -I https://www.habibiahmada.dev/api/public/terminal/projects
```

### Build gagal

```bash
# Pastikan modul lengkap
go mod tidy
go mod download

# Build spesifik
go build ./cmd/portfolio
```

## Graphify (Codebase Navigation)

Sebelum explore codebase dengan grep, gunakan knowledge graph:

```bash
graphify query "what connects cmd/portfolio to internal/tui?" --graph graphify-out/graph.json
graphify explain "internal/tui/app.go" --graph graphify-out/graph.json
```

Update graph setelah perubahan signifikan:

```bash
graphify update .
```

Detail: `.cursor/skills/graphify-workflow/SKILL.md`.

## Referensi Skill Proyek

| Skill | Path | Kapan dipakai |
|-------|------|---------------|
| Go code quality | `.cursor/skills/go-code-quality/` | Menulis/review Go |
| Bubble Tea TUI | `.cursor/skills/bubble-tea-tui/` | UI, layout, navigasi |
| Graphify workflow | `.cursor/skills/graphify-workflow/` | Explore codebase |
