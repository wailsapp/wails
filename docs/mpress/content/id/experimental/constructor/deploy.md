---
title: "Build, kemas, dan tanda tangani"
description: "Beri nama aplikasi Anda, pilih apa yang dibuat oleh Package untuk setiap sistem, tanda tangani, lalu pantau proses build di Pipeline, dari tahap Deploy milik Constructor."
slug: "experimental/constructor/deploy"
sourcePath: "experimental/constructor/deploy.md"
---

Tahap **Deploy** mengubah proyek Anda menjadi sesuatu yang dapat diberikan kepada orang lain. Panel di sebelah kiri menunjukkan nama aplikasi dan apa yang akan dibuat. **Build** dan **Package** berada di bagian bawahnya, sedangkan **Pipeline** di sebelah kanan menampilkan setiap langkah saat dijalankan.

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Deploy: identitas aplikasi dan apa yang dibuat oleh Package di sebelah kiri, dengan Build dan Package di bagian bawahnya, serta Pipeline di sebelah kanan, mulai dari tampilan, proses kompilasi, hingga setiap paket Linux" expand}

## Beri nama

Bagian atas panel Deploy memuat identitas aplikasi: **Nama produk**, **Perusahaan**, **ID aplikasi**, **Versi**, serta **Deskripsi** di bawah **Detail**. Setiap nilai disimpan ke `wails.yaml`, di bawah `project:`, saat Anda meninggalkan kolom tersebut. Mengganti nama produk juga mengganti nama jendela yang judulnya menggunakan nama lama.

Ikon menggunakan satu gambar untuk semua sistem: PNG atau JPEG persegi, idealnya berukuran 1024 × 1024, yang disimpan sebagai `build/appicon.png`. Tekan **Ubah…** untuk memilih gambar lain. Gambar yang tidak persegi akan ditolak, sedangkan gambar kecil diterima dengan peringatan bahwa tampilannya akan kurang tajam.

## Build dan Package

- **Build** adalah `wails3 build`: aplikasi untuk komputer ini, tanpa mengemasnya.
- **Package** adalah `wails3 package`: aplikasi beserta paket yang dipilih di bagian **Yang dibuat Package**.

Console menampilkan keluarannya, dan judulnya menampilkan "Berhasil di-build" atau "Berhasil dikemas" setelah proses selesai, dengan **Tampilkan** untuk menampilkan hasil di pengelola berkas Anda dan **Buka aplikasi hasil build** untuk menjalankannya. Jika terjadi kegagalan, judul menjelaskan penyebabnya, langkah yang gagal berubah merah di Pipeline, dan langkah-langkah setelahnya menampilkan "Diblokir".

## Pilih apa yang dibuat oleh Package

**Yang dibuat Package** mencantumkan apa saja yang dapat dibuat oleh komputer ini. Aplikasinya sendiri selalu dibuat. Setiap paket memiliki sakelar, dan **>** di sampingnya akan membuka pengaturannya.

@tabs{sync-key="platform"}
[macOS]
- **Citra disk** (`.dmg`), yaitu jendela tempat seseorang menyeret aplikasi Anda ke Applications. Aktif secara default.

[Windows]
- **Penginstal** (`.exe`), yaitu penginstal NSIS. Aktif secara default. Penginstal bawaan dibuat dengan Go, sehingga NSIS hanya diperlukan untuk skrip buatan Anda sendiri, definisi, atau bahasa selain Inggris.
- **MSIX**.

[Linux]
- **Debian dan Ubuntu** (`.deb`), **Fedora** (`.rpm`), **Arch** (`.pkg.tar.zst`), dan **Void** (`.xbps`), yang mengandalkan GTK dan WebKitGTK dari sistem.
- **AppImage**, yang menyertakan keduanya. Aktif secara default.

@end

Pilihan Anda disimpan di `wails.yaml` sebagai `formats:` pada setiap sistem. Paket yang alatnya tidak tersedia akan menampilkan tombol peringatan, seperti **Memerlukan NSIS**, di samping sakelarnya.

**Target lain** di bawah mencantumkan sistem lain beserta jumlah paket yang dibuat untuk masing-masing sistem. Pilih salah satunya untuk menentukan apa yang dibuat dan mengemas aplikasi bagi sistem tersebut dari sini, jika komputer ini mampu melakukannya. **Alat** menjelaskan apa yang diperlukan untuk melakukan build bagi sistem lain, seperti Docker atau Podman.

## Tanda tangani

Aktifkan **Tanda tangani** untuk menandatangani apa yang dibuat oleh Package agar dapat dibuka di komputer orang lain tanpa peringatan. Di sampingnya, sebuah catatan menjelaskan cakupannya, seperti "Ditandatangani dan dinotarisasi" atau "Tidak ditandatangani". Penandatanganan memerlukan konfigurasi terlebih dahulu:

@tabs{sync-key="platform"}
[macOS]
**Identitas penandatanganan** atau **file sertifikat** (`.p12`), di bagian **Penandatanganan** dalam pengaturan macOS. Tanpa keduanya, aplikasi ditandatangani secara ad hoc, hanya untuk Mac ini. Dengan **profil Keychain** dari `xcrun notarytool store-credentials`, atau kunci API App Store Connect beserta ID dan ID penerbitnya, Package juga menotarisasi aplikasi tersebut.

[Windows]
Sebuah **Berkas sertifikat** (`.pfx`) atau **Thumbprint sertifikat**, di bawah **Penandatanganan** dalam pengaturan Windows. Thumbprint memerlukan SignTool. **Server stempel waktu** adalah `http://timestamp.digicert.com` kecuali jika Anda menetapkan server lain.

[Linux]
Sebuah **Berkas kunci PGP**, di bawah **Penandatanganan** dalam pengaturan Linux. AppImage maupun paket Void tidak dapat ditandatangani, jadi nonaktifkan keduanya untuk menandatangani paket lainnya.

@end

Fitur Tanda tangani menulis profil bernama `signed` ke `wails.yaml`, dan saat fitur tersebut aktif, Package adalah `wails3 build signed`. Jika `wails.yaml` sudah memiliki profil dengan nama tersebut yang tidak ditulis oleh fitur Tanda tangani, ganti namanya terlebih dahulu.

## Pengaturan untuk setiap sistem

**>** di samping paket, atau sistem di bawah **Target lain**, membuka pengaturannya di panel **Target**, yang menggantikan Pipeline dan Console sampai Anda menutupnya. Tab-tabnya adalah **macOS**, **Windows**, **Linux**, **Default**, dan **Alat**.

@tabs{sync-key="platform"}
[macOS]
- **Aplikasi**: **macOS minimum**.
- **Citra disk**: **Desain citra disk…** membuka alat desain untuk jendelanya. Seret ikon untuk mengatur posisinya, lalu pilih ukuran, warna latar belakang, gradien, atau gambar. Desain disimpan ke `build/darwin/dmg.json` setiap kali Anda mengubahnya.
- **Penandatanganan** dan **Notarisasi**, seperti dijelaskan di atas.

[Windows]
- **Penginstal**: **Instal untuk** semua orang atau hanya orang yang menginstal, **Bahasa**, **Pintasan**, **Kompresi**, **Folder instalasi**, **Berkas lisensi**, dan, untuk aplikasi dengan tampilan web, apakah akan menginstal **WebView2** jika belum tersedia. **Skrip penginstal** buatan Anda sendiri akan menggantikan skrip bawaan.
- **MSIX**: **Penerbit**, yang harus cocok dengan subjek sertifikat, dan **Manifes**.
- **Penandatanganan**, seperti dijelaskan di atas.

[Linux]
- **Semua paket**: **Pemelihara**, dalam format `Name <email>`.
- **Dependensi** setiap paket, serta **Bagian** milik `.deb`.
- **AppImage**: **Kategori**, **GTK** 3 atau 4, **Informasi pembaruan**, dan
  **File checksum**.
- **Penandatanganan**, di atas.

@end

Suatu pengaturan berasal dari `wails.yaml` proyek, atau dari default Anda sendiri, atau dari
nilai bawaan, dan labelnya menunjukkan sumbernya. Arahkan penunjuk ke pengaturan untuk menetapkannya dalam
proyek ini, mengembalikannya ke default, atau memilih **Simpan sebagai default Anda untuk semua proyek**. Tab
**Default** mencantumkan default Anda, yang disimpan di `~/.config/wails/defaults.yaml` pada setiap
sistem, atau di bawah `$XDG_CONFIG_HOME` jika nilai tersebut ditetapkan.

## Alat

Tab **Alat** menunjukkan apa saja yang terinstal di komputer ini. Hanya Go yang wajib tersedia:
yang lain hanya diperlukan untuk paket dan target yang menyebutkannya, seperti NSIS, Docker
atau Podman, Xcode, atau SignTool. Alat yang belum tersedia memiliki opsi **Cara menginstal** beserta perintah untuk
sistem Anda, dan **Periksa lagi** akan memeriksanya kembali setelah Anda menginstalnya.

## Pipeline

**Pipeline** menggambarkan langkah-langkah Build dan Package sebelum dijalankan berdasarkan rencana
dari [Wake](/experimental/wake/), sistem build: tampilan, ikon, kompilasi,
penandatanganan, dan setiap paket. Saat dijalankan, setiap langkah menyala, lalu menunjukkan durasinya,
atau "Sudah mutakhir" jika tidak ada yang berubah. Klik langkah yang telah selesai untuk melihat hasilnya, atau langkah
yang gagal untuk melihat penyebabnya di Console. Seret untuk menggeser tampilan. Gunakan roda tetikus, gestur cubit, atau
Ctrl-scroll untuk memperbesar atau memperkecil tampilan.

Proyek yang dibuat sebelum Wake dibangun menggunakan Taskfile. Tahap Deploy-nya berfungsi, tetapi beberapa pengaturan diredupkan, dan Sign menampilkan "Khusus Wake". `wails3 migrate` belum dapat memigrasikan proyek seperti itu. Jadi, untuk memindahkannya ke Wake, buat proyek baru dengan `wails3 init` lalu salin `main.go`, `views/`, dan gambar Anda ke dalamnya, seperti dijelaskan dalam [Batasan yang diketahui](/experimental/fluidui/what-to-expect/).

Berikutnya: [Pengaturan dan tutorial](/experimental/constructor/settings/).
