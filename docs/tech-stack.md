# Tech Stack

| Bagian | Teknologi | Kenapa |
|--------|-----------|--------|
| Bahasa | Go 1.24+ | Satu binary, tidak perlu runtime di laptop pengguna |
| Kerangka TUI | Bubble Tea | Alur `Init`, `Update`, `View` yang mudah diuji |
| Gaya | Lip Gloss | Warna, border, dan layout terminal |
| Huruf besar | go-figure | Banner FIGlet |
| Data | API website dan salinan JSON | Isi sama dengan website, tetap jalan offline |
| Distribusi | npm | `npx` tersedia di laptop kebanyakan developer |
| CI dan rilis | GitHub Actions | Test, build lima platform, publish |

npm hanya mengantar binary. Tidak ada logika tampilan yang ditulis dengan JavaScript.

Server SSH lama memakai Wish. Kodenya masih ada di `cmd/ssh` tetapi tidak di-deploy.

## Website

Repo [portofolio](https://github.com/habibiahmada/portofolio) memakai Next.js, React, TypeScript, Tailwind CSS, dan Supabase, dengan hosting di Vercel.
