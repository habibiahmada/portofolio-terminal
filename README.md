<div align="center">

<h1>habibiahmada-terminal</h1>

<p>
  Portfolio <strong>Habibi Ahmad Aziz</strong> yang bisa dijelajahi langsung dari terminal.<br>
  Isinya sama dengan <a href="https://www.habibiahmada.dev">habibiahmada.dev</a>, dibuat dengan Go dan Bubble Tea.
</p>

<p>
  <a href="https://www.npmjs.com/package/habibiahmada"><img src="https://img.shields.io/npm/v/habibiahmada?logo=npm&color=cb3837" alt="Versi npm"></a>
  <a href="https://www.npmjs.com/package/habibiahmada"><img src="https://img.shields.io/npm/dm/habibiahmada?logo=npm" alt="Unduhan npm per bulan"></a>
  <a href="https://github.com/habibiahmada/portofolio-terminal/actions/workflows/ci.yml"><img src="https://github.com/habibiahmada/portofolio-terminal/actions/workflows/ci.yml/badge.svg?branch=main" alt="Status CI"></a>
  <img src="https://img.shields.io/badge/Go-1.24+-00718A?logo=go&logoColor=white" alt="Go 1.24 ke atas">
  <a href="LICENSE"><img src="https://img.shields.io/npm/l/habibiahmada" alt="Lisensi MIT"></a>
</p>

<p>
  <a href="#coba-sekarang"><strong>Coba sekarang</strong></a> ·
  <a href="#kontrol">Kontrol</a> ·
  <a href="#data-selalu-sama-dengan-website">Data</a> ·
  <a href="#development">Development</a> ·
  <a href="docs/index.md">Dokumentasi</a>
</p>

<img src="assets/preview.png" width="860" alt="Halaman Home di terminal: banner HABIBI, menu halaman, dan enam proyek unggulan">

</div>

## Coba sekarang

```bash
npx habibiahmada
```

Tidak perlu clone atau memasang Go. Cukup Node.js 14 ke atas, di Linux (x64, arm64), macOS (Intel, Apple Silicon), atau Windows (x64).

## Isi aplikasi

| Halaman | Isi |
|---------|-----|
| **Home** | Perkenalan, enam proyek unggulan, sekolah dan tim |
| **About** | Cerita singkat, cara kerja, angka ringkas |
| **Projects** | Semua proyek, masing-masing dengan studi kasus |
| **Open Source** | Proyek publik, perintah pasang, dan tautan sumber |
| **Skills** | Teknologi per kategori |
| **Experience** | Pekerjaan dan pendidikan |
| **Certificates** | Sertifikat beserta penerbit dan tautan kredensial |
| **Services** | Layanan yang ditawarkan |
| **Contact** | Email, GitHub, LinkedIn, website |

Tampilan menyesuaikan lebar dan tinggi jendela, mendukung mouse, dan punya robot CRT yang bereaksi saat diklik.

## Kontrol

| Tombol | Fungsi |
|--------|--------|
| `↑` `↓` atau `k` `j` | Pindah menu atau gulir konten |
| `PgUp` `PgDn` `Home` `End` | Gulir lebih jauh |
| `Enter` atau `→` | Masuk ke konten, buka proyek |
| `Esc` atau `←` | Kembali |
| `h` `l` | Proyek sebelumnya dan berikutnya (di halaman detail) |
| `?` atau `F1` | Bantuan |
| `q` atau `Ctrl+C` | Keluar |

<details>
<summary><strong>Pintasan lain dan mouse</strong></summary>

<br>

| Tombol | Fungsi |
|--------|--------|
| `P` `C` `V` | Dari Home: Projects, Contact, ringkasan CV |
| `R` | Saat offline: coba ambil data terbaru lagi |
| `s` | Mode seleksi teks bawaan terminal |
| `M` | Sapa robot CRT |

Mouse: roda untuk menggulir, klik menu untuk pindah halaman, klik kartu untuk membuka proyek, dan seret scrollbar untuk melompat.

</details>

## Data selalu sama dengan website

```mermaid
flowchart LR
  Web["habibiahmada.dev<br>/api/public/*"] -->|saat aplikasi dibuka| TUI["npx habibiahmada"]
  Web -->|make sync-data| Snap[Salinan offline di binary]
  Snap -->|tanpa internet| TUI
```

Proyek, studi kasus, sertifikat, dan proyek open source diambil dari API website setiap kali aplikasi dibuka. Kalau tidak ada internet, aplikasi memakai salinan yang ikut di dalam binary. Detailnya ada di [strategi data](docs/data-strategy.md).

## Tech stack

| Bagian | Teknologi |
|--------|-----------|
| Aplikasi | [Go](https://go.dev) |
| Antarmuka | [Bubble Tea](https://github.com/charmbracelet/bubbletea) dan [Lip Gloss](https://github.com/charmbracelet/lipgloss) |
| Distribusi | npm, sebagai pembungkus binary |
| CI dan rilis | GitHub Actions |

## Development

Butuh Go 1.24 ke atas dan, bila ada, Make.

```bash
git clone https://github.com/habibiahmada/portofolio-terminal.git
cd portofolio-terminal
make dev
```

| Perintah | Fungsi |
|----------|--------|
| `make dev` | Jalankan aplikasi |
| `make test` | Jalankan semua test |
| `make lint` | vet, format, dan test |
| `make sync-data` | Perbarui salinan offline dari website |
| `make build` | Build binary untuk lima platform |

<details>
<summary><strong>Struktur proyek</strong></summary>

```text
cmd/
  portfolio/       Entry point aplikasi
  sync-data/       Pengambil salinan offline
  ssh/             Server SSH lama, tidak di-deploy
internal/
  tui/             Halaman, navigasi, sinkronisasi
  components/      Bagian UI yang dipakai ulang
  data/            Data dan pengambil API
    snapshot/      Salinan offline (JSON)
  sanitize/        Pembersih teks dari API
  styles/          Warna dan gaya
  animation/       Animasi
npm/               Pembungkus untuk npx
scripts/           Build dan rilis
docs/              Dokumentasi
```

</details>

## Dokumentasi

| Dokumen | Untuk |
|---------|-------|
| [Panduan pengguna](docs/user-guide.md) | Menjalankan aplikasi dan mengatasi masalah |
| [Getting started](docs/getting-started.md) | Menyiapkan proyek pertama kali |
| [Panduan development](docs/development-guide.md) | Mengubah data dan tampilan |
| [Strategi data](docs/data-strategy.md) | Sinkronisasi dengan website |
| [Deployment](docs/deployment.md) | Merilis ke npm |
| [Semua dokumen](docs/index.md) | Indeks lengkap |

<div align="center">

<br>

**Terbuka untuk kerja freelance dan full-time, remote (WIB).**

[Website](https://www.habibiahmada.dev) · [Email](mailto:contact@habibiahmada.dev) · [LinkedIn](https://www.linkedin.com/in/habibiahmada) · [GitHub](https://github.com/habibiahmada)

<sub>Lisensi <a href="LICENSE">MIT</a></sub>

</div>
