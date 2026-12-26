# Halaman

Isi tiap halaman dan asal datanya. Teksnya sengaja tidak disalin ke sini supaya tidak ketinggalan dari kodenya.

| Halaman | Yang tampil | Data | File di `internal/tui` |
|---------|-------------|------|------------------------|
| Home | Banner, ketersediaan, enam proyek unggulan, sekolah dan tim, robot CRT | API dan repo | `home.go` |
| About | Cerita, cara kerja, angka ringkas | Repo | `about.go` |
| Projects | Semua proyek dengan tahun, tag, dan tanda unggulan | API | `projects.go` |
| Project Detail | Studi kasus, tautan, proyek sebelum dan sesudahnya | API | `project_detail.go` |
| Open Source | Deskripsi, perintah pasang, tautan sumber | API | `open_source.go` |
| Skills | Teknologi per kategori | Repo | `skills.go` |
| Experience | Pekerjaan dan pendidikan | Repo | `experience.go` |
| Certificates | Judul, penerbit, tahun, tautan kredensial | API | `certificates.go` |
| Services | Layanan yang ditawarkan | Repo | `services.go` |
| Contact | Email, GitHub, LinkedIn, website | Repo | `contact.go` |

**API** berarti ikut website otomatis, dengan salinan offline sebagai cadangan. **Repo** berarti ditulis di `internal/data/` dan disamakan dengan tangan. Lihat [data-strategy.md](data-strategy.md).

## Proyek unggulan

Home menampilkan proyek yang ditandai unggulan di website, dalam urutan yang sama, paling banyak enam. Nama panjang seperti "Nama: keterangan" dipotong di tanda titik dua supaya muat di kartu.

## Modal

| Modal | Dibuka dengan |
|-------|---------------|
| Bantuan | `?` atau `F1` |
| Ringkasan CV | `V` dari Home |

## Menambah halaman

Langkahnya ada di [development-guide.md](development-guide.md#menambah-halaman).
