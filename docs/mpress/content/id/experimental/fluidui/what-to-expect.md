---
title: "Batasan yang diketahui"
description: "Hal-hal yang belum dapat dilakukan FluidUI."
slug: "experimental/fluidui/what-to-expect"
sourcePath: "experimental/fluidui/what-to-expect.md"
---

FluidUI adalah sebuah eksperimen, dan format filenya dapat berubah.

## Batasan pengeditan dan toolkit

- **Daftar di Go:** semua baris `fluidui.List` dan `fluidui.TableOf` memiliki tinggi yang sama, yaitu setinggi baris tertinggi yang telah ditampilkan.
- **Penggabungan:** Constructor menggambar elemen Go sebagai placeholder dan tidak mengedit UI yang dibuat dengan Go. Setelah dikeluarkan dengan Eject, tidak ada cara untuk kembali.
- **Penggambaran kustom:** komponen menggabungkan kontrol yang sudah ada. Untuk menggambar sendiri, `Widget` dan `Renderer` tersedia secara publik, tetapi belum stabil.
- **Status baru memerlukan Go:** sebuah komponen dapat menggunakan properti yang sudah dimiliki aplikasi Anda, tetapi penambahan properti baru berarti Anda harus mengedit Go dan melakukan build ulang.

## Desktop Linux

- **Linux tanpa sesi desktop:** GTK menunggu portal desktop selama sekitar 25 detik jika tidak ada yang dapat menjalankannya, seperti melalui SSH atau pada server X tanpa desktop. Akibatnya, Constructor dan setiap kali aplikasi dijalankan memerlukan waktu selama itu untuk terbuka. Desktop menjalankan portal tersebut sehingga keduanya terbuka dalam hitungan detik.
- **Jendela transparan sebagian di Linux:** desktop memburamkan tampilan di belakang jendela transparan sebagian hanya jika compositor menyediakan kemampuan tersebut. Kami telah melihatnya pada KDE Plasma 6.8 dengan GTK 4.24. Di lingkungan lain, seperti GNOME atau sesi X11, bilah sisi pada jendela tersebut berupa lapisan warna yang masih memperlihatkan desktop tanpa pemburaman. macOS menampilkan efek kaca buramnya, sedangkan Windows 11 menampilkan Mica. Lihat [Tampilan jendela](/experimental/fluidui/windows/#how-a-window-looks).
- **Ikon baki sistem di GNOME:** GNOME tidak menampilkan ikon baki sistem tanpa ekstensi AppIndicator. Karena itu, ikon dari templat `fluid-tray` tidak muncul di sana sampai ekstensi tersebut dipasang. KDE menampilkannya sebagaimana adanya.
- **Pintasan global di Wayland:** desktop dapat menolak pintasan yang berfungsi ketika aplikasi lain memiliki fokus, seperti yang didaftarkan oleh `app.GlobalShortcut`, dan baru memberitahukannya melalui `ErrorHandler` setelah aplikasi dimulai. Pada `wails3 dev` di KDE, pintasan tersebut ditolak dengan pesan "An app id is required". Templat `fluid-launcher` mendeteksi hal ini, lalu Esc menutupnya alih-alih menyembunyikannya agar aplikasi tidak pernah dibiarkan tersembunyi tanpa cara untuk kembali.
- **Grafis NVIDIA:** dengan driver NVIDIA, aplikasi FluidUI meminta GTK menggunakan renderer OpenGL karena renderer Vulkan GTK mengurangi kecepatan bingkai jendela besar hingga separuhnya di Wayland. Jika `GSK_RENDERER` sudah ditetapkan saat aplikasi dimulai, nilainya tidak diubah. Karena itu, `GSK_RENDERER=vulkan` mengembalikan pilihan bawaan GTK.

## View, ponsel, dan tablet

- **`dropzone` dan `database-form`:** keduanya belum dapat berjalan dalam view, sehingga Library tidak menawarkannya.
- **Ponsel dan tablet:** belum ada yang dijalankan pada perangkat Android. Pada iPhone, hanya pengetikan dan pemasangan yang telah dicoba: aplikasi yang dipasang di sana belum terlihat berhasil dimulai, dan menjaga agar bidang tidak tertutup papan ketik belum pernah dijalankan pada perangkat tersebut. Memutar perangkat Android menghilangkan pilihan teks dalam bidang, dan tindakan urungkan di sana mundur satu huruf setiap kali. Jendela iPad yang mengambang di atas jendela lain mempertahankan teks bilah status berwarna putih. Hanya jendela pertama yang ditampilkan, dan web view sistem di dalam jendela FluidUI juga belum ditampilkan: lihat [Ponsel dan tablet](/experimental/fluidui/mobile/).

## Penandatanganan di macOS

- **Penandatanganan:** `wails3 package` menandatangani aplikasi macOS secara ad hoc. Aplikasi tersebut dapat berjalan di Mac Anda sendiri, tetapi orang yang menerimanya dari Anda akan melihat dialog berjudul "Tidak Dibuka" yang menyatakan bahwa Apple tidak dapat memverifikasi aplikasi tersebut, dengan hanya pilihan **Pindahkan ke Tong Sampah** dan **Selesai**. Pengaturan Sistem > Privasi & Keamanan kemudian mencantumkan aplikasi itu dengan tombol **Tetap Buka**; kami telah melihat tombol tersebut tersedia, tetapi belum memeriksa apakah menekannya akan membuka aplikasi. Solusi yang sebenarnya adalah sertifikat Developer ID dan notarisasi: masukkan keduanya di bawah `signing` dan `notarization` dalam blok `darwin` pada `wails.yaml`, lalu jalankan `wails3 sign`.

## GNOME di Wayland

- **Jendela yang tertutup berhenti menggambar.** GNOME berhenti meminta bingkai baru dari jendela yang sama sekali tidak terlihat. Karena itu, alat otomatisasi MCP yang memerlukan bingkai, seperti alat untuk mengambil tangkapan layar, tidak dapat berjalan saat jendela lain menutupi jendela aplikasi. Tampilkan kembali jendela aplikasi terlebih dahulu.
- **`raise_window` tidak dapat membawa jendela ke depan.** Pencegahan perebutan fokus GNOME menolak permintaan dari aplikasi itu sendiri, sehingga posisi jendela tidak berubah.
- **Papan klip bersifat privat untuk sesi tersebut.** Dalam otomatisasi MCP, secara default apa pun yang disalin atau ditempel oleh alat tetap berada di dalam sesi dan tidak memengaruhi papan klip desktop.

## Proyek lama

### Taskfile dan file build

Proyek yang dibuat sebelum proyek native menggunakan Wake memiliki `Taskfile.yml` dan `build/config.yml`, serta tetap dapat dibangun dengan keduanya: Build, Package, Run, dan halaman Deploy semuanya masih berfungsi, dan proyek tidak dipindahkan tanpa diminta. File-file tersebut tidak diperbarui secara otomatis. Jadi, jika perilaku suatu task berbeda dari panduan ini, bandingkan file tersebut dengan versi `wails3 init` sebelumnya.

`wails3 migrate`, yang hanya tersedia jika `WAILS_EXP_USE_WAKE=1` ditetapkan, belum dapat memigrasikan proyek semacam itu: perintah ini menganggap Taskfile native telah disesuaikan dan meminta Anda untuk mempertahankannya.
Untuk memigrasikannya secara manual, buat proyek baru dengan `wails3 init`, lalu salin `main.go`, `views/`, gambar, serta nama dan versi Anda ke proyek tersebut.

Berikutnya: [Latar belakang](/experimental/fluidui/backgrounds/).
