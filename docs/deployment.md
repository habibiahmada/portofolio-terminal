# Rilis ke npm

Aplikasi dirilis sebagai package [`habibiahmada`](https://www.npmjs.com/package/habibiahmada). Rilis berjalan otomatis saat tag `v*` di-push.

```mermaid
flowchart LR
  Tag[Tag v*] --> Test[Test dan vet] --> Build[Build 5 platform] --> npm[Publish npm] --> GH[GitHub Release]
```

## Langkah

1. Samakan salinan offline dengan website, lalu periksa semuanya:

   ```bash
   make sync-data
   make lint
   ```

2. Pilih nomor versi berdasarkan [versioning.md](versioning.md).
3. Gabungkan perubahan ke `main` lewat pull request.
4. Buat annotated tag dari `main`, lalu push:

   ```bash
   git tag -a vX.Y.Z -F catatan-rilis.md
   git push origin vX.Y.Z
   ```

5. Pantau workflow `release.yml`, lalu coba hasilnya:

   ```bash
   npx habibiahmada@latest
   ```

Workflow membutuhkan secret `NPM_TOKEN` di pengaturan repo.

## Nama binary

`scripts/build.sh` menghasilkan file berikut di `dist/`:

| Platform | File |
|----------|------|
| Linux x64 | `habibiahmada-linux-amd64` |
| Linux arm64 | `habibiahmada-linux-arm64` |
| macOS Intel | `habibiahmada-darwin-x64` |
| macOS Apple Silicon | `habibiahmada-darwin-arm64` |
| Windows x64 | `habibiahmada-win-x64.exe` |

Linux x64 memakai nama `amd64` karena npm pernah menghilangkan file ELF yang berakhiran `linux-x64`.

## CI

`ci.yml` memeriksa format, vet, test Go, test pembungkus npm, dan build.

## SSH (dihentikan)

Server SSH di AWS EC2 dimatikan pada 21 November 2026. Kode `cmd/ssh`, `scripts/build-ssh.sh`, dan `deploy/portfolio-ssh.service` masih ada tetapi tidak dipakai. Alasannya ada di [npx-vs-ssh.md](npx-vs-ssh.md).
