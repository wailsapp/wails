---
title: "Constructor"
description: "Tata tampilan secara visual dengan Constructor, hubungkan ke Go, lalu build dan paketkan aplikasi menggunakan toolkit FluidUI."
slug: "experimental/constructor"
sourcePath: "experimental/constructor/index.md"
---

@note{type="caution" title="Eksperimental"}
Constructor adalah eksperimen yang harus diaktifkan secara khusus. [Aktifkan](/experimental/fluidui/#turn-it-on) terlebih dahulu, dan bersiaplah menghadapi perubahan format file antar-rilis.

@end

Constructor adalah editor visual untuk view: layar yang dideskripsikan dalam file JSON biasa dan dibuat dari
widget yang sama seperti aplikasi [FluidUI](/experimental/fluidui/) yang ditulis dalam Go.
Constructor berjalan di macOS, Windows, dan Linux karena menggunakan Go, gopls, serta debugger di
komputer Anda. Aplikasi yang dibuatnya juga dapat berjalan di [ponsel dan tablet](/experimental/fluidui/mobile/).

Sebelum memulai, ikuti petunjuk [Aktifkan](/experimental/fluidui/#turn-it-on) di halaman FluidUI. Halaman ini mengasumsikan proyek `hello` dari [Buat aplikasi](/experimental/fluidui/#create-an-application) tersedia di samping Anda; [perintah](/experimental/constructor/commands/) dan [hasil yang diharapkan](/experimental/fluidui/what-to-expect/) di halaman tersebut juga berlaku di sini.

## Buka Constructor

Constructor adalah editor visual untuk tampilan, yaitu file JSON yang dijelaskan dalam [File tampilan](/experimental/constructor/views/). Ini merupakan cara cepat untuk menata layar dengan toolkit dan widget yang sama seperti dalam kode Go Anda. Constructor tidak mengedit UI yang dibuat dengan Go, jadi tidak ada yang dapat dibuka dalam `hello`, dan Constructor akan memberi tahu Anda tentang hal itu.

### Yang diperlukan untuk mengompilasi

Constructor adalah aplikasi Wails yang dikompilasi di komputer Anda saat pertama kali dijalankan. Jika ada komponen yang diperlukan tetapi belum tersedia, Constructor akan memberi tahu Anda.

@tabs{sync-key="platform"}
[macOS]
Memerlukan Xcode Command Line Tools:

```sh
xcode-select --install
```

[Windows]
Tidak memerlukan komponen lain maupun compiler.

[Linux]
Tidak memerlukan compiler dan hanya memerlukan GTK 4, bukan WebKitGTK.

@end

### Jalankan Constructor

Keluar dari `hello` lalu jalankan Constructor:

```sh
cd ..
wails3 constructor
```

Jika `wails3` justru mencetak daftar perintahnya, versi lama `wails3` berada lebih dahulu dalam `PATH` Anda. `wails3 version` menunjukkan versi yang dijalankan, sedangkan `which -a wails3` (`where.exe wails3` di PowerShell) mencantumkan semua salinannya.

### Layar Mulai

Pada penggunaan pertama, Constructor dikompilasi terlebih dahulu, yang memerlukan waktu sekitar satu menit. Setelah itu, layar Mulai terbuka. Pada penggunaan pertama, layar ini menampilkan tutorial dan, di bawahnya, templat yang masing-masing ditampilkan sebagai gambar jendelanya. Setelah Anda memiliki proyek, proyek akan ditampilkan lebih dahulu, dengan templat di sebelahnya.

@image{light="/assets/constructor/start-light.webp" dark="/assets/constructor/start-dark.webp" alt="Layar Mulai saat pertama kali digunakan: sambutan, enam tutorial, dan templat dalam bentuk gambar jendelanya" expand}

Templat tersedia dalam tiga tab: **Pemula** sebagai titik awal, **Tata letak**, dan **Contoh**.

@image{light="/assets/constructor/start-examples-light.webp" dark="/assets/constructor/start-examples-dark.webp" alt="Layar Mulai dengan tab Contoh terbuka, menampilkan gambar jendela setiap contoh" expand}

### Buat proyek

Pilih **Pengaturan**, beri nama proyek `prefs`, lalu tekan **Buat proyek**. Sebelum mengonfirmasi, Anda dapat melihat path yang akan digunakan dan memilih tampilan; dialog menampilkan gambar templat dengan tampilan pilihan Anda. Proyek dibuat beserta repositori Git dan commit pertama, lalu langsung dibuka di Constructor.

@image{light="/assets/constructor/new-project-light.webp" dark="/assets/constructor/new-project-dark.webp" alt="Dialog Proyek baru: gambar templat dengan tampilan yang dipilih, di samping nama, folder tujuan, templat dan tampilan, serta repositori Git" expand}

### Jalankan aplikasi

Anda tidak memerlukan terminal untuk menjalankannya. Tekan **Jalankan** pada bilah alat Constructor.

Jendela bernama Preferences terbuka di belakang Constructor, sehingga Anda tetap berada di tempat Anda bekerja.
Beralihlah ke **Test** lalu tekan **Show app** untuk membawanya ke depan. Build pertama memerlukan waktu sedikit lebih lama. Biarkan aplikasi
tetap berjalan selama sisa tutorial ini. Jika kode Anda tidak dapat dikompilasi, galat akan muncul di
Console beserta tombol yang membuka berkas pada baris tersebut di ruang kerja Code milik Constructor,
aplikasi tetap terbuka, dan build ulang dilakukan setelah Anda memperbaikinya. Menutup jendela akan mengakhiri proses yang sedang berjalan.

### Posisi dan ukuran jendela

Setiap kali Anda menggunakan Jalankan setelah penggunaan pertama, maupun `wails3 dev` di terminal, jendela dikembalikan ke posisi terakhir dengan ukuran tersebut. Build ulang melakukan hal yang sama, dan jendela hanya mengambil fokus jika sebelumnya memang memiliki fokus. Saat `wails3 dev` pertama kali dijalankan di terminal, jendelanya terbuka di depan seperti aplikasi lainnya. Ubah **Lebar** atau **Tinggi** jendela di tab Proyek; setelah aplikasi memiliki ukuran tersebut, ukuran itu akan diprioritaskan. Status tersimpan hanya mempertahankan perubahan ukuran yang Anda lakukan dengan menyeret jendela.

### Yang dapat dilakukan Constructor

Berikut yang dapat dilakukan Constructor untuk Anda:

| Di Constructor | Fungsinya |
| --- | --- |
| **Jalankan** dan **Hentikan** | Simpan semuanya, lalu jalankan aplikasi dengan pemuatan ulang langsung, atau hentikan aplikasi. Sama seperti `wails3 dev`. Build ulang mempertahankan apa yang disimpan aplikasi. Lihat [Pertahankan status saat build ulang](/experimental/fluidui/rebuild-state/) |
| **Mulai ulang dari awal** | Saat aplikasi berjalan, hentikan lalu jalankan kembali tanpa mempertahankan apa pun |
| **Build** | Buat aplikasi di `bin/`. Sama seperti `wails3 build` |
| **Paketkan** | Buat hasil yang akan Anda berikan kepada orang lain, lalu cantumkan masing-masing dengan **Buka** dan **Tampilkan**. Sama seperti `wails3 package` |
| **Tampilkan aplikasi** | Saat aplikasi berjalan, bawa jendelanya ke depan. Jika Windows menolaknya, status akan menyatakannya dan tombol bilah tugas akan berkedip |
| **Kode** | Ruang kerja untuk Go: editor dan daftar yang memberikan akses ke setiap file Go dalam proyek, termasuk `main.go` |
| **Konsol** | Output aplikasi yang sedang berjalan, log, dan galat kompilasinya. **Buka aplikasi hasil build** menjalankan hasil yang dibuat oleh Build atau Paketkan, sedangkan **Tampilkan** memilihnya di pengelola file |
| **Linimasa** | Apa yang dilakukan aplikasi yang sedang berjalan dan alasannya: peristiwa, tindakan, dan perubahan properti pada sumbu waktu. Lihat [Debug dengan Linimasa](/experimental/constructor/visual-editor/#debug-with-the-timeline) |
| **Status** | Properti bernama milik aplikasi yang sedang berjalan beserta nilainya. Ketik nilai baru lalu tekan Enter untuk mengubah properti saat aplikasi berjalan. Lihat [Panel Status](/experimental/constructor/visual-editor/#the-state-panel) |
| **Pratinjau** | Coba antarmuka di kanvas alih-alih mengeditnya. Kode Go Anda hanya berjalan setelah Anda menekan **Jalankan** |
| **Deploy** | Nama, versi, pengenal, dan ikon aplikasi; hasil yang dibuat oleh Paketkan; serta **Pipeline** yang mengikuti Build dan Paketkan langkah demi langkah. Klik langkah yang selesai untuk menampilkan hasilnya, atau langkah yang gagal untuk melihat Konsol. Gunakan gestur cubit atau Ctrl-gulir untuk memperbesar atau memperkecil tampilannya |
| Tab **Proyek** di Inspektur | Tampilan, judul dan ukuran jendela, serta tampilan, komponen, dan tema baru. Jika tema proyek dipilih sebagai tampilan, warna utama, latar belakang, dan radius sudutnya dapat diedit di sini, ditulis ke file tema, dan ditampilkan di kanvas saat Anda mengubahnya |
| Klik kanan komponen proyek di Pustaka | **Edit**, **Clone…**, atau **Delete…** komponen tersebut. Delete terlebih dahulu menjelaskan tindakan yang akan dilakukan, dan Undo di Design mengembalikan komponen. Tombol info pada suatu baris menampilkan pratinjaunya, beserta opsi Edit dan Delete |
| Klik kanan kontrol, baik di kanvas maupun di Layers | Hubungkan tanpa menyentuh JSON: **On click…** memilih atau membuat aksi, sedangkan **Bind text…** memilih atau membuat properti. Menu yang sama menyediakan **Edit code**, **Go to definition**, dan **Make component…**. Opsi terakhir menempatkan komponen baru sebagai pengganti kontrol tersebut, menggunakan teksnya sebagai properti, sementara event dan binding-nya tetap terhubung. Undo mengembalikan kontrol, sedangkan komponen tetap berada di Library |
| **Edit code** | Buka kode Go milik suatu aksi di ruang kerja **Code**. Kode disimpan ke `views/`, dan Anda diberi tahu apakah kode tersebut berhasil dikompilasi |

Gunakan Run atau `wails3 dev`, bukan keduanya, karena sebuah proyek hanya dapat dijalankan satu kali. Jika `wails3 dev` sudah menjalankannya, Run akan memberi tahu Anda dan menawarkan untuk menghentikannya, sedangkan `wails3 dev` kedua tidak akan dapat dimulai. Menutup Constructor akan menghentikan proses yang dimulainya setelah meminta konfirmasi.

### Melakukan hal yang sama dari terminal

Semua yang dapat dilakukan Constructor juga dapat dilakukan melalui baris perintah. Di balik layar, layar Start menjalankan:

```sh
wails3 init -n prefs -d . -t fluid-views -mod prefs -productname prefs --look borealis
```

Gunakan sendiri perintah tersebut jika Anda lebih menyukainya, atau gunakan dalam skrip. `wails3 init -l` mencantumkan template: `fluid-views` adalah Settings, `views-blank` adalah satu halaman dengan satu properti Go dan satu aksi, sedangkan `fluid-starter` adalah Blank Go. Dalam folder yang berisi proyek, `wails3 constructor` membukanya, seperti halnya `wails3 edit`. Sebagai gantinya, tambahkan `--start` untuk membuka layar Start, lalu berikan path agar New Project dimulai di sana.

### Proyek contoh

Tab **Examples** pada layar Start berisi enam aplikasi kecil yang sudah selesai, masing-masing dilengkapi data contoh dan README yang menjelaskan bagian yang perlu diperhatikan. Di terminal, semuanya merupakan template seperti template lainnya:

| Template | Deskripsi | Yang ditunjukkan |
| --- | --- | --- |
| `demo-notes` | Catatan dengan pencarian, editor, dan Save | Daftar, teks, komponen khusus, penyimpanan ke disk |
| `demo-tasks` | Papan tugas tiga kolom | Seret dan lepas, pengurutan ulang, dialog berisi formulir, Go di dalam view |
| `demo-dashboard` | Dasbor penjualan dengan angka yang diperbarui secara langsung | Bagan yang terikat ke Go, goroutine yang memasok data ke properti, elemen khusus |
| `demo-chat` | Chat yang menjawab berdasarkan panduan burung yang disertakan | Percakapan yang terus mengikuti pertambahan konten, streaming teks, gerakan |
| `demo-gallery` | Galeri gambar dengan favorit | Gambar, grid virtual, panel detail, dialog ukuran penuh |
| `demo-settings` | Pengaturan dengan skin yang diperbarui secara langsung, mode terang dan gelap, serta warna aksen | Formulir tervalidasi, file tema, penyimpanan ke disk |

### Blank Go dan tata letak

**Blank Go**, di bawah **Starters**, adalah proyek dari [Create an application](/experimental/fluidui/#create-an-application). Constructor membuatnya, lalu tetap berada di layar Start dan memberi tahu Anda langkah berikutnya karena proyek tersebut tidak memiliki view untuk digambar.

Tab **Layouts** berisi enam proyek tambahan yang ditulis dalam Go. Masing-masing menyediakan tata letak siap pakai untuk bentuk aplikasi yang umum: sidebar transparan, aplikasi tray, navbar di atas sidebar, daftar di samping detailnya, penyiapan langkah demi langkah, dan peluncur perintah. Pilih salah satu, lalu Constructor akan membuatnya dengan cara yang sama seperti saat membuat Blank Go. [Start from a layout](/experimental/fluidui/#start-from-a-layout) menjelaskan setiap tata letak tersebut.

## Yang baru

Saat pertama kali menjalankan Constructor setelah pembaruan, jendela **What's new in FluidUI** mencantumkan perubahan yang ada. Jendela ini ditampilkan sekali untuk setiap kumpulan catatan. Untuk membacanya lagi, pilih **Help**, lalu **What's New in FluidUI**.

## Berikutnya

1. [Menggunakan editor](/experimental/constructor/visual-editor/): empat tahap, mengubah view saat aplikasi berjalan, dan Timeline.
2. [Jendela Constructor](/experimental/constructor/window/): setiap panel, tempat berbagai hal disimpan, dan pintasan papan ketik.
3. [File view](/experimental/constructor/views/): pengertian view dan cara mengeditnya secara manual.
4. [Menghubungkan view ke Go](/experimental/constructor/go/): properti, aksi, formulir, daftar dan data, serta memadukan Go dengan view.
5. [Aplikasi catatan dari file data](/experimental/constructor/notes-app/).
6. [Komponen dan tema](/experimental/constructor/components-themes/) buatan Anda sendiri.
7. [Bekerja dengan agen AI](/experimental/constructor/agents/).
8. [Menguji dan men-debug](/experimental/constructor/test/): Run, Console, breakpoint, dan eksekusi langkah demi langkah.
9. [Membangun, mengemas, dan menandatangani](/experimental/constructor/deploy/): identitas aplikasi, paket untuk setiap sistem, penandatanganan, dan Pipeline.
10. [Latar belakang, impor shadcn, gerakan, jendela, dan build](/experimental/constructor/more/): latar belakang, shadcn/ui, gerakan, lebih banyak jendela, dan proses build.
11. [Pengaturan, tutorial, dan layar Start](/experimental/constructor/settings/).

## Beri tahu kami apa yang Anda temukan

Constructor merupakan eksperimen, jadi kami ingin mengetahui pengalaman Anda. Kirim postingan di [kategori Experiments pada GitHub Discussions](https://github.com/wailsapp/wails/discussions/categories/experiments). Jelaskan apa yang Anda coba, apa yang terjadi, dan platform yang Anda gunakan. Tangkapan layar akan membantu. Kami terutama ingin mengetahui bagian panduan ini yang tidak lagi berfungsi serta apa yang coba Anda buat tetapi tidak berhasil.
