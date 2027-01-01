---
title: "Menggunakan editor"
description: "Design, Code, Test, dan Deploy: tahapan Constructor serta Timeline yang menunjukkan tindakan aplikasi yang sedang berjalan."
slug: "experimental/constructor/visual-editor"
sourcePath: "experimental/constructor/visual-editor.md"
---

Constructor memiliki empat tahapan di sepanjang bagian atas jendelanya. Setiap tahapan menampilkan panel untuk satu bagian pekerjaan. **Run** tersedia di semuanya, sedangkan **Debug** tersedia di semua tahapan kecuali Deploy.

@image{light="/assets/constructor/design-light.webp" dark="/assets/constructor/design-dark.webp" alt="Design: Library komponen di sebelah kiri, kanvas di tengah yang memuat tampilan beserta hal-hal yang terhubung dengannya, dan Inspector di sebelah kanan" expand}

**Design** adalah kanvas. Seret komponen dari Library di sebelah kiri ke jendela, pilih komponen untuk mengubahnya di Inspector di sebelah kanan, lalu aktifkan **Connections** untuk melihat hal-hal dalam kode Go Anda yang terhubung ke setiap kontrol.

@image{light="/assets/constructor/code-light.webp" dark="/assets/constructor/code-dark.webp" alt="Code: file proyek di sebelah kiri dan sebuah file Go yang terbuka di editor" expand}

**Code** adalah ruang kerja untuk Go: file proyek, editor bertab, dan panel Problems—tabel berisi hal-hal yang gagal dikompilasi; menekan suatu baris akan membuka baris kode terkait.

@image{light="/assets/constructor/test-light.webp" dark="/assets/constructor/test-dark.webp" alt="Test: Timeline aplikasi yang sedang berjalan, dengan klik Save yang dipilih serta tindakan, perubahan properti, dan kontrol yang dihasilkannya" expand}

**Test** memuat Console dan Timeline aplikasi yang sedang berjalan: setiap klik, tindakan, dan perubahan properti pada sumbu waktu; untuk item yang Anda pilih, ditampilkan detail item tersebut, lokasi kodenya, serta hubungan sebab akibatnya. Penjelasannya tersedia di [Debug with the Timeline](#men-debug-dengan-timeline).

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Deploy: identitas aplikasi dan hasil yang dibuat oleh Package di sebelah kiri, dengan Build dan Package di bagian bawah; di sebelah kanan terdapat Pipeline, mulai dari tampilan, proses kompilasi, hingga setiap paket Linux" expand}

**Deploy** memuat nama, pengenal, versi, dan ikon aplikasi, hasil yang dibuat oleh Package, serta **Build** dan **Package** di bagian bawah panel tersebut. Pipeline mengikuti setiap langkah saat dijalankan.

## Mengubah tampilan

Constructor masih terbuka pada tampilan Anda. Jika Anda telah menutupnya, jalankan perintah berikut di folder proyek:

```sh
wails3 constructor
```

Seret Divider dari Library ke dalam jendela, ubah sesuatu di Inspector, lalu tekan **Save all**. Aplikasi yang sedang berjalan akan mengikuti perubahan tersebut. Constructor menulis file dalam urutannya sendiri yang rapi sehingga hasilnya akan terlihat berbeda dari yang Anda ketik, dan juga mengambil perubahan yang dibuat oleh alat lain selama Constructor terbuka. Jika Anda menutupnya ketika ada pekerjaan yang belum disimpan, Constructor akan meminta konfirmasi terlebih dahulu. Jika file berubah dari luar, Save all memungkinkan Anda memilih versi yang akan dipertahankan.

@image{light="/assets/constructor/inspector-style-light.webp" dark="/assets/constructor/inspector-style-dark.webp" alt="Tombol Save yang dipilih pada kanvas dan tab Style-nya di Inspector: isian, ukuran, padding, jarak, dan batas" expand}

### Saat perubahan disimpan

Perubahan yang Anda buat pada kanvas tetap berada di sana hingga Anda menekan Save all: binding atau perubahan tampilan mengubah desain, lalu file dan aplikasi yang sedang berjalan akan mengikuti saat Anda menekannya. Run dan Build menyimpan terlebih dahulu. Pengecualiannya adalah penambahan properti atau tindakan baru dari menu kontrol karena tindakan itu menulis kode Go sehingga tampilan juga langsung disimpan.

### Mengedit kode Go di balik kontrol

Untuk mengerjakan kode Go itu sendiri, klik kanan kontrol atau halaman, lalu pilih **Edit code** untuk suatu tindakan atau **Edit file** untuk seluruh file. File akan terbuka di ruang kerja **Code**. Save all membangun ulang aplikasi yang sedang berjalan dan mengompilasi seluruh proyek, termasuk `main.go`, sehingga perubahan yang merusak bagian lain akan dilaporkan. File yang tidak dapat diurai tetap disimpan sehingga Anda dapat menyelesaikan perbaikannya nanti. Teks yang belum disimpan akan memunculkan satu peringatan: pilih Save all atau tekan lagi tombol yang sebelumnya Anda tekan untuk membuangnya. Saat menyimpan, blok impor dipertahankan seperti yang Anda ketik, kecuali jika suatu impor harus ditambahkan atau dihapus.

### Menghubungkan kontrol tanpa JSON

Pilih tombol Save lalu buka Properties di Inspector. **Events** menunjukkan bahwa `click` menjalankan `preferences.save`, sedangkan **Bindings** menghubungkan properti ke state Go sehingga Anda dapat menghubungkan antarmuka tanpa menyentuh JSON.

## Men-debug dengan Timeline

Run merekam tindakan aplikasi, dan Console melaporkannya. Buka tab **Timeline** di sebelahnya, gunakan aplikasi, lalu setiap klik, tindakan, dan perubahan properti akan muncul pada sumbu waktu dalam baris Events, Actions, dan Properties. Baris Run menandai saat aplikasi dimulai, dan pembangunan ulang menambahkan proses kedua setelah proses pertama. Kedua tab tersebut berada di ruang kerja **Test**.

### Membaca Timeline

Gulir untuk memperbesar atau memperkecil, seret untuk menggeser, lalu tekan **Fit** untuk melihat semuanya. Tindakan ditampilkan sebagai bilah sepanjang durasi pelaksanaannya, berwarna merah jika gagal, sedangkan tindakan yang masih berjalan ditampilkan sebagai garis luar. Klik suatu rekaman, seret sepanjang penggaris untuk menelusuri waktu, atau gunakan tombol panah, Home, dan End. **Pause** menahan rekaman baru hingga Anda melanjutkan. Filter berdasarkan jenis atau nama kontrol, tindakan, atau properti.

### Memeriksa rekaman

Rekaman yang dipilih menampilkan data yang dikirim, data yang diterima kembali, durasinya, kesalahan jika ada, serta file dan baris suatu tindakan. **Show on canvas** memilih kontrol, sedangkan **Open code** membuka metode tindakan tersebut. Di sebelahnya terdapat grafik yang menunjukkan hal yang menyebabkan rekaman tersebut dan hal yang disebabkannya. Klik simpul untuk memilih rekaman itu. Garis utuh menunjukkan penyebab yang diketahui toolkit, sedangkan **certain** menandai kontrol yang menulis properti melalui binding dua arah. Garis putus-putus bertanda **during** hanya berarti bahwa suatu properti berubah saat tindakan tersebut berjalan. Go tidak dapat menunjukkan goroutine mana yang mengubahnya sehingga hal itu mungkin hanya kebetulan, sedangkan garis titik-titik bertanda **also** menunjukkan hal lain yang juga sedang berjalan. Perubahan **background** tidak memiliki garis karena tidak ada tindakan yang sedang berjalan.

### Nilai pada suatu rekaman

**State** mencantumkan nilai properti pada rekaman yang dipilih sehingga penelusuran waktu menunjukkan perubahan nilai tersebut. Nilai itu berasal dari rekaman. Suatu properti mulai dicantumkan setelah berubah, dan nilai sebelumnya diperoleh dari perubahan pertamanya. Nilai yang lebih panjang dari 1 KiB akan dipotong, dan hanya 10,000 rekaman terbaru yang disimpan.

### Menyimpan dan membuka trace

**Save trace…** menulis isi panel ke sebuah file, sedangkan **Open trace…** menampilkan file semacam itu tanpa menjalankan apa pun sehingga orang yang menguji aplikasi Anda dapat mengirimkannya kepada Anda. Trace yang disimpan berisi data nyata aplikasi. Kolom kata sandi dan segala sesuatu yang terikat dengannya tidak pernah direkam dan ditampilkan sebagai disamarkan. Build produksi tidak dapat merekam, dan Timeline hanya mengikuti proses yang dimulai oleh Run.

### Hal yang tidak dilakukan Timeline

Timeline tidak menjalankan ulang apa pun. Untuk benar-benar kembali ke masa lalu, setiap tindakan harus berupa fungsi murni dari input yang direkam, atau dunia luar yang disentuhnya juga harus direkam. Saat ini, hanya `fluidui.With` argumen dan kesalahan yang dikembalikan yang direkam, lalu dipotong pada 1 KiB. Hal itu juga memerlukan pemulihan pohon widget pada suatu rekaman serta rekaman yang lengkap, bukan hanya 10,000 rekaman terbaru.

Agen memperoleh rekaman yang sama dari alat `view_trace`. Lihat `AGENTS.md` milik proyek.

## Pembangunan ulang pada Timeline

Menyimpan kode Go akan membangun ulang dan memulai ulang aplikasi, lalu build yang sedang berjalan menyerahkan state-nya kepada build penggantinya.
[Keep state across a rebuild](/experimental/fluidui/rebuild-state/) menjelaskan state yang dipulihkan.
Setiap pembangunan ulang menempatkan rekaman **rebuild** pada lajur Run. Setiap nilai yang tidak dapat dipulihkan juga mendapatkan rekaman beserta alasannya. **Restart fresh**, di sebelah Stop, memulai kembali aplikasi tanpa mempertahankan apa pun.

## Panel State

Panel **State**, di sebelah Console dan Timeline, mencantumkan properti bernama milik aplikasi yang sedang berjalan beserta tipe Go dan nilai masing-masing. Untuk mengubah properti saat aplikasi berjalan, ketik nilai baru lalu tekan Enter atau **Set**. Nilai ditulis sebagai JSON: `"Ada"` beserta tanda kutipnya untuk string, `5` untuk angka, dan `true` untuk bool. Aplikasi menerimanya seolah-olah suatu kontrol telah mengubahnya sehingga semua yang terikat dengannya ikut berubah. Pada Timeline, penyebab perubahan tersebut adalah rekaman **set from outside** pada lajur Events.

### Nilai yang ditolak dan rahasia

Nilai dengan tipe yang salah akan ditolak, dengan alasannya ditampilkan di bawah baris tersebut. Nilai rahasia ditampilkan sebagai rahasia dan tidak dapat diubah.

### Nilai pada breakpoint

Pada breakpoint, aplikasi tidak dapat merespons, sehingga panel menampilkan nilai dari sebelum aplikasi berhenti, dan pengeditan akan menunggu hingga Anda melanjutkan eksekusi atau menjalankan satu langkah, dengan status tertunda. Menyimpan kode Go saat aplikasi berhenti akan terlebih dahulu membiarkannya berjalan dengan breakpoint dinonaktifkan agar aplikasi dapat menyerahkan statusnya. Breakpoint akan dipulihkan pada aplikasi yang telah dibangun ulang.

Berikutnya: [Lihat file](/experimental/constructor/views/).
