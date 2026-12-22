---
title: "Contoh FluidUI"
description: "Enam aplikasi native kecil untuk dipelajari, dijalankan, dan disimpan: catatan, papan tugas, dasbor, obrolan, galeri, dan pengaturan bertema"
slug: "tutorials/06-fluidui-examples"
sourcePath: "tutorials/06-fluidui-examples.md"
---

Setiap contoh adalah aplikasi FluidUI kecil yang lengkap dengan data contohnya sendiri, sehingga langsung tampak aktif saat pertama kali dijalankan tanpa akun dan tanpa jaringan. Setiap contoh cukup singkat untuk dipelajari dalam sekali duduk, dan `README.md` setiap proyek menjelaskan bagian yang perlu diperhatikan.

@note{type="caution" title="Eksperimental"}
FluidUI adalah eksperimen yang harus diaktifkan secara khusus. [Aktifkan](/experimental/fluidui/#turn-it-on) sebelum mengikuti halaman ini.

@end

## Dapatkan satu contoh

Di Constructor, buka tab **Contoh** pada layar Mulai, pilih salah satu, lalu beri nama dan tentukan foldernya. Dari terminal:

```bash
wails3 init -n tasks -t demo-tasks
cd tasks
wails3 dev
```

`wails3 init -l` mencantumkan semuanya setelah FluidUI [diaktifkan](/experimental/fluidui/#turn-it-on), dan `wails3 constructor` membuka proyek dengan grafik Connections yang menunjukkan hubungan antarbagian.

## Contoh yang tersedia

| Templat | Deskripsi | Yang ditunjukkan |
| --- | --- | --- |
| `demo-notes` | Catatan dengan pencarian, editor, dan Simpan | Daftar, teks, baris `{row.title}`, komponen khusus tanpa kompilasi, dan berkas di disk |
| `demo-tasks` | Papan tugas tiga kolom | Seret dan lepas dengan tetikus atau papan ketik, pengurutan ulang, dialog berisi formulir, Go di dalam tampilan, dan pengujian yang melakukan penyeretan tanpa jendela |
| `demo-dashboard` | Dasbor penjualan dengan angka yang diperbarui langsung | Bagan yang terikat ke Go, goroutine yang memasok properti, komponen dengan nilai terikat, dan elemen khusus yang menggambar dirinya sendiri |
| `demo-chat` | Obrolan yang menjawab berdasarkan panduan burung yang disertakan | Percakapan yang otomatis mengikuti seiring bertambah panjang, balasan yang muncul kata demi kata, formulir, dan gerakan |
| `demo-gallery` | Galeri gambar dengan favorit | Gambar, kisi virtual, panel detail, dialog ukuran penuh, dan navigasi papan ketik |
| `demo-settings` | Pengaturan dengan skin yang diperbarui langsung, mode terang dan gelap, serta warna aksen | Formulir dengan validasi, berkas tema tanpa kompilasi, `SetFamily` dan `SetAppearance`, serta penyimpanan ke disk |

Setiap contoh ditulis menggunakan API publik di `pkg/fluidui`, dalam bentuk berkas tampilan dengan kode Go di sampingnya, jadi salin bagian mana pun yang berguna.
