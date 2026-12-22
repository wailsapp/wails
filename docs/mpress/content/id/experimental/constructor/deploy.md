---
title: "Build, kemas, dan tandatangani"
description: "Beri nama aplikasi Anda, pilih hasil yang dibuat Package untuk setiap sistem, tandatangani, lalu ikuti proses build di Pipeline dari tahap Deploy pada Constructor."
slug: "experimental/constructor/deploy"
sourcePath: "experimental/constructor/deploy.md"
---

Tahap **Deploy** mengubah proyek Anda menjadi sesuatu yang dapat diserahkan kepada orang lain. Panel di sebelah kiri menampilkan nama aplikasi dan apa yang akan dibuat. **Build** dan **Package** berada di bagian bawahnya, sedangkan **Pipeline** di sebelah kanan mengikuti setiap langkah saat dijalankan.

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Deploy: identitas aplikasi dan hasil yang dibuat Package di sebelah kiri, dengan Build dan Package di bagian bawahnya, serta Pipeline di sebelah kanan, mulai dari tampilan, kompilasi, hingga setiap paket Linux" expand}

## Beri nama

Bagian atas panel Deploy memuat identitas aplikasi: **Nama produk**, **Perusahaan**, **ID aplikasi**, **Versi**, dan di bawah **Detail**, sebuah **Deskripsi**. Setiap nilai disimpan ke `wails.yaml` di bawah `project:` saat Anda meninggalkan kolom tersebut. Mengganti nama produk juga mengganti nama jendela yang judulnya masih menggunakan nama lama.

Ikon menggunakan satu gambar untuk setiap sistem: PNG atau JPEG persegi, idealnya berukuran 1024 × 1024, yang disimpan sebagai `build/appicon.png`. Tekan **Ubah…** untuk memilih gambar lain. Gambar yang tidak persegi akan ditolak, sedangkan gambar kecil diterima dengan peringatan bahwa tampilannya akan terlihat buram.

## Build dan Package

- **Build** adalah `wails3 build`: aplikasi untuk komputer ini, tanpa mengemasnya.
- **Package** adalah `wails3 package`: aplikasi dan paket yang dipilih di bagian **Hasil Package**.

Console menampilkan output keduanya, dan judulnya menampilkan "Berhasil di-build" atau "Berhasil dikemas" setelah proses selesai, beserta **Tampilkan** untuk menampilkan hasil di pengelola file Anda dan **Buka aplikasi hasil build** untuk menjalankannya. Jika terjadi kegagalan, judul akan menjelaskan penyebabnya, langkah yang gagal berubah menjadi merah di Pipeline, dan langkah-langkah sesudahnya menampilkan "Diblokir".

## Pilih hasil yang dibuat Package

**Hasil Package** mencantumkan apa saja yang dapat dibuat oleh komputer ini. Aplikasinya sendiri selalu dibuat. Setiap paket memiliki tombol alih, dan **>** di sebelahnya membuka pengaturannya.

@tabs{sync-key="platform"}
[macOS]
- **Citra disk** (`.dmg`), yaitu jendela tempat seseorang menyeret aplikasi Anda ke Applications. Aktif secara default.

[Windows]
- **Penginstal** (`.exe`), yaitu penginstal NSIS. Aktif secara default. Penginstal bawaan dibuat dengan Go, sehingga NSIS hanya diperlukan untuk skrip buatan Anda sendiri, define, atau bahasa selain Inggris.
- **MSIX**.

[Linux]
- **Debian dan Ubuntu** (`.deb`), **Fedora** (`.rpm`), **Arch** (`.pkg.tar.zst`), dan **Void** (`.xbps`), yang mengandalkan GTK dan WebKitGTK dari sistem.
- **AppImage**, yang menyertakan keduanya. Aktif secara default.

@end

Pilihan Anda disimpan di `wails.yaml` sebagai `formats:` di bawah setiap sistem. Paket yang alatnya tidak tersedia akan menampilkan tombol peringatan, seperti **Memerlukan NSIS**, di sebelah tombol alihnya.

**Target lain** di bawahnya mencantumkan sistem lain beserta jumlah paket yang dibuat oleh masing-masing sistem. Pilih salah satunya untuk menentukan apa yang akan dibuat dan menjalankan Package untuk sistem tersebut dari sini, jika komputer ini mampu melakukannya. **Alat** menjelaskan apa yang diperlukan untuk melakukan build bagi sistem lain, seperti Docker atau Podman.

## Tandatangani

Aktifkan **Tandatangani** untuk menandatangani hasil yang dibuat Package agar dapat dibuka di komputer orang lain tanpa peringatan. Catatan di sebelahnya menjelaskan cakupan proses tersebut, misalnya "Ditandatangani dan dinotariskan" atau "Tidak ditandatangani". Penandatanganan memerlukan pengaturan berikut terlebih dahulu:

@tabs{sync-key="platform"}
[macOS]
Sebuah **Identitas penandatanganan** atau **File sertifikat** (`.p12`), di bawah **Penandatanganan** dalam pengaturan macOS. Tanpa keduanya, aplikasi ditandatangani secara ad hoc dan hanya berlaku untuk Mac ini. Dengan **Profil Keychain** dari `xcrun notarytool store-credentials`, atau kunci API App Store Connect beserta ID kunci dan ID penerbitnya, Package juga menotariskannya.

[Windows]
Sebuah **File sertifikat** (`.pfx`) atau **Sidik jari sertifikat**, di bawah **Penandatanganan** dalam pengaturan Windows. Sidik jari memerlukan SignTool. **Server stempel waktu** adalah `http://timestamp.digicert.com` kecuali Anda menetapkan server lain.

[Linux]
Sebuah **File kunci PGP**, di bawah **Penandatanganan** dalam pengaturan Linux. AppImage dan paket Void tidak dapat ditandatangani, jadi nonaktifkan keduanya untuk menandatangani paket lainnya.

@end

Tandatangani menulis profil bernama `signed` ke `wails.yaml`, dan saat fitur ini aktif, Package adalah `wails3 build signed`. Jika `wails.yaml` sudah memiliki profil dengan nama tersebut yang bukan ditulis oleh Tandatangani, ganti namanya terlebih dahulu.

## Pengaturan untuk setiap sistem

**>** di sebelah paket, atau sistem di bawah **Target lain**, membuka pengaturannya di panel **Target**, yang menggantikan Pipeline dan Console hingga Anda menutupnya. Tabnya adalah **macOS**, **Windows**, **Linux**, **Default**, dan **Alat**.

@tabs{sync-key="platform"}
[macOS]
- **Aplikasi**: **macOS minimum**.
- **Citra disk**: **Desain citra disk…** membuka alat desain untuk jendelanya. Seret ikon untuk mengatur posisinya, lalu pilih ukuran, warna latar belakang, gradien, atau gambar. Desain disimpan ke `build/darwin/dmg.json` setiap kali Anda mengubahnya.
- **Penandatanganan** dan **Notarisasi**, seperti dijelaskan di atas.

[Windows]
- **Penginstal**: **Instal untuk** semua orang atau hanya orang yang melakukan instalasi, **Bahasa**, **Pintasan**, **Kompresi**, **Folder instalasi**, **File lisensi**, serta, untuk aplikasi dengan tampilan web, apakah **WebView2** akan diinstal jika belum tersedia. **Skrip penginstal** buatan Anda sendiri menggantikan skrip bawaan.
- **MSIX**: **Penerbit**, yang harus cocok dengan subjek sertifikat, dan **Manifes**.
- **Penandatanganan**, seperti dijelaskan di atas.

[Linux]
- **Semua paket**: **Pemelihara**, sebagai `Name <email>`.
- **Dependensi** setiap paket, dan **Bagian** milik sebuah `.deb`.
- **AppImage**: **Kategori**, **GTK** 3 atau 4, **Informasi pembaruan**, dan
  **File checksum**-nya.
- **Penandatanganan**, di atas.

@end

Pengaturan berasal dari `wails.yaml` proyek, atau jika tidak ada, dari nilai default Anda sendiri, atau jika masih tidak ada,
dari nilai bawaan. Labelnya menunjukkan sumber yang digunakan. Arahkan penunjuk ke pengaturan untuk menetapkannya dalam
proyek ini, kembali ke nilai default, atau **Simpan sebagai nilai default Anda untuk semua proyek**. Tab
**Nilai default** mencantumkan nilai default Anda, yang disimpan di `~/.config/wails/defaults.yaml` pada setiap
sistem, atau di bawah `$XDG_CONFIG_HOME` jika opsi tersebut ditetapkan.

## Ponsel dan tablet

**Target lain** juga mencantumkan iOS dan Android. Pilih salah satunya. Jika proyek belum dapat di-build
untuk target tersebut, **Tambahkan iOS** atau **Tambahkan Android** akan menambahkannya. Tindakan ini hanya menulis target ke
`wails.yaml`: tampilan dan kode Go Anda tetap seperti semula, sedangkan Wake membuat proyek ponsel
di bawah `.wails` setiap kali melakukan build. Proyek yang di-build dengan Taskfile harus
beralih ke Wake terlebih dahulu.

- **iOS** di-build pada Mac dengan Xcode. Di Windows atau Linux, Anda tetap dapat menambahkan dan
  menyiapkannya, lalu melakukan build pada Mac. **Build untuk Simulator** membuat aplikasi untuk iOS Simulator dan
  tidak memerlukan akun Apple. **Paketkan untuk iOS** membuat `.ipa` untuk perangkat atau App Store,
  serta memerlukan **Identitas penandatanganan** dan **Profil penyediaan**.
- **Android** memerlukan Java, Android SDK, dan Android NDK. Tab **Alat** menunjukkan cara menginstal masing-masing komponen. **Paketkan untuk Android** membuat paket
yang tidak ditandatangani sehingga Play Console menolaknya. **Paketkan dan tandatangani** membuat paket yang ditandatangani,
serta memerlukan **Keystore**, **Alias kunci**, dan **Variabel kata sandi**: nama
variabel lingkungan yang menyimpan kata sandi dan ditetapkan sebelum Anda memulai Constructor.

Halaman ponsel menyebutkan setiap alat yang belum tersedia serta hasil dari setiap build yang ditampilkan di Pipeline.
[Ponsel dan tablet](/experimental/fluidui/mobile/) membahas alat serta cara menjalankan aplikasi pada
simulator, emulator, atau perangkat.

## Alat

Tab **Alat** menunjukkan apa saja yang terinstal di komputer ini. Hanya Go yang wajib tersedia:
yang lain hanya diperlukan untuk paket dan target yang menyebutkannya, seperti NSIS, Docker
atau Podman, Xcode, atau SignTool. Alat yang belum tersedia memiliki opsi **Cara menginstal** beserta perintah untuk
sistem Anda. Setelah menginstalnya, **Periksa lagi** akan melakukan pemeriksaan ulang.

## Pipeline

**Pipeline** menggambarkan langkah-langkah Build dan Package sebelum dijalankan berdasarkan rencana
dari [Wake](/experimental/wake/), yaitu sistem build: tampilan, ikon, kompilasi,
penandatanganan, dan setiap paket. Saat dijalankan, setiap langkah menyala, lalu menunjukkan durasi pengerjaannya,
atau "Terkini" jika tidak ada perubahan. Klik langkah yang telah selesai untuk melihat hasilnya, atau langkah
yang gagal untuk melihat penyebabnya di Console. Seret untuk menjelajahinya. Gunakan roda tetikus, gestur cubit, atau
Ctrl-gulir untuk memperbesar atau memperkecil.

Proyek yang dibuat sebelum Wake di-build dengan Taskfile. Tahap Deploy-nya berfungsi, tetapi beberapa
pengaturan diredupkan dan Sign menampilkan "Hanya Wake". `wails3 migrate` belum dapat memigrasikan proyek
seperti ini. Jadi, untuk memindahkannya ke Wake, buat proyek baru dengan `wails3 init`, lalu salin
`main.go`, `views/`, dan gambar Anda ke dalamnya, seperti yang dijelaskan dalam [Batasan yang diketahui](/experimental/fluidui/what-to-expect/).

Berikutnya: [Pengaturan dan tutorial](/experimental/constructor/settings/).
