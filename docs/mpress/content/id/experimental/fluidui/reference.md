---
title: "Referensi perintah"
description: "Semua perintah wails3 untuk proyek FluidUI dan cara memperbaruinya."
slug: "experimental/fluidui/reference"
sourcePath: "experimental/fluidui/reference.md"
---

## Perintah

| Perintah | Fungsinya |
| --- | --- |
| `wails3 init -n <name> -t fluid-starter` | Buat proyek dalam Go, seperti dalam [Membuat aplikasi](/experimental/fluidui/#create-an-application). Tambahkan `--look australis` untuk tampilan lainnya, atau `--no-git` agar repositori tidak disertakan |
| `wails3 init -n <name> -t fluid-sidebar` | Buat proyek dari tata letak: `fluid-sidebar`, `fluid-tray`, `fluid-navbar`, `fluid-list-detail`, `fluid-wizard`, atau `fluid-launcher`, seperti dalam [Memulai dari tata letak](/experimental/fluidui/#start-from-a-layout) |
| `wails3 init -n <name> -t fluid-motion` | Buat tur gerakan, yaitu satu `main.go` yang memuat setiap jenis animasi |
| `wails3 init -n <name> -t fluid-components` | Buat galeri komponen: [setiap komponen](/experimental/fluidui/components/) aktif dalam Go dan dapat Anda salin |
| `wails3 init -n <name> -t demo-notes` | Buat contoh: `demo-notes`, `demo-tasks`, `demo-dashboard`, `demo-chat`, `demo-gallery`, atau `demo-settings`. Masing-masing dilengkapi data contoh dan README yang menjelaskan hal-hal yang perlu diperhatikan |
| `wails3 init -l --json` | Tampilkan daftar templat sebagai JSON |
| `wails3 docs` | Buka dokumentasi Wails di browser pada panduan aplikasi pertamanya |
| `wails3 dev` | Jalankan dengan pemuatan ulang langsung, seperti yang dilakukan Run. Satu proses per proyek. Build ulang mempertahankan status aplikasi; `--fresh` tidak mempertahankan apa pun, sedangkan `n` lalu Enter memulai ulang satu kali tanpa mempertahankan apa pun: lihat [Mempertahankan status saat build ulang](/experimental/fluidui/rebuild-state/) |
| `wails3 build` | Build aplikasi |
| `wails3 package` | Buat `.app`, penginstal, atau paket Linux |
| `wails3 shot` | Render jendela pertama ke `shot.png` tanpa menampilkan jendela: jendela nyata di luar layar mengambil gambar pada skala tampilan menggunakan perangkat grafis apa pun yang tersedia. `--out`, `--dark`, `--width`, dan `--height` bersifat opsional, sedangkan `--view <file>` merender tampilan tanpa menjalankan proyek |
| `wails3 mcp` | Jalankan server MCP proyek: alat 34, termasuk alat tampilan dan alat `wails_data_*`, yang melakukan hal yang sama seperti `wails3 edit data` |

Perintah untuk tampilan dan Constructor tersedia dalam [Perintah Constructor](/experimental/constructor/commands/).

## Memperbarui FluidUI

Untuk memperbarui, jalankan kembali `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`. Renderer disertakan dalam rilis, seperti bagian toolkit lainnya.

Berikutnya: [Batasan yang diketahui](/experimental/fluidui/what-to-expect/).
