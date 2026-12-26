# Panduan Pengguna

Melihat portfolio **Habibi Ahmad Aziz** dari terminal, tanpa clone dan tanpa memasang Go.

```bash
npx habibiahmada
```

Lebih suka browser? Isinya sama di [habibiahmada.dev](https://www.habibiahmada.dev).

### Persyaratan

- Terminal modern (iTerm2, Windows Terminal, GNOME Terminal, dll.)
- Node.js ≥ 14 (untuk menjalankan `npx`)
- Koneksi internet (hanya saat pertama kali unduh)

### Cara Menjalankan

```bash
npx habibiahmada
```

npm akan:
1. Mengunduh package `habibiahmada` (jika belum ada di cache)
2. Mendeteksi OS dan arsitektur Anda
3. Menjalankan binary Go yang sesuai
4. Membuka TUI portfolio

### Platform yang Didukung

| OS | Arsitektur |
|----|------------|
| Linux | x64, arm64 |
| macOS | x64 (Intel), arm64 (Apple Silicon) |
| Windows | x64 |

### Pertanyaan Umum

**Apakah perlu install Go?**
Tidak. Binary sudah dikompilasi. Anda hanya perlu Node.js untuk `npx`.

**Apakah perlu internet setiap kali?**
Internet dibutuhkan untuk mengunduh pertama kali. Setelah itu aplikasi bisa jalan offline memakai salinan data di dalam package. Saat online, proyek, sertifikat, dan proyek open source diperbarui dari website.

**Berapa ukuran download?**
Lihat angka terbarunya di [halaman npm](https://www.npmjs.com/package/habibiahmada).

---

## Navigasi

### Kontrol Keyboard & Navigasi

| Tombol / Shortcut | Aksi |
|---|---|
| `↑` / `↓` / `k` / `j` | Navigasi menu sidebar / scroll konten |
| `→` / `Enter` | Masuk ke area konten / buka detail project |
| `←` / `Esc` | Kembali ke sidebar navigasi / keluar dari modal |
| `P` | Langsung lompat ke halaman **Projects** |
| `C` | Langsung lompat ke halaman **Contact** |
| `V` | Buka **CV Modal Viewer** (dari Home) |
| `R` | Saat offline: coba ambil data terbaru lagi |
| `M` | Sapa robot CRT |
| `s` / `S` | Toggle mode seleksi teks native terminal |
| `?` / `F1` | Buka / tutup overlay panduan bantuan |
| `q` / `Ctrl+C` | Keluar dari aplikasi TUI |

#### Navigasi di Halaman Project Detail:
- `←` / `h`: Pindah ke project sebelumnya
- `→` / `l`: Pindah ke project berikutnya
- `Esc`: Kembali ke daftar project

### Dukungan Mouse

- **Wheel Up / Down**: Scroll konten atas dan bawah
- **Klik Menu Sidebar**: Langsung berpindah ke halaman tersebut
- **Klik Card Project**: Membuka halaman detail project
- **Scrollbar Drag/Click**: Loncat cepat ke posisi konten yang diinginkan
- **Klik Maskot**: Memancing reaksi kedip mata atau marah jika diklik berkali-kali

### Menu yang Tersedia

| Menu | Isi |
|---|---|
| **Home** | Perkenalan, enam proyek unggulan, sekolah dan tim |
| **About** | Cerita singkat, cara kerja, angka ringkas |
| **Projects** | Semua proyek dengan studi kasus |
| **Open Source** | Proyek publik, perintah pasang, tautan sumber |
| **Skills** | Teknologi per kategori |
| **Experience** | Riwayat pekerjaan dan pendidikan formal |
| **Certificates** | Sertifikat, penerbit, dan tautan kredensial |
| **Services** | Layanan yang ditawarkan |
| **Contact** | Email, GitHub, LinkedIn, Website, dan ketersediaan |

---

## Troubleshooting

### npx: command not found

Install Node.js dari [nodejs.org](https://nodejs.org/) atau via package manager:

```bash
# Ubuntu/Debian
sudo apt install nodejs npm

# macOS (Homebrew)
brew install node
```

### npx: Binary not found

Package mungkin belum ter-publish atau versi lokal belum di-build. Untuk development, lihat [getting-started.md](getting-started.md).

### TUI tampilan rusak / karakter aneh

Pastikan terminal Anda mendukung:
- UTF-8 encoding
- Minimal 80×24 karakter
- True color (opsional, untuk styling terbaik)

### TUI tidak merespons keyboard

Pastikan fokus ada di jendela terminal (bukan di panel lain). Tekan `Ctrl+C` untuk keluar paksa.

### Muncul tanda offline

Aplikasi tidak bisa mengambil data dari website, jadi yang tampil adalah salinan bawaan. Periksa koneksi, lalu tekan `R`.
