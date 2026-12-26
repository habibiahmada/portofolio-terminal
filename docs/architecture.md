# Arsitektur

Satu portfolio, dua tampilan: website dan terminal. Keduanya membaca data yang sama.

```mermaid
flowchart LR
  DB[(Supabase)] --> Web[Next.js di Vercel]
  Web --> Browser
  Web -->|/api/public| TUI[Aplikasi Go]
  npm[npm] -->|unduh binary| TUI
  TUI --> Terminal
```

## Bagian aplikasi

| Lapisan | Folder | Tugas |
|---------|--------|-------|
| Entry point | `cmd/portfolio` | Menyalakan Bubble Tea, tanpa logika tampilan |
| Halaman | `internal/tui` | Navigasi, input, isi tiap halaman |
| Komponen | `internal/components` | Kartu, header, menu, robot, dan bagian lain |
| Data | `internal/data` | Data, pengambil API, salinan offline |
| Pembersih | `internal/sanitize` | Membuang karakter kontrol dari teks API |
| Gaya | `internal/styles` | Warna dan gaya Lip Gloss |

Aturannya: halaman membaca dari `internal/data`, bukan menulis isi portfolio sendiri, dan warna hanya berasal dari `internal/styles`.

## Saat dijalankan

1. `npx` mengunduh package, lalu `npm/index.js` memilih binary yang cocok dengan OS dan arsitektur.
2. Aplikasi menampilkan splash dan memakai salinan offline lebih dulu.
3. Di latar belakang, aplikasi mengambil data terbaru dari website dan mengganti isinya. Lihat [data-strategy.md](data-strategy.md).

## Kalau ada yang mati

| Yang mati | Website | Terminal |
|-----------|---------|----------|
| Supabase | Memakai cache selama masih ada | Data API atau salinan offline |
| Vercel | Mati | Jalan dengan salinan offline |
| Internet pengguna | Mati | Jalan dengan salinan offline bila package sudah terunduh |

## Repo terkait

| Repo | Isi | Rilis |
|------|-----|-------|
| [portofolio](https://github.com/habibiahmada/portofolio) | Website dan API | Vercel dari `main` |
| [portofolio-terminal](https://github.com/habibiahmada/portofolio-terminal) | Aplikasi ini | npm dari tag `v*` |

## SSH

`cmd/ssh` menjalankan aplikasi yang sama lewat SSH. Server-nya dihentikan 21 November 2026 dan kodenya tidak di-deploy. Riwayatnya ada di [npx-vs-ssh.md](npx-vs-ssh.md).
