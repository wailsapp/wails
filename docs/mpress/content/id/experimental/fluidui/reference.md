---
title: "Referensi perintah"
description: "Semua perintah wails3 untuk proyek FluidUI dan cara memperbaruinya."
slug: "experimental/fluidui/reference"
sourcePath: "experimental/fluidui/reference.md"
---

## Perintah

| Perintah | Fungsinya |
| --- | --- |
| `wails3 init -n <name> -t fluid-starter` | Buat proyek dalam Go, seperti pada [Membuat aplikasi](/experimental/fluidui/#create-an-application). Tambahkan `--look australis` untuk tampilan lainnya, atau `--no-git` untuk tidak menyertakan repositori |
| `wails3 init -n <name> -t fluid-sidebar` | Buat proyek dari tata letak: `fluid-sidebar`, `fluid-tray`, `fluid-navbar`, `fluid-list-detail`, `fluid-wizard`, atau `fluid-launcher`, seperti pada [Memulai dari tata letak](#memulai-dari-tata-letak) |
| `wails3 init -n <name> -t fluid-motion` | Buat tur gerakan, yaitu satu `main.go` yang memuat setiap jenis animasi |
| `wails3 init -n <name> -t fluid-components` | Buat galeri komponen: [setiap komponen](/experimental/fluidui/components/) yang aktif, dalam Go, dan dapat Anda salin |
| `wails3 init -n <name> -t demo-notes` | Buat contoh: `demo-notes`, `demo-tasks`, `demo-dashboard`, `demo-chat`, `demo-gallery`, atau `demo-settings`. Masing-masing dilengkapi data contoh dan README yang menjelaskan hal-hal yang perlu diperhatikan |
| `wails3 init -l --json` | Tampilkan daftar templat sebagai JSON |
| `wails3 docs` | Buka dokumentasi Wails di browser pada panduan aplikasi pertamanya |
| `wails3 dev` | Jalankan dengan pemuatan ulang langsung, seperti yang dilakukan Run. Hanya satu proses yang dapat berjalan per proyek. Pembangunan ulang mempertahankan status aplikasi; `--fresh` tidak mempertahankan apa pun, sedangkan `n` lalu Enter memulai ulang satu kali tanpa mempertahankan apa pun: lihat [Mempertahankan status saat pembangunan ulang](/experimental/fluidui/rebuild-state/) |
| `wails3 build` | Bangun aplikasi |
| `wails3 package` | Buat `.app`, penginstal, atau paket Linux |
| `wails3 shot` | Gambar jendela pertama ke `shot.png` tanpa jendela yang terlihat: jendela nyata di luar layar mengambil gambar pada skala tampilan, menggunakan perangkat grafis apa pun yang tersedia. `--out`, `--dark`, `--width`, dan `--height` bersifat opsional, sedangkan `--view <file>` menggambar tampilan tanpa menjalankan proyek |
| `wails3 mcp` | Jalankan server MCP proyek: alat 34, termasuk alat tampilan dan alat `wails_data_*` yang melakukan hal yang sama seperti `wails3 edit data` |

Perintah untuk tampilan dan Constructor tersedia di [Perintah Constructor](/experimental/constructor/commands/).

## Memulai dari tata letak

Templat-templat ini juga merupakan `main.go`. Masing-masing sudah memiliki struktur aplikasi umum yang siap diisi. Gunakan salah satunya sebagai pengganti `fluid-starter`, seperti dalam `wails3 init -n hello -t fluid-sidebar`:

| Templat | Deskripsi |
| --- | --- |
| `fluid-sidebar` | Jendela standar: bilah samping berisi halaman pada latar belakang buram sistem, di samping area konten berwarna solid |
| `fluid-tray` | Aplikasi di baki sistem, atau di bilah menu pada macOS, dengan ikon yang membuka panel kecil |
| `fluid-navbar` | Bilah navigasi di bagian atas, di atas bilah samping berisi halaman dan halaman yang Anda pilih |
| `fluid-list-detail` | Daftar di samping detail entri yang dipilih, dengan pemisah yang dapat Anda seret |
| `fluid-wizard` | Asisten penyiapan: langkah-langkah, bilah kemajuan, Kembali, dan Berikutnya |
| `fluid-launcher` | Peluncur perintah tanpa bingkai seperti Spotlight, yang dapat ditampilkan kembali dengan pintasan global |

README setiap proyek menjelaskan lokasi setiap bagian dan apa yang perlu diubah terlebih dahulu.

## Memperbarui FluidUI

Untuk memperbarui, jalankan kembali `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`. Renderer disertakan dalam rilis, seperti bagian toolkit lainnya.

Berikutnya: [Status saat pembangunan ulang](/experimental/fluidui/rebuild-state/).
