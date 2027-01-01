---
title: "Jendela Constructor"
description: "Peta jendela Constructor: bilah atas, empat tahap beserta panelnya, cara panel ditambatkan dan disembunyikan, serta semua pintasan papan ketik."
slug: "experimental/constructor/window"
sourcePath: "experimental/constructor/window.md"
---

Halaman ini adalah peta jendela Constructor yang dapat Anda buka kembali saat ingin mengetahui letak sesuatu. [Menggunakan editor](/experimental/constructor/visual-editor/) memandu Anda menjelajahinya dengan proyek yang terbuka.

@image{light="/assets/constructor/design-light.webp" dark="/assets/constructor/design-dark.webp" alt="Design: Library komponen di sebelah kiri, kanvas di tengah yang menampilkan tampilan beserta koneksinya, dan Inspector di sebelah kanan" expand}

## Bilah atas

Bilah atas merupakan bilah judul jendela, jadi seret bagian kosong mana pun untuk memindahkan jendela.

- **Menu.** Di Windows dan Linux, tombol di ujung kirinya membuka menu aplikasi: File, Edit, View, dan Help. Di macOS, menu tersebut berada di bilah menu sistem.
- **Tahap**, di tengah: Design, Code, Test, dan Deploy. Titik berwarna pada suatu tahap menunjukkan statusnya:
  - Design: ada perubahan yang belum disimpan.
  - Code: merah jika proyek gagal dikompilasi, kuning ambar jika kode belum disimpan.
  - Test: hijau selama aplikasi berjalan.
  - Deploy: kuning ambar selama proses build atau pemaketan berjalan.

  Tahap kelima, **Component**, tersedia saat sebuah komponen dibuka. Proyek yang hanya berupa `constructor.json`, tanpa Go, hanya memiliki Design.
- **Pemilih jendela**, di samping merek, saat proyek memiliki lebih dari satu jendela.
- **Di sebelah kanan**, dari kiri ke kanan:
  - **Run**, yang berubah menjadi **Stop** selama aplikasi berjalan.
  - **Debug**, saat tidak ada yang berjalan, kecuali pada Deploy.
  - **Mulai ulang dari awal**, saat aplikasi berjalan, kecuali pada Deploy, yang akan menghentikan lalu menjalankannya kembali dengan statusnya dikosongkan.
  - Pada Test, **Show app**, yang membawa jendela aplikasi yang sedang berjalan ke depan.
  - **Save all**, yang diredupkan jika tidak ada yang perlu disimpan.
  - **Appearance**: System, Light, atau Dark.
  - **More** (**⋯**): Project…, Settings…, Start screen…, Reset layout, tutorial, dan What's new.

Setiap tahap menampilkan petunjuk saat Anda membukanya, misalnya "Seret komponen ke jendela Anda · Klik dua kali teks untuk mengubahnya · Klik kanan untuk opsi lainnya" pada Design.

## Tahap dan panelnya

| Tahap | Panel | Kegunaan |
| --- | --- | --- |
| **Design** | Library, Canvas, Inspector | Menata tampilan. Seret dari Library, pilih di kanvas, lalu ubah di Inspector |
| **Code** | Files, Editor, Problems | Go. Panel debugger dan Console bergabung dengan Problems saat Anda melakukan debug |
| **Test** | Console, Timeline, State | Aplikasi yang sedang berjalan: keluarannya, tindakan yang telah dilakukannya, dan propertinya saat ini |
| **Deploy** | Deploy, Pipeline, Console; Targets menggantikan dua panel terakhir saat terbuka | Memberi nama, membangun, memaketkan, dan menandatangani aplikasi |
| **Component** | Library, Canvas, Component, Inspector | Satu komponen secara mandiri |

### Isi setiap panel

Berikut isi setiap panel:

- **Library**: komponen yang dapat diseret ke kanvas, dengan kotak pencarian dan **New component…**. Menu tarik-turunnya beralih ke **Layers**, yaitu struktur pohon halaman.
- **Canvas**: tampilan, dengan fitur urungkan, ulangi, zoom, dan **Preview**, yang memungkinkan Anda mencoba antarmuka sebagaimana nantinya berfungsi. **Connections** menggambarkan koneksi setiap kontrol ke Go. Klik kanan kontrol untuk Cut, Copy, Paste, Duplicate, Move earlier, Move later, Delete, dan **Make component…**.
- **Inspector**: **Properties**, **Style**, dan **Motion** milik kontrol yang dipilih; tab **Project** untuk tampilan visual dan tema; serta **History**.
- **Files**: file proyek. Klik dua kali sebuah file untuk membukanya di Editor. Menu tarik-turunnya beralih ke **Project**.
- **Editor**: file Go dalam tab, dengan pelengkapan kode dan pencarian.
- **Problems**: tabel berisi hal-hal yang gagal dikompilasi, beserta file dan nomor barisnya; tekan sebuah baris untuk membukanya.
- **Console**: keluaran dari Run, Build, dan Package, dengan **Clear** dan **Copy**. Peringatan yang tidak berbahaya dari GTK dan GLib dilipat dan disembunyikan di balik sebuah tombol.
- **Timeline** dan **State**: lihat [Pengujian dan debug](/experimental/constructor/test/).
- **Threads & Variables**, **Goroutines**, dan **Breakpoints**: panel milik debugger, juga dibahas dalam [Pengujian dan debug](/experimental/constructor/test/).
- **Deploy**, **Pipeline**, dan **Targets**: lihat [Membangun, memaketkan, dan menandatangani](/experimental/constructor/deploy/).

## Mengatur panel

Setiap tahap menyimpan tata letaknya sendiri, dan proyek dibuka pada tahap yang terakhir Anda tinggalkan.

- Seret tab untuk memindahkannya ke grup lain, atau ke tepi grup untuk membagi grup tersebut.
- Tombol **×** pada tab akan menutupnya. Tombol daftar tab milik grup, **Reopen a tab…**, mencantumkan tab yang terbuka dan membuka kembali tab yang telah ditutup.
- Menu grup dapat membuatnya mengambang, memaksimalkannya (Ctrl+Shift+Enter, ⌘⇧Enter di macOS), atau mengaturnya ke **Sembunyikan otomatis** agar grup dilipat menjadi bilah hingga Anda memerlukannya. Escape menyembunyikan kembali bilah yang ditampilkan dan keluar dari grup yang dimaksimalkan.
- **Reset layout**, di menu More, mengembalikan tahap saat ini ke tata letak awalnya.

## Tempat Constructor menyimpan berbagai hal

Constructor menyimpan hal-hal milik Anda, bukan milik suatu proyek, dalam folder tersendiri. Di dalamnya:

- `settings.json` menyimpan pengaturan Anda.
- `panels.json` menyimpan tata letak setiap tahap.
- `recent-projects.json` menyimpan daftar pada layar Start.
- `tour.json` menyimpan progres Anda dalam tutorial.
- `agent-token` menyimpan kunci yang digunakan agen pemrograman untuk mengakses Constructor dan hanya dapat dibaca oleh Anda.

### Lokasi folder

@tabs{sync-key="platform"}
[macOS]
`~/Library/Application Support/FluidUI/Constructor`

[Windows]
`%AppData%\FluidUI\Constructor`

[Linux]
`~/.config/FluidUI/Constructor`, atau di bawah `$XDG_CONFIG_HOME` jika Anda mengaturnya.

@end

### Menggunakan folder lain

Atur `WAILS_CONSTRUCTOR_STATE` ke folder pilihan Anda untuk menggunakannya sebagai gantinya, misalnya untuk mencoba sesuatu tanpa mengubah layar Mulai Anda.

## Pintasan papan ketik

@tabs{sync-key="platform"}
[macOS]
| Tombol | Fungsi |
| --- | --- |
| ⌘1, ⌘2, ⌘3, ⌘4 | Desain, Kode, Uji, Deploy. Saat Komponen terbuka, ⌘5 beralih ke Komponen |
| ⌘S | Simpan semua |
| ⌘O | Proyek… |
| ⌘, | Pengaturan… |
| ⌘Z, ⌘⇧Z | Urungkan, ulangi. Dalam bidang teks, gunakan fungsi milik bidang tersebut |
| ⌘C, ⌘X, ⌘V | Salin, potong, dan tempel komponen di kanvas atau Lapisan |
| ⌘D | Duplikasikan komponen yang dipilih |
| Delete | Hapus komponen yang dipilih |
| ⌥↑, ⌥↓ | Pindahkan komponen yang dipilih ke posisi lebih awal atau lebih akhir |
| Tombol panah | Pindahkan komponen mengikuti arah induknya: ke kiri dan kanan dalam baris, serta ke atas dan bawah dalam kolom |
| Tahan Space | Geser kanvas |
| ⌘0, ⌘⇧0 | Perbesar atau perkecil agar pas, ukuran sebenarnya |
| ⌘=, ⌘- | Perbesar, perkecil |
| ⌘F | Cari dalam file yang terbuka. ⌘G dan ⌘⇧G menuju kecocokan berikutnya dan sebelumnya |
| Control-Space | Minta pelengkapan di Editor |
| F5 | Mulai debug, atau lanjutkan saat dijeda |
| ⇧F5 | Hentikan debug |
| F6 | Jeda |
| F9 | Tambahkan titik henti pada baris kursor teks di Kode |
| F10, F11, ⇧F11 | Langkahi, masuki, keluar |
| ⌘⌃F | Layar penuh |
| Escape | Batalkan penyeretan, pengubahan ukuran, pengeditan, atau daftar pelengkapan |

[Windows]
| Tombol | Fungsi |
| --- | --- |
| Ctrl+1, Ctrl+2, Ctrl+3, Ctrl+4 | Desain, Kode, Uji, Deploy. Saat Komponen terbuka, Ctrl+5 beralih ke Komponen |
| Ctrl+S | Simpan semua |
| Ctrl+O | Proyek… |
| Ctrl+, | Pengaturan… |
| Ctrl+Z, Ctrl+Shift+Z atau Ctrl+Y | Urungkan, ulangi. Dalam bidang teks, gunakan fungsi milik bidang tersebut |
| Ctrl+C, Ctrl+X, Ctrl+V | Salin, potong, dan tempel komponen di kanvas atau Lapisan |
| Ctrl+D | Duplikasikan komponen yang dipilih |
| Delete atau Backspace | Hapus komponen yang dipilih |
| Alt+Up, Alt+Down | Pindahkan komponen yang dipilih ke posisi lebih awal atau lebih akhir |
| Tombol panah | Pindahkan komponen mengikuti arah induknya: ke kiri dan kanan dalam baris, serta ke atas dan bawah dalam kolom |
| Tahan Space | Geser kanvas |
| Ctrl+0, Ctrl+Shift+0 | Perbesar atau perkecil agar pas, ukuran sebenarnya |
| Ctrl+=, Ctrl+- | Perbesar, perkecil |
| Ctrl+F | Cari dalam file yang terbuka. Ctrl+G dan Ctrl+Shift+G menuju kecocokan berikutnya dan sebelumnya |
| Ctrl+Space | Minta pelengkapan di Editor |
| F5 | Mulai debug, atau lanjutkan saat dijeda |
| Shift+F5 | Hentikan debug |
| F6 | Jeda |
| F9 | Tambahkan titik henti pada baris kursor teks di Kode |
| F10, F11, Shift+F11 | Langkahi, masuki, keluar. F11 mengaktifkan layar penuh saat tidak dijeda |
| Ctrl+Q | Keluar |
| Escape | Batalkan penyeretan, pengubahan ukuran, pengeditan, atau daftar pelengkapan |

[Linux]
| Tombol | Fungsi |
| --- | --- |
| Ctrl+1, Ctrl+2, Ctrl+3, Ctrl+4 | Desain, Kode, Uji, Deploy. Saat Komponen terbuka, Ctrl+5 beralih ke Komponen |
| Ctrl+S | Simpan semua |
| Ctrl+O | Proyek… |
| Ctrl+, | Pengaturan… |
| Ctrl+Z, Ctrl+Shift+Z atau Ctrl+Y | Urungkan, ulangi. Dalam bidang teks, gunakan fungsi milik bidang tersebut |
| Ctrl+C, Ctrl+X, Ctrl+V | Salin, potong, dan tempel komponen di kanvas atau di Layers |
| Ctrl+D | Duplikasikan komponen yang dipilih |
| Delete atau Backspace | Hapus komponen yang dipilih |
| Alt+Up, Alt+Down | Pindahkan komponen yang dipilih ke posisi sebelumnya atau berikutnya |
| Tombol panah | Pindahkan komponen mengikuti arah induknya: ke kiri dan kanan dalam baris, ke atas dan bawah dalam kolom |
| Tahan Space | Geser kanvas |
| Ctrl+0, Ctrl+Shift+0 | Sesuaikan zoom agar pas, ukuran sebenarnya |
| Ctrl+=, Ctrl+- | Perbesar, perkecil |
| Ctrl+F | Cari dalam file yang terbuka. Ctrl+G dan Ctrl+Shift+G membuka kecocokan berikutnya dan sebelumnya |
| Ctrl+Space | Minta saran pelengkapan di Editor |
| F5 | Mulai proses debug, atau lanjutkan saat dijeda |
| Shift+F5 | Hentikan proses debug |
| F6 | Jeda |
| F9 | Tambahkan breakpoint pada baris tempat kursor berada, di Code |
| F10, F11, Shift+F11 | Langkahi, masuki, keluar. F11 mengaktifkan layar penuh saat tidak dijeda |
| Ctrl+Q | Keluar |
| Escape | Batalkan penyeretan, pengubahan ukuran, pengeditan, atau daftar pelengkapan |

@end

Berikutnya: [Uji dan debug](/experimental/constructor/test/).
