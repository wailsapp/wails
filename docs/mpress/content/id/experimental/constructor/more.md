---
title: "Latar belakang, impor shadcn, gerakan, jendela, dan build"
description: "Latar belakang, konversi frontend shadcn/ui, gerakan, penambahan jendela, dan pembuatan build proyek dengan view."
slug: "experimental/constructor/more"
sourcePath: "experimental/constructor/more.md"
---

## Latar belakang dalam view

`background` menerima apa yang diterima CSS: warna, `linear-gradient(...)`, `radial-gradient(...)`,
`url(file)`, serta lapisan-lapisannya, dengan `background-size`, `background-repeat`, dan
`background-position` di sampingnya. Token `var(--w-accent)` berfungsi sebagai titik perhentian dan mengikuti
perubahan tema:

<!-- view: background -->
```json
{ "id": "hero", "type": "column", "style": {
  "height": "200px", "border-radius": "16px",
  "background": "#102030 url(photo.jpg)",
  "background-size": "cover", "background-repeat": "no-repeat", "background-position": "center"
} }
```

File gambar ditemukan, dibundel, dan dilacak seperti `src` milik komponen `image`;
gambar yang tidak ditemukan dilaporkan pada `background`. Gambar ditempatkan seperti dalam CSS, sehingga tanpa
`background-size`, gambar menggunakan ukuran alaminya dan berulang. Kontrol mengisi dirinya sendiri, jadi gradien
atau gambar ditempatkan pada kontainer yang mengelilinginya, dan view menyatakannya. Pada `card` atau `dialog`,
`background` hanya menggantikan isian. Skin tetap mempertahankan garis tepi, bayangan, dan sudutnya.
`"overflow": "hidden"` menjaga elemen anak tetap berada di dalam kotak bersudut membulat.

## Mengonversi frontend shadcn/ui

FluidUI bermula sebagai port dari [shadcn/ui](https://ui.shadcn.com), sehingga frontend shadcn dapat
dikonversi dengan hasil yang serupa. Jika Anda memilikinya, dua perintah akan menangani bagian mekanisnya. Perintah ini menggunakan
proyek di `../my-app`, jadi arahkan ke proyek Anda:

```sh
# Colours and radius, including oklch values, for light and dark
wails3 edit import theme ../my-app/src/index.css my-app

# A JSON work list: every component, icon, Tailwind class and hook, and what each becomes
wails3 edit import shadcn ../my-app/src > conversion.json
```

Kemudian berikan `conversion.json` kepada agen dengan `AGENTS.md`. Apa pun yang dicantumkan di bawah
`missing` belum memiliki padanan, sedangkan `useState`, `useEffect`, dan handler harus
diubah menjadi Go.

## Membuatnya bergerak dalam view

Setiap node dapat memiliki kunci `motion`, yang menghasilkan gerakan yang sama seperti di Go pada widget yang sama:

@image{light="/assets/constructor/motion-tab-light.webp" dark="/assets/constructor/motion-tab-dark.webp" alt="Tab Motion di Inspector untuk tombol Save: cara tombol masuk dan keluar, perilakunya saat kursor diarahkan dan saat ditekan, serta pengaturan waktunya" expand}

```json
{
  "id": "card", "type": "card",
  "motion": {
    "preset": "fadeInUp",
    "exit": { "opacity": 0 },
    "hover": { "scale": 1.03 },
    "transition": { "duration": 0.4, "ease": "easeOut" }
  }
}
```

Node juga menerima `enter`, `tap`, `focus`, `exitPreset`, `effect` seperti `iris`, serta `states`
dengan binding `state` untuk bertransisi di antara tampilan. `wails3 edit check` memvalidasinya, dan
`wails3 edit list` mencetak nilai yang diterimanya di bawah `motion`. Shader khusus hanya tersedia di Go.

### Berpindah antarlayar

Node **Pages** dalam grup Layout di Library menampilkan satu halaman pada satu waktu. Bind nilainya
ke properti yang sama dengan menu navigasi atau grup toggle, lalu pemilihan item akan
mengganti halaman. Pilih node pages di Layers lalu buka **Motion**. Bagian **Scene**
memutar perubahan tersebut di kanvas, dengan elemen yang cocok pada kedua halaman melayang dari satu halaman
ke halaman lainnya.

@image{light="/assets/constructor/scene-section-light.webp" dark="/assets/constructor/scene-section-dark.webp" alt="Bagian Scene untuk node pages: From Home to Projects, Play dan Back, bilah scrub, halaman yang bergeser masuk dari bawah, serta dua pasangan yang disarankannya, yaitu heading dan kartu" expand}

Pasangan disarankan berdasarkan jenis dan posisi komponen, dan tidak ada yang ditulis
sampai Anda mengubah sesuatu. Nonaktifkan suatu pasangan, beri efek fit, fade, atau delay, tambahkan pasangan
dari satu komponen pada setiap halaman, atau beri animasi masuk tersendiri pada komponen mana pun. Seret
bilah scrub untuk menahan scene pada suatu momen. Pilih komponen pada halaman; tab Motion-nya
menunjukkan tujuan geraknya dan menerima kunci scene untuk memasangkannya berdasarkan nama. Lihat
[Berpindah antarlayar](/experimental/fluidui/motion/scenes/).

## Menambahkan jendela lain

Setiap view adalah sebuah jendela. Pilih **New view…** di tab Project milik Constructor, atau jalankan
`wails3 edit new view billing`. Keduanya membuat `views/billing.view.json` dan
`views/billing.go`, dan `main.go` tidak perlu diubah. Tipe baru tersebut memerlukan kompilasi, sehingga
aplikasi yang sedang berjalan akan dibuat ulang.

Untuk menampilkannya, hubungkan tombol ke aksi bawaan `open:billing`. Opsi **On click…** pada tombol
menawarkan semua view lainnya, atau tuliskan di dalam file:

```json
{ "id": "billing", "type": "button", "props": { "label": "Billing" },
  "events": { "click": "open:billing" } }
```

View tersebut terbuka di jendelanya sendiri dan tampil ke depan jika sudah ditampilkan. Dari Go, panggil
`OpenView("billing")` pada view yang berada dalam sebuah jendela. `main.go` menampilkan view pertama sebagaimana
ia menampilkan jendela mana pun, dengan `Content: view.Content(page)` di `app.Window.NewFluidUIWindow`. Jika
judul atau ukuran tidak dicantumkan di sana, nilainya diambil dari file view.

`wails3 edit --view billing.view.json` membukanya di Constructor.

## Membuat build proyek dengan view

Build dan Package di bagian bawah panel Deploy adalah `wails3 build` dan `wails3 package`. View,
komponen, dan tema Anda disematkan ke dalam aplikasi, sehingga aplikasi tidak memerlukan file lain
dan tidak memantau perubahan. Pipeline pada halaman Deploy menggambarkan langkah-langkah dari rencana
[Wake](/experimental/wake/), sistem build yang dikonfigurasi oleh `wails.yaml`,
dan mengikuti langkah-langkah tersebut saat berlangsung: klik langkah yang selesai untuk melihat hasilnya, atau langkah yang gagal
untuk mengetahui penyebabnya.

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Halaman Deploy: hasil yang dibuat oleh Package, dengan Build dan Package di bagian bawah panel, serta Pipeline" expand}

Setelah salah satunya selesai, Konsol menyediakan **Buka aplikasi hasil build** untuk menjalankannya, dan baris status menunjukkan file yang dimaksud: setelah Package, AppImage di Linux, `.app` di macOS, dan `.exe` di Windows. Jika sesi ini menggunakan rendering perangkat lunak, aplikasi juga akan menggunakannya, sehingga komputer yang sudah diketahui tidak memiliki GPU tidak akan menanyakannya lagi. Jika tidak, aplikasi berjalan sebagaimana salinan milik pelanggan. **Tampilkan** memilihnya di pengelola file. Package juga mencantumkan semua yang dihasilkannya, masing-masing dengan **Buka** dan **Tampilkan**. Buka pada `.deb` atau `.rpm` menyerahkannya ke aplikasi apa pun yang memasang jenis file tersebut. Hasil build dari Run tetap berada di `.wails/` dan tidak masuk dalam daftar. Hanya satu perintah yang berjalan pada satu waktu, jadi saat aplikasi sedang berjalan, Build dan Package menawarkan untuk menghentikannya terlebih dahulu.

Berikutnya: [Perintah Constructor](/experimental/constructor/commands/).
