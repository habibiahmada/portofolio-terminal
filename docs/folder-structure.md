# Struktur Folder

```text
portofolio-terminal/
├── cmd/
│   ├── portfolio/        Entry point npx dan make dev
│   ├── sync-data/        Pengambil salinan offline
│   └── ssh/              Server SSH lama, tidak di-deploy
├── internal/
│   ├── tui/              Aplikasi Bubble Tea
│   │   ├── app.go        Model utama, navigasi, layout
│   │   ├── keymap.go     Tombol
│   │   ├── portfolio_sync.go   Sinkronisasi saat aplikasi dibuka
│   │   └── home.go, about.go, projects.go, ...   Satu file per halaman
│   ├── components/       Kartu, header, footer, menu, modal, robot
│   ├── data/
│   │   ├── portfolio.go  Tipe data
│   │   ├── loader.go     Pengambil API website
│   │   ├── snapshot.go   Salinan offline
│   │   ├── snapshot/     JSON hasil make sync-data
│   │   └── profile.go, skills.go, experience.go, ...   Data yang ditulis di repo ini
│   ├── sanitize/         Pembersih teks dari API
│   ├── styles/           Warna dan gaya
│   ├── animation/        Kerangka animasi
│   └── assets/art/       Gambar ASCII
├── npm/                  Package npm dan test-nya
├── scripts/              Build dan rilis
├── deploy/               Unit systemd lama untuk SSH
├── assets/               Gambar untuk README
├── docs/                 Dokumentasi
└── .github/workflows/    ci.yml dan release.yml
```

## Mau mengubah apa?

| Yang diubah | Buka |
|-------------|------|
| Proyek, sertifikat, open source | Website, lalu `make sync-data` |
| Skill, pengalaman, layanan, profil | `internal/data/` |
| Isi atau susunan halaman | `internal/tui/<halaman>.go` |
| Kartu, menu, robot | `internal/components/` |
| Warna | `internal/styles/` |
| Pemilihan binary di npx | `npm/index.js` |
