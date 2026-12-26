# Strategi Data

Website adalah sumber utama. Aplikasi terminal membaca data yang sama, jadi perubahan di website langsung terlihat di terminal.

## Alur

```mermaid
flowchart TD
  Buka[Aplikasi dibuka] --> Tampil[Tampilkan salinan offline]
  Tampil --> Ambil{API website menjawab?}
  Ambil -->|ya| Ganti[Ganti dengan data terbaru]
  Ambil -->|tidak| Tetap[Tetap pakai salinan offline]
  Tetap -->|tekan R| Ambil
```

Batas waktu pengambilan adalah 8 detik. Kalau hanya sertifikat yang gagal, proyek tetap diperbarui dan sertifikat memakai salinan offline.

## Dua jenis data

### 1. Ikut website secara otomatis

| Data | Endpoint |
|------|----------|
| Proyek | `/api/public/terminal/projects` |
| Studi kasus | `/api/public/case-studies` |
| Sertifikat | `/api/public/certificates` |
| Open source | `/api/public/terminal/open-source` |

Pengambilnya ada di `internal/data/loader.go`. Salinan offline ada di `internal/data/snapshot/*.json` dan ditanam ke binary lewat `go:embed`.

### 2. Ditulis di repo ini

Data berikut tidak punya endpoint. Kalau website berubah, ubah juga di sini:

| Data | File di sini | Sumber di website |
|------|--------------|-------------------|
| Profil dan kontak | `profile.go`, `socials.go` | `lib/site-metadata.ts` |
| Pengalaman dan pendidikan | `experience.go` | `components/sections/about-timeline.tsx` |
| Skill | `skills.go` | `components/sections/about-tech-stack.tsx` |
| Layanan | `services.go` | `components/sections/services.tsx` |
| Cara kerja | `process.go` | `components/sections/process.tsx` |
| Sekolah, tim, liputan | `companies.go`, `press.go` | `lib/data/home.ts` |

## Memperbarui salinan offline

```bash
make sync-data
make test
```

Perintah ini mengambil keempat daftar dari website lalu menulis ulang file JSON. Kalau ada satu daftar yang gagal atau kosong, tidak ada file yang diubah.

Jalankan setelah perubahan di website sudah live, lalu ikutkan hasilnya dalam rilis berikutnya. Pengguna yang online tidak perlu menunggu rilis itu.

## Mencoba API lain

```bash
PORTFOLIO_API_URL=http://localhost:3000 make dev
```

## Kenapa begini

Versi awal menulis semua data di kode Go. Akibatnya setiap perubahan butuh rilis baru, dan isi terminal lama-lama berbeda dari website. API menghilangkan perbedaan itu, sedangkan salinan offline menjaga aplikasi tetap jalan saat website atau internet mati.
