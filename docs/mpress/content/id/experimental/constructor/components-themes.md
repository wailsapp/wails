---
title: "Komponen dan tema"
description: "Buat komponen sendiri dari tampilan, serta tema Anda sendiri."
slug: "experimental/constructor/components-themes"
sourcePath: "experimental/constructor/components-themes.md"
---

## Buat komponen sendiri

Komponen adalah berkas yang menggabungkan komponen lain. Untuk membuatnya di Constructor, buka tab **Proyek** pada Inspector, lalu pilih **Komponen baru…**. Berkas tersebut akan terbuka di samping desain. Untuk membukanya kembali nanti, pilih **Edit stat-tile** di tab yang sama. Atau, gunakan terminal:

@image{light="/assets/constructor/component-wizard-light.webp" dark="/assets/constructor/component-wizard-dark.webp" alt="Langkah pertama untuk membuat komponen baru: mulai dari kosong, kloning komponen yang ada, atau minta agen membuatnya" expand}

```sh
wails3 edit new component stat-tile
```

### Tulis berkas komponen

Ganti seluruh isi `views/components/stat-tile.component.json` dengan kode berikut, lalu simpan:

```json
{
  "version": 1,
  "description": "A number with a caption",
  "props": [
    { "name": "caption", "default": "Total" },
    { "name": "value", "default": "0" }
  ],
  "events": ["press"],
  "root": {
    "id": "tile",
    "type": "card",
    "children": [
      { "id": "caption", "type": "text", "props": { "text": "{caption}", "muted": true } },
      { "id": "value", "type": "heading", "props": { "text": "{value}", "level": 3 } },
      { "id": "open", "type": "button", "props": { "label": "Open" }, "events": { "click": "{press}" } }
    ]
  }
}
```

### Gunakan dalam tampilan

Tambahkan ke daftar `children` tampilan Anda seperti komponen lainnya. Anda dapat mengatur `value` secara langsung atau mengikatnya. Pengikatan tersebut menjangkau setiap properti internal yang sama persis dengan `{value}`:

```json
{
  "id": "taps",
  "type": "stat-tile",
  "props": { "caption": "Taps" },
  "bindings": { "value": { "source": "preferences.count", "mode": "oneWay" } }
}
```

Komponen akan muncul begitu Anda menyimpan, lalu ditambahkan ke Library Constructor di bawah Project. Komponen ini berfungsi dengan setiap tema karena hanya menggunakan kontrol standar. Node `{ "type": "slot" }` menandai tempat komponen anak diletakkan. Untuk menggunakannya kembali di proyek lain, salin berkasnya.

### Peristiwa komponen

Peristiwa komponen berfungsi bahkan sebelum kode Go tersedia. `events` mendeklarasikan `press`, lalu tombol memicunya dengan `{press}`. Tekan Open dan `component event` akan muncul di Console. Jika sudah siap, hubungkan ke tindakan dengan `"events": { "press": "preferences.tap" }`, atau pantau setiap komponen dengan menambahkan kode berikut ke `main.go` setelah `LoadView`:

```go
page.OnComponentEvent(func(event view.ComponentEvent) {
	log.Printf("%s %q raised %s", event.Component, event.Node, event.Event)
})
```

### Tambahkan komponen saat aplikasi berjalan

Komponen merupakan data, sehingga aplikasi juga dapat menerima komponen saat berjalan dari sumber mana pun, misalnya berkas yang dipilih pengguna atau respons dari server. Di `main.go`, dengan `bindings` yang sudah tersedia dan `data` yang menyimpan isi berkas komponen sebagai `[]byte`:

```go
err := bindings.RegisterComponent("stat-tile", data)
```

Sejak saat itu, komponen tersebut berfungsi seperti komponen lainnya, dan tampilan terbuka yang menggunakannya akan dirender ulang. Ini juga berfungsi dalam aplikasi hasil build, sehingga plugin atau LLM dapat menambahkan komponen ke aplikasi.

## Buat tema sendiri

### Bandingkan tampilan bawaan

Tersedia dua tampilan bawaan, yaitu `borealis` dan `australis`. Untuk membandingkannya, pilih salah satu di bagian **Tampilan** pada tab **Proyek** di Inspector. Kanvas akan langsung berubah, sedangkan panel Constructor tidak berubah. Tekan **Simpan semua** untuk memasukkannya ke berkas tampilan, lalu aplikasi yang sedang berjalan akan mengikutinya. Jika dilakukan secara manual, gunakan `theme.family` di bagian atas tampilan Anda. Mode terang dan gelap bertransisi dengan mulus: coba **Tampilan** dalam aplikasi yang sedang berjalan.

@image{light="/assets/constructor/project-tab-light.webp" dark="/assets/constructor/project-tab-dark.webp" alt="Tab Project pada Inspector: tampilan, warna primer dan radius sudut tema, serta tampilan, komponen, dan tema baru" expand}

### Tulis tema sendiri

Untuk membuat tema sendiri, pilih **Tema baru…** di tab Project untuk membuka file di samping desain, atau buat file tema. Di Go, `skins.ParseTheme` membaca format yang sama, lalu `window.Theme` menerima nilai yang dikembalikannya. Untuk membuat file dari terminal:

```sh
wails3 edit new theme brand
```

Ganti seluruh isi `views/themes/brand.theme.json` dengan kode berikut:

```json
{
  "extends": "australis",
  "tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
  "dark": { "primary": "#a78bfa" },
  "metrics": { "buttonHeight": 40 }
}
```

### Terapkan tema

Pilih **Brand** di bagian Look, atau atur `"theme": { "family": "brand" }` dalam tampilan Anda, lalu simpan. Setiap kontrol akan mengikutinya karena tema mengubah widget yang sama, bukan menggantinya. Token yang salah eja akan dilaporkan beserta nama-nama yang dapat Anda gunakan.

Aplikasi juga dapat mengubah tema saat berjalan, misalnya dari layar pengaturan, menggunakan `page.SetFamily("brand")` pada tampilan yang telah dimuat. Kontrol tetap mempertahankan statusnya.

Berikutnya: [Bekerja dengan agen AI](/experimental/constructor/agents/).
