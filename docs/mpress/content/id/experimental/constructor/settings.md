---
title: "Pengaturan, tutorial, dan layar Mulai"
description: "Pengaturan Constructor, enam tutorialnya, dan yang ditawarkan layar Mulai: proyek terbaru Anda, templat, serta cara memperbaiki proyek yang dipindahkan."
slug: "experimental/constructor/settings"
sourcePath: "experimental/constructor/settings.md"
---

## Pengaturan

Buka **Pengaturan…** dari menu Lainnya (**⋯**), atau tekan Ctrl+, (⌘, di macOS). Perubahan langsung diterapkan dan disimpan untuk penggunaan berikutnya. **Kembalikan ke bawaan** memulihkan semuanya.

| Pengaturan | Pilihan |
| --- | --- |
| **Tampilan** | Digital Wales, dengan warna merek Wails, atau Klasik |
| **Terang atau gelap** | Mengikuti desktop, Terang, atau Gelap. Tombol Tampilan di bilah atas juga mengatur pilihan ini |
| **Gradien merek pada sorotan** | Aktif atau nonaktif, dengan Digital Wales |
| **Lampu** | Hingga empat cahaya pada kontrol milik Constructor sendiri, yang awalnya menggunakan satu cahaya putih dari atas. Klik salah satunya untuk menempatkannya pada bidang bundar serta mengatur intensitas dan warnanya, atau **+** untuk menambahkan cahaya |
| **Ukuran teks** | Lebih kecil, Bawaan, Lebih besar, atau Terbesar, untuk semua teks Constructor |
| **Font antarmuka** | Inter, atau font lain yang ditemukan di komputer Anda, mulai saat aplikasi dibuka kembali |
| **Kurangi gerakan** | Menghentikan animasi panel, pengalih stage, dan progres |
| **Tutorial di layar Mulai** | Aktif, atau nonaktif untuk menyembunyikannya |
| **Font** dan **Ukuran font** | Font Editor, yang berlaku mulai saat aplikasi dibuka kembali |
| **Nilai di samping kode saat dijeda** | Aktif atau nonaktif |
| **Nilai di bawah penunjuk saat dijeda** | Aktif atau nonaktif |
| **Jeda saat terjadi panic** | Nonaktif, atau aktif untuk berhenti saat terjadi panic ketika melakukan debug |
| **Tampilkan goroutine milik runtime** | Nonaktif, atau aktif untuk mencantumkan goroutine milik Go dalam Goroutine |

Tampilan Constructor tidak menentukan tampilan aplikasi Anda. Tampilan aplikasi Anda, Borealis atau Australis, dipilih saat Anda membuatnya dan diubah di tab **Proyek** pada Inspector.

## Tutorial

Enam tutorial mengajarkan penggunaan Constructor melalui praktik. Masing-masing menggunakan proyek latihan tersendiri, sehingga tidak ada proyek Anda yang disentuh. Seluruhnya memerlukan waktu sekitar 18 menit.

| Tutorial | Yang Anda lakukan | Waktu |
| --- | --- | --- |
| **Layar pertama Anda** | Tambahkan tombol, tentukan fungsinya, buat lebih lebar, lalu jalankan aplikasi Anda | 3 menit |
| **Hubungkan ke Go** | Hubungkan tombol ke Go, tulis satu baris kode Go, lalu coba di aplikasi Anda | 4 menit |
| **Lihat tindakan aplikasi Anda** | Jalankan aplikasi Anda, tekan salah satu tombolnya, lalu temukan penekanan tersebut di Linimasa | 3 menit |
| **Hidupkan tampilannya** | Beri tombol animasi masuk, lalu putar animasi tersebut di kanvas. Tidak perlu melakukan build | 2 menit |
| **Buat komponen** | Buat kontrol sendiri, simpan di Pustaka, lalu gunakan di halaman | 3 menit |
| **Distribusikan aplikasi** | Beri nama aplikasi Anda dan kemas agar dapat digunakan orang lain | 3 menit |

Mulai tutorial dari layar Mulai, atau dari **Bantuan** › **Tutorial: <name>** di menu. Sebuah kartu di sudut layar memberi tahu langkah berikutnya dan otomatis berlanjut setelah Anda menyelesaikannya, di mana pun Anda melakukannya. Pada kartu tersebut:

- **Kembali** membuka langkah sebelumnya.
- **Lewati langkah** melanjutkan tutorial tanpa menyelesaikan langkah tersebut. Untuk langkah yang diperlukan oleh langkah-langkah berikutnya, tombol ini bertuliskan **Kerjakan untuk saya** dan akan mengerjakannya.
- **Keluar dari tutorial** menutup kartu dan menyimpan posisi Anda. Lanjutkan kembali melalui **Lanjutkan** di layar Mulai, atau **Lanjutkan Tutorial** di menu.

Setelah tutorial selesai, tutorial berikutnya akan ditawarkan. Proyek latihannya tetap menjadi milik Anda, dalam folder bernama `Constructor tutorials` di folder beranda Anda.

## Layar Mulai

Layar Mulai terbuka jika tidak ada proyek yang dapat dibuka. Anda juga dapat membukanya melalui **Layar Mulai…** di menu Lainnya.

Saat pertama kali dibuka, layar ini menyambut Anda dengan **Mulai tutorial pertama**, **Proyek baru…**, dan **Buka folder…**, kemudian menampilkan tutorial dan templat. Setelah Anda memiliki proyek, **Proyek terbaru** ditampilkan terlebih dahulu, dengan templat dan tutorial di sampingnya. Proyek terbaru yang foldernya sudah tidak ada akan menampilkan "Tidak ditemukan", beserta **Hapus**.

Templat tersedia dalam tiga tab: **Pemula** sebagai titik awal, **Tata letak**, dan **Contoh** aplikasi yang sudah selesai. Setiap templat berupa gambar jendela aplikasinya. Pilih salah satunya untuk membuka **Proyek baru** menggunakan templat tersebut, seperti yang ditunjukkan dalam [Buka Constructor](/experimental/constructor/#open-constructor).

### Sembunyikan tutorial

Jika tidak menginginkan tutorial, tekan **Sembunyikan** di samping judulnya. Tutorial akan disembunyikan dari layar Mulai secara permanen, dan **Urungkan** akan menampilkannya kembali selama halaman masih terbuka. Untuk melihatnya lagi nanti, aktifkan **Tutorial di layar Mulai** dalam Pengaturan, atau pilih **Tutorial…** dari menu. Tutorial tetap tersedia di menu saat disembunyikan.

### Proyek yang dipindahkan

Proyek yang dibuat dengan `wails3` yang telah dirilis memerlukan modul FluidUI seperti dependensi Go lainnya, sehingga Anda dapat memindahkannya ke mana saja. Sebaliknya, proyek yang dibuat oleh `wails3` yang dibangun dari working copy Wails akan dibangun menggunakan working copy tersebut melalui baris `replace` dalam `go.mod`-nya. Jika Anda memindahkan proyek atau working copy tersebut, baris itu tidak lagi mengarah ke apa pun, dan saat proyek dibuka, layar Mulai akan ditampilkan beserta catatan yang menjelaskan hal tersebut. **Arahkan ke toolkit ini** akan menulis ulang baris tersebut agar mengarah ke working copy asal Constructor, lalu membuka proyek. `wails3 edit
toolkit`, yang dijalankan di folder proyek, melakukan hal yang sama.

## Yang baru

Constructor menampilkan hal-hal baru di FluidUI saat pertama kali dimulai setelah pembaruan. Untuk membacanya lagi, pilih **Yang baru** dari menu Lainnya.
