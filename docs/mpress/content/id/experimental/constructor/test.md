---
title: "Menguji dan men-debug"
description: "Jalankan aplikasi Anda dari Constructor, baca Konsolnya, pantau statusnya, dan debug kode Go-nya dengan breakpoint, eksekusi langkah demi langkah, dan nilai dalam kode."
slug: "experimental/constructor/test"
sourcePath: "experimental/constructor/test.md"
---

Tahap **Uji** adalah tempat aplikasi Anda berjalan. Tekan **Jalankan** pada tahap mana pun, lalu Constructor akan menyimpan semua perubahan yang belum disimpan, membangun aplikasi, dan membukanya di jendela tersendiri. Selama aplikasi berjalan, setiap penyimpanan akan membangunnya ulang.

@image{light="/assets/constructor/test-light.webp" dark="/assets/constructor/test-dark.webp" alt="Uji: Linimasa aplikasi yang sedang berjalan, dengan klik Simpan dipilih beserta tindakan, perubahan properti, dan kontrol yang dihasilkannya" expand}

## Menjalankan

Jalankan adalah `wails3 dev`, di folder proyek. **Konsol** menampilkan outputnya, sedangkan judulnya menunjukkan status proses: "Memulai…", "Berjalan", atau alasan proses berhenti.

- **Hentikan** menggantikan Jalankan selama aplikasi berjalan.
- **Mulai ulang dari awal** menghentikan aplikasi dan memulainya lagi setelah mengosongkan statusnya.
- **Tampilkan aplikasi** pada Uji membawa jendelanya ke depan. Di Windows, sistem mungkin tetap mempertahankannya di belakang dan sebagai gantinya mengedipkan tombolnya di bilah tugas.
- Hanya satu perintah yang berjalan pada satu waktu. Jalankan diredupkan saat Bangun atau Paket berjalan. Jika Anda menekan Bangun atau Paket saat aplikasi berjalan, Anda akan ditawari untuk menghentikannya terlebih dahulu.
- Jika `wails3 dev` sudah menjalankan proyek di terminal, Konsol akan memberitahukannya dan menyediakan **Hentikan lalu jalankan**.

Jika perubahan Anda tidak dapat dikompilasi, aplikasi tetap menjalankan build terakhir yang berhasil. Konsol menampilkan "Menjalankan build terakhir yang berhasil dikompilasi", dengan **Buka file** untuk menuju ke sumber masalah, sedangkan **Masalah** pada Kode mencantumkan setiap baris yang bermasalah.

Jika aplikasi tidak menemukan GPU, seperti di mesin virtual, aplikasi akan berhenti dan Konsol menawarkan **Gunakan rendering perangkat lunak**.

## Melihat apa yang dilakukan aplikasi

Jalankan juga merekam aktivitas aplikasi. **Linimasa** di samping Konsol menampilkan setiap klik, tindakan, dan perubahan properti pada sumbu waktu. Untuk item yang Anda pilih, Linimasa juga menunjukkan apa yang memicunya dan lokasi kodenya. Panel **Status** mencantumkan properti bernama milik aplikasi, dan Anda dapat mengubah salah satunya saat aplikasi berjalan. Keduanya dijelaskan dalam [Men-debug dengan Linimasa](/experimental/constructor/visual-editor/#debug-with-the-timeline) dan [Panel Status](/experimental/constructor/visual-editor/#the-state-panel).

Rekaman tetap berada di komputer Anda, dan build produksi tidak dapat merekam.

## Men-debug kode Go

**Debug** menjalankan aplikasi di bawah [Delve](https://github.com/go-delve/delve), debugger Go, dengan build tanpa optimasi agar setiap variabel dapat dibaca. Saat pertama kali digunakan, jika Delve belum tersedia, Konsol menawarkan **Instal Delve**, yang menjalankan `go install github.com/go-delve/delve/cmd/dlv@latest`.

Untuk menghentikan eksekusi di lokasi tertentu, buka file di **Kode** lalu klik nomor baris, atau letakkan kursor teks pada baris tersebut dan tekan F9. Kemudian tekan **Debug** atau F5, lalu gunakan aplikasi hingga eksekusi mencapai baris itu. Constructor beralih ke Kode dengan baris tersebut ditandai, dan tiga panel terbuka di bawah editor:

- **Thread & Variabel**: goroutine yang berhenti, tumpukan pemanggilannya, serta variabel lokal dan argumennya. Ketik ekspresi di kotak untuk mengevaluasinya, atau tekan Enter untuk memantaunya.
- **Goroutine**: setiap goroutine, dikelompokkan berdasarkan lokasinya. **Tampilkan goroutine milik runtime** menambahkan goroutine milik Go sendiri.
- **Breakpoint**: setiap breakpoint, dengan kotak untuk menonaktifkannya dan **×** untuk menghapusnya. Pilih breakpoint untuk menjadikannya bersyarat ("Hentikan hanya jika kondisi ini benar, misalnya count > 3"), menghentikan eksekusi hanya setelah dilewati sebanyak jumlah tertentu, atau mencatat pesan lalu melanjutkan eksekusi.

Saat eksekusi dijeda, nilai muncul di samping kode, dan mengarahkan penunjuk ke suatu nama akan menampilkan nilainya. **Pengaturan** dapat menonaktifkan salah satu atau keduanya.

| Tombol | Fungsinya |
| --- | --- |
| F5 | Mulai debug, atau lanjutkan saat dijeda |
| Shift+F5 | Hentikan |
| F6 | Jeda |
| F9 | Pasang breakpoint pada baris tempat kursor teks berada |
| F10 | Langkahi |
| F11 | Masuk ke dalam |
| Shift+F11 | Keluar dari |

**Jeda saat panic**, yang tersedia di bilah alat debugger dan Pengaturan, menghentikan eksekusi saat terjadi panic sebelum aplikasi terhenti sehingga Anda dapat melihat penyebabnya.

Jika Anda menyimpan saat eksekusi dijeda, aplikasi harus melanjutkan eksekusi agar statusnya dapat dipertahankan. Karena itu, breakpoint dinonaktifkan hingga aplikasi yang dibangun ulang dimulai.

## Mencoba ukuran

Ukuran jendela aplikasi diatur di Design. Buka tab **Project** di Inspector, lalu pilih **Viewport preset**, mulai dari "Compact desktop · 800 × 600" hingga "Phone · 390 × 844" dan "Tablet · 820 × 1180", atau masukkan lebar dan tinggi. **Rotate orientation** akan menukar keduanya.
Ukuran jendela dinyatakan dalam piksel logis.

Berikutnya: [Bangun, paketkan, dan tanda tangani](/experimental/constructor/deploy/).
