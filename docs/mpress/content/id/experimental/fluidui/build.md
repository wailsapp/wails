---
title: "Membangun dan mengemas"
description: "Bangun dan kemas aplikasi untuk komputer Anda, serta jalankan aplikasi tersebut pada mesin tanpa GPU."
slug: "experimental/fluidui/build"
sourcePath: "experimental/fluidui/build.md"
---

Jalankan ini:

```sh
wails3 build
```

Aplikasi berada di `bin/`. Aplikasi tidak memerlukan file lain dan tidak memantau perubahan.

## Mengemas aplikasi

Untuk memberikannya kepada orang lain, jalankan ini:

```sh
wails3 package
```

Perintah ini membuat `.app` dan `.dmg` di macOS, `.exe` dan penginstal di Windows, serta program beserta paket `.deb`, `.rpm`, Arch, dan AppImage di Linux; semuanya berada di `bin/`. `.app` dan `.dmg` menggunakan nama produk proyek. Paket yang tidak dapat dibuat oleh komputer ini akan dilewati beserta alasannya, sedangkan paket lainnya tetap dibuat. Penginstal dibuat dengan Go; NSIS hanya diperlukan jika proyek meminta fitur yang hanya dapat dilakukan oleh NSIS, seperti skrip penginstalnya sendiri. AppImage hanya dapat dibuat di Linux.

### Memilih format paket

Kode, tampilan, gambar, dan tema Anda dikompilasi ke dalam aplikasi, sehingga tidak ada file yang perlu dipilih. Yang dapat Anda pilih adalah format pembungkusnya di `wails.yaml`:

```yaml
darwin:
  formats: [dmg]
windows:
  formats: [nsis]
linux:
  formats: [deb, rpm, archlinux, appimage]
```

Hapus suatu format, maka `wails3 package` tidak akan membuatnya. `.app`, `.exe`, dan program selalu dibuat. Setiap komputer membaca daftarnya sendiri.

## Ponsel dan tablet

Proyek yang sama dapat dibangun untuk iOS dan Android: `wails3 build --targets ios/arm64` membuat `bin/<product_name>-ios.app` untuk Simulator iOS, dan `wails3 build --targets android/arm64` membuat AAB untuk Google Play. Kebutuhan masing-masing serta cara menjalankan dan menandatanganinya dijelaskan di [Ponsel dan tablet](/experimental/fluidui/mobile/).

## Ikon dan proses build

`build/appicon.png` adalah ikon aplikasi di setiap platform: ganti file tersebut, lalu `wails3 package` berikutnya akan menggunakannya. Bentuk persegi dengan ukuran 1024 × 1024 adalah yang terbaik. Jendela citra diska menampilkan `build/darwin/dmg-background.png` berukuran 540 × 380, yang awalnya menggunakan milik Wails, jadi ganti juga sebelum Anda memberikannya kepada siapa pun.

### Wake dan rencana build

Proyek native dibangun dengan Wake, mesin build Wails, dan hanya memerlukan `project.native: true` di `wails.yaml` untuk melakukannya. `wails3 build --plan` mencetak tindakan yang akan dilakukan oleh proses build tanpa benar-benar menjalankannya, dan hasil yang dihasilkan oleh proses build disimpan di `.wails/`, yang tidak disertakan dalam Git.

## Pada mesin tanpa GPU

Aplikasi yang telah dibangun menolak menggunakan perender perangkat lunak kecuali seseorang mengizinkannya. Aplikasi segera menuliskan alasannya ke stderr, ke mana pun stderr diarahkan, lalu keluar dengan status 1. `WAILS_FLUIDUI_SOFTWARE=1` mengizinkannya berjalan satu kali tersebut.

### Dialog perenderan perangkat lunak

Jika dimulai dari pengelola file, tempat tidak ada yang dapat membaca stderr, aplikasi juga menampilkan pertanyaan dalam dialog: **Gunakan perenderan perangkat lunak** akan memulainya kembali, dan aplikasi mengingat pilihan tersebut khusus untuk aplikasi ini di `Wails/software-rendering` dalam folder konfigurasi pengguna Anda. Hapus file tersebut dari sana agar pertanyaan ditampilkan lagi. Pilihan ini hanya mengizinkan aplikasi menerima perangkat lunak. Jika komputer memiliki GPU, aplikasi menggunakan GPU. Dialog tidak ditampilkan jika stderr berupa terminal, pipe, atau file; jika `CI` atau `SSH_CONNECTION` ditetapkan; atau jika tidak ada tampilan. SIGTERM atau SIGINT mengakhiri aplikasi yang sedang menunggu. Di Windows, aplikasi hasil build yang dijalankan dari PowerShell mencetak alasannya setelah prompt, dan PowerShell tidak mendeteksi status keluarnya. macOS tidak menyediakan perender perangkat lunak.

Berikutnya: [Ponsel dan tablet](/experimental/fluidui/mobile/).
