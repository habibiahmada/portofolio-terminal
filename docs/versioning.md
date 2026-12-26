# Versi

Proyek ini memakai [Semantic Versioning](https://semver.org/): `MAJOR.MINOR.PATCH`. Tag git dan versi npm selalu sama, misalnya tag `v1.0.1` untuk npm `1.0.1`.

| Kenaikan | Contoh | Kapan |
|----------|--------|-------|
| `PATCH` | `v1.0.0 → v1.0.1` | Perbaikan bug, teks, atau salinan data offline |
| `MINOR` | `v1.0.0 → v1.1.0` | Halaman atau fitur baru |
| `MAJOR` | `v1.0.0 → v2.0.0` | Cara pasang berubah, nama package berubah, atau perilaku lama hilang |

## Perubahan data

Proyek, studi kasus, sertifikat, dan open source tidak butuh rilis baru, karena aplikasi mengambilnya dari website. Rilis hanya dibutuhkan untuk memperbarui salinan offline dan data yang ditulis di repo ini, seperti skill dan pengalaman. Lihat [data-strategy.md](data-strategy.md).

## Sebelum rilis

- [ ] `make sync-data` sudah dijalankan dan hasilnya ikut commit
- [ ] `make lint` lulus
- [ ] CI di `main` hijau
- [ ] Catatan rilis sudah ditulis

Langkah lengkapnya ada di [deployment.md](deployment.md).
