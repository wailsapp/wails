---
title: "Galeri komponen"
description: "Buat proyek dengan galeri langsung komponen FluidUI, termasuk tombol, bagan, peta, dan penampil PDF, lalu salin kode Go untuk komponen mana pun."
slug: "experimental/fluidui/components"
sourcePath: "experimental/fluidui/components.md"
---

Satu templat menampilkan banyak komponen yang semuanya berfungsi. Buat proyek dari templat tersebut:

```sh
wails3 init -n components -t fluid-components
cd components
wails3 dev
```

## Jelajahi galeri

@carousel{label="Galeri komponen"}
@image{light="/assets/fluidui/components-light.webp" dark="/assets/fluidui/components-dark.webp" alt="Galeri komponen: bilah samping berisi bagian-bagian dengan kotak pencarian di atasnya, serta dasbor yang berisi petak statistik, bagan, kalender, dan tabel tugas" expand}

**Dasbor.** Bilah samping mencantumkan setiap bagian. Ketik di **Cari komponen** untuk mempersempit daftar, lalu pilih bagian untuk membukanya.
---
@image{light="/assets/fluidui/components-buttons-light.webp" dark="/assets/fluidui/components-buttons-dark.webp" alt="Tombol dalam empat varian, tombol tahan untuk mengonfirmasi, grup avatar, perbandingan gambar dengan pemisah, input, input tag, pemilih tanggal dan waktu, penggeser, serta kenop putar" expand}

**Kontrol.** Tombol, tombol yang hanya mengonfirmasi saat ditahan, avatar, perbandingan gambar, input, tag, tanggal dan waktu, penggeser, serta kenop putar.
---
@image{light="/assets/fluidui/components-charts-light.webp" dark="/assets/fluidui/components-charts-dark.webp" alt="Bagan batang aktivitas mingguan menurut wilayah, bagan donat dengan total, dan peta pohon penyimpanan ruang kerja" expand}

**Bagan.** Batang, donat, dan peta pohon, dengan fitur arahkan penunjuk, pemilihan, dan legenda.
---
@image{light="/assets/fluidui/components-data-grid-light.webp" dark="/assets/fluidui/components-data-grid-dark.webp" alt="Grid data berisi 800 file dengan kolom yang dapat diubah ukurannya dan paginasi, grid piksel yang menggambar bentuk hati, serta editor teks kaya beserta bilah alatnya" expand}

**Grid data dan teks kaya.** Pengurutan, pengubahan ukuran, penyusunan ulang, dan paginasi, grid piksel, serta teks kaya yang dapat Anda edit.
---
@image{light="/assets/fluidui/components-graph-light.webp" dark="/assets/fluidui/components-graph-dark.webp" alt="Graf relasi, pembuat alur kerja dengan simpul yang saling terhubung dan peta mini, grid virtual berisi kartu, serta grid yang dapat diedit" expand}

**Graf dan grid.** Graf relasi, pembuat alur kerja, grid virtual berisi 1,200 kartu, serta grid dengan sel yang dapat Anda edit.
---
@image{light="/assets/fluidui/components-inspectors-light.webp" dark="/assets/fluidui/components-inspectors-dark.webp" alt="Inspektur dengan kotak pencarian, bilah jalur, kerangka, daftar properti, dan model kotak, di atas ruang kerja yang dapat ditambatkan" expand}

**Inspektur dan penambatan.** Pencarian, kerangka, daftar properti, dan model kotak, lalu panel yang dapat Anda pisahkan dengan menyeretnya dan pasang kembali.
---
@image{light="/assets/fluidui/components-terminal-light.webp" dark="/assets/fluidui/components-terminal-dark.webp" alt="Terminal dengan warna ANSI, tombol ikon dan sakelar, peluncur dialog, notifikasi dalam tiga nuansa, progres, serta tumpukan kartu" expand}

**Terminal dan umpan balik.** Terminal, alat ikon, dialog, notifikasi, progres, dan tumpukan kartu.
---
@image{light="/assets/fluidui/components-conversation-light.webp" dark="/assets/fluidui/components-conversation-dark.webp" alt="Notifikasi, progres, tumpukan kartu, contoh tipografi, serta percakapan dengan pesan, baris aktivitas, dan penyusun pesan" expand}

**Percakapan.** Pesan dengan avatar dan aktivitas, serta penyusun pesan untuk menulis pesan berikutnya.
---
@image{light="/assets/fluidui/components-map-light.webp" dark="/assets/fluidui/components-map-dark.webp" alt="Bagian peta: kotak pencarian kota di atas petak OpenStreetMap yang menampilkan Sydney, dengan penanda pada kota dan tombol pembesaran" expand}

**Peta.** Peta memuat petak OpenStreetMap saat Anda menggesernya, dan kotak pencariannya menemukan kota.
---
@image{light="/assets/fluidui/components-pdf-light.webp" dark="/assets/fluidui/components-pdf-dark.webp" alt="Penampil PDF yang menampilkan brosur This is Wales: gambar mini halaman berorientasi potret di sebelah kiri dengan nomor di bawahnya, serta sampul dengan pembesaran 173% di sampingnya, di bawah kontrol halaman dan pembesaran" expand}

**Penampil PDF.** Penampil ini membaca dan merender dokumen dalam Go, dengan gambar mini halaman serta kontrol halaman dan pembesaran.
@end

### Beralih antara tema terang dan gelap

Sakelar di header beralih antara tema terang dan gelap, sedangkan jendela mengikuti pilihan desktop Anda. Setelah Anda menggunakannya, pilihan sakelar tetap berlaku hingga pengaturan desktop berubah lagi.

## Yang tersedia di dalamnya

- Kontrol: tombol, tombol yang hanya mengonfirmasi saat ditahan, sakelar, penggeser, kenop putar, input, tag, tanggal dan waktu, warna, menu, serta menu konteks.
- Data: grid data dengan fitur pengurutan, pengubahan ukuran, pengubahan urutan, dan paginasi; grid data dengan sel yang dapat Anda edit; grid virtual berisi
  1,200 kartu; pohon; daftar properti; dan kerangka.
- Bagan: batang, donat, peta pohon, kurva rona, dan graf relasi.
- Dokumen: teks kaya yang dapat Anda edit, Markdown, diff terpadu, terminal, dan penampil PDF.
- Tata letak: panel tertambat yang dapat Anda pisahkan dengan menyeretnya dan pasang kembali, tata letak grid, tumpukan kartu, serta dialog.
- Percakapan: pesan dengan avatar dan aktivitas, serta penyusun pesan untuk menulis pesan berikutnya.
- Media: perbandingan gambar dengan penggeser, avatar, dan ikon.

## Temukan kodenya

`main.go` membuka jendela. Semua yang ada di dalamnya merupakan paket `gallery`, yang dibuat hanya dengan `github.com/wailsapp/wails/v3/pkg/fluidui` tanpa bagian Wails lainnya. Setiap bagian adalah metode pada `Demo` yang mengembalikan bagian jendela tersebut. Untuk melihat cara membuat salah satunya, temukan metodenya, misalnya `func (d *Demo) maps()` di `gallery/maps.go`, lalu salin yang Anda perlukan ke proyek Anda sendiri.

Galeri ini menggunakan widget milik toolkit sendiri di seluruh bagiannya, sehingga widget yang Anda lihat di sini dapat Anda gunakan. `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataGrid` dan yang serupa menjelaskan masing-masing widget.

Berikutnya: [Komponen](/experimental/fluidui/reference/components/), satu halaman untuk setiap komponen yang memuat gambar, contoh, dan API-nya.
