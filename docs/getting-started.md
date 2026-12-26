# Getting Started

Dari clone sampai aplikasi berjalan di terminal. Kalau hanya ingin mencobanya, cukup `npx habibiahmada`.

## Yang dibutuhkan

| Alat | Versi | Untuk |
|------|-------|-------|
| Go | 1.24+ | Build dan test |
| Git | | Clone |
| Make | opsional | Perintah singkat |
| Node.js | 14+ | Menguji pembungkus npm |

## Setup

```bash
git clone https://github.com/habibiahmada/portofolio-terminal.git
cd portofolio-terminal
go mod download
make dev
```

Tanpa Make, ganti baris terakhir dengan `go run ./cmd/portfolio`. Terminal sebaiknya minimal 80×24.

## Perintah

| Perintah | Fungsi |
|----------|--------|
| `make dev` | Jalankan aplikasi |
| `make test` | `go test ./...` |
| `make lint` | vet, format, dan test |
| `make sync-data` | Perbarui salinan offline dari website |
| `make build` | Build lima platform ke `dist/` |
| `make clean` | Hapus hasil build |

## Menguji pembungkus npm

Contoh untuk Linux x64:

```bash
make build
mkdir -p npm/bin
cp dist/habibiahmada-linux-amd64 npm/bin/
node npm/index.js
```

Nama file untuk platform lain ada di [deployment.md](deployment.md#nama-binary).

## Selanjutnya

- [Panduan development](development-guide.md) untuk mengubah data dan tampilan
- [Struktur folder](folder-structure.md) untuk mencari file
- [Strategi data](data-strategy.md) untuk memahami sinkronisasi
