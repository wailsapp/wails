---
title: "Gerakan dalam tampilan"
description: "Tambahkan status masuk, keluar, arahkan penunjuk, preset, efek, dan morf ke tampilan JSON FluidUI"
slug: "experimental/fluidui/motion/views"
sourcePath: "experimental/fluidui/motion/views.md"
---

File tampilan dapat melakukan hampir semua yang dijelaskan dalam panduan ini tanpa Go. Setiap simpul dapat memiliki kunci `motion`, yang menghasilkan `MotionSpec`, transisi komponen, dan status morf yang sama seperti di Go, pada widget yang sama. File tersebut dimuat ulang saat aplikasi berjalan, seperti bagian file lainnya.

## Masuk dan keluar

`enter` menentukan cara simpul muncul dalam tampilan, sedangkan `exit` menentukan cara simpul keluar. Masing-masing menyebutkan salah satu animasi 97 dalam `preset`, dengan `duration` dan `delay` masing-masing dalam detik:

<!-- view: title -->
```json
{
  "id": "title",
  "type": "heading",
  "props": { "text": "Welcome", "level": 2 },
  "motion": {
    "enter": { "preset": "fadeInUp", "duration": 0.3, "delay": 0.1 },
    "exit": { "preset": "fadeOutDown", "duration": 0.2 }
  }
}
```

`exit` diputar ketika binding `visible` menyembunyikan simpul, dan animasi masuk diputar lagi ketika simpul ditampilkan.

Jika waktu tidak dicantumkan, `transition` akan menentukannya, atau menggunakan waktu milik preset jika preset juga tidak menentukannya. Animasi keluar hanya menunggu jika `exit.delay` menentukannya demikian.

Sebagai pengganti preset, `enter` dapat menentukan kondisi awal simpul dan `exit` kondisi akhirnya. Animasi berjalan antara kondisi tersebut dan tata letak simpul:

<!-- view: card -->
```json
{
  "id": "card",
  "type": "card",
  "motion": {
    "enter": { "opacity": 0, "y": 24 },
    "exit": { "opacity": 0, "scale": 0.9 },
    "hover": { "scale": 1.03 },
    "tap": { "scale": 0.97 },
    "transition": { "duration": 0.3, "ease": "easeOut" }
  },
  "bindings": { "visible": { "source": "home.shown", "mode": "oneWay" } }
}
```

`hover`, `tap`, dan `focus` diterapkan selama nilainya benar.

Properti berikut dapat dianimasikan: `opacity`, `x`, `y`, `xPercent`, `yPercent`, `scale`, `scaleX`, `scaleY`, `rotate`, `blur`, `brightness`, `saturation`, `contrast`, `grayscale`, dan `sepia`.

File juga dapat mencantumkan `"preset": "fadeInUp"` dan `"exitPreset": "fadeOutDown"` di samping `enter` dan `exit`. Itu adalah cara lama untuk menuliskan hal yang sama. Cara tersebut masih berfungsi, dan penyuntingan berikutnya di Constructor akan memindahkannya.

## Transisi

`transition` menerima `duration` dan `delay` dalam detik, `ease`, serta `repeat`, dengan -1 yang berlangsung selamanya. Ini mengatur waktu untuk nilai yang tidak dicantumkan oleh `enter` dan `exit`, serta untuk arahkan penunjuk, tekan, efek, dan status. Untuk pegas, gunakan `spring` saja: `default`, `gentle`, `wobbly`, `stiff`, `slow`, `snappy`, atau `molasses`.

`ease` adalah salah satu dari `linear`, `easeIn`, `easeOut`, `easeInOut`, `sineOut`, `sineInOut`, `cubicOut`, `cubicInOut`, `expoOut`, `circOut`, `backOut`, `elasticOut`, atau `bounceOut`. Efek atau status bergerak dengan `linear`, `easeOut`, `easeInOut`, atau pegas.

## Efek

`effect` adalah [transisi komponen](/experimental/fluidui/motion/transitions/) yang diputar ketika binding `visible` berubah, sementara simpul tetap berada di posisinya dalam tata letak. Nilainya adalah salah satu dari `fade`, `slide`, `scale`, `blur`, `wipe`, `iris`, `dissolve`, `pixelate`, `ripple`, atau `none`:

<!-- view: details -->
```json
{
  "id": "details",
  "type": "card",
  "motion": { "effect": "iris", "transition": { "duration": 0.6, "ease": "easeInOut" } },
  "bindings": { "visible": { "source": "home.shown", "mode": "oneWay" } }
}
```

Shader khusus hanya tersedia dari Go, dalam `fluidui.TransitionShader`. Shader adalah program yang tidak dapat dikompilasi oleh `wails3 edit check` karena tidak memiliki GPU, sedangkan file tampilan dapat ditulis oleh apa pun yang dapat menulis file.

## Status

`states` memberi nama pada tampilan visual simpul, dan `state` menentukan tampilan awalnya. Binding `state` memilih salah satunya, dan perubahannya merupakan [morf](/experimental/fluidui/motion/morphing/). `style` milik suatu status berisi hal-hal yang berbeda dari milik simpul itu sendiri, menggunakan properti gaya yang sama seperti bagian file lainnya, sedangkan `parts` melakukan hal yang sama untuk simpul di dalamnya:

<!-- view: panel -->
```json
{
  "id": "panel",
  "type": "card",
  "style": { "width": "220px", "height": "90px", "background": "#3b4cca", "border-radius": "10px" },
  "motion": {
    "state": "small",
    "states": {
      "small": {},
      "large": {
        "style": { "width": "460px", "height": "170px", "background": "#d64678", "border-radius": "40px" },
        "parts": { "panel-text": { "style": { "opacity": "0.6" } } }
      }
    },
    "transition": { "duration": 0.6, "ease": "easeInOut" }
  },
  "bindings": { "state": { "source": "home.look", "mode": "oneWay" } },
  "children": [
    { "id": "panel-text", "type": "text", "props": { "text": "A morph between view states" } }
  ]
}
```

@image{src="/assets/guides/motion/view-morph.gif" alt="Tampilan yang bermorf antara dua status" expand}

Tambahkan `Look fluidui.Property[string]` ke tipe Go di balik tampilan, lalu tetapkan nilainya ke `large` untuk menjalankan morf. Nilai kosong adalah status awal. Di dalam file komponen, suatu status hanya dapat mengubah gaya root milik komponen itu sendiri karena simpul di dalamnya diganti namanya setiap kali komponen digunakan.

## Halaman dan adegan

Simpul `pages` menampilkan satu anaknya pada satu waktu sebagai layar aplikasi. Binding `value` miliknya menyebutkan halaman yang akan ditampilkan berdasarkan ID atau namanya. Dengan demikian, grup tombol alih atau item tingkat teratas menu navigasi yang terikat ke properti yang sama akan berpindah di antara halaman tersebut. `motion.scene` adalah [transisi adegan](/experimental/fluidui/motion/scenes/): tindakan halaman dan cara simpul yang cocok pada dua halaman terbang dari satu halaman ke halaman lainnya:

<!-- view: screens -->
```json
{
  "id": "pages_1",
  "type": "pages",
  "bindings": { "value": { "source": "home.page", "mode": "oneWay" } },
  "motion": {
    "scene": {
      "effect": "slide",
      "angle": 90,
      "transition": { "duration": 0.5, "ease": "easeInOut" },
      "links": [ { "from": "text_1", "to": "text_2", "fade": "through" } ],
      "parts": [ { "id": "text_3", "effect": "slide", "delay": 0.15 } ]
    }
  },
  "children": [
    { "id": "column_1", "type": "column", "name": "Home", "children": [
      { "id": "heading_1", "type": "heading", "props": { "text": "Good morning" } },
      { "id": "card_1", "type": "card", "children": [ { "id": "text_1", "type": "text", "props": { "text": "Recent project" } } ] }
    ] },
    { "id": "column_2", "type": "column", "name": "Projects", "children": [
      { "id": "heading_2", "type": "heading", "props": { "text": "Projects" } },
      { "id": "card_2", "type": "card", "children": [ { "id": "text_2", "type": "text", "props": { "text": "Open project" } } ] },
      { "id": "text_3", "type": "text", "props": { "text": "Website · Mobile app · Brand" } }
    ] }
  ]
}
```

Pasangan disarankan berdasarkan file, bukan berdasarkan apa yang ditentukan oleh simpul: pertama, dua simpul dengan `motion.sceneKey` yang sama; kemudian, dua instans komponen proyek yang sama; lalu, dua komponen katalog yang sama pada posisi yang sama di antara komponen sejenisnya pada setiap halaman. Di sini, judul-judul dipasangkan karena masing-masing merupakan judul pertama pada halamannya, demikian pula kartu-kartunya. Judul, kartu, gambar, avatar, statistik, bagan, tabel, daftar, bilah kemajuan, lencana, dan ikon dipasangkan berdasarkan posisi; tata letak dan teks isi tidak. Simpul di dalam suatu pasangan ikut bergerak bersamanya.

File hanya menyimpan hal yang mengubah saran. Tautan dengan `"off": true` mengecualikan suatu pasangan, sedangkan tautan antara dua simpul yang seharusnya tidak berpasangan akan menambahkannya. Tautan juga dapat menentukan `fit` (`stretch`, `width`, atau `position`), `fade` (`through`, atau `across` untuk melintasi seluruh adegan; teks melintas secara default), `delay`, dan `transition`. Suatu bagian memberi simpul animasi masuk tersendiri: `effect`, `delay`, dan `transition`, dengan `distance`, `angle`, `scale`, serta `blur` seperti pada efek. `effect` pada adegan adalah salah satu dari `fade`, `slide`, `scale`, `blur`, atau `none`, sedangkan `noMorph` mengecualikan saran.

Di Constructor, pilih simpul halaman lalu buka **Gerakan** untuk melihat dan mengubah semua ini, serta memutarnya di kanvas.

## Periksa

`wails3 edit check` memvalidasi gerakan seperti bagian file lainnya, lalu menyebutkan apa yang salah dan apa yang mungkin Anda maksud:

```text
home.view.json node card property motion.enter.opcity: unknown property; did you mean opacity?
```

`wails3 edit list` mencetak hal-hal yang diterima oleh `motion` di bawah `motion`: kunci, properti, preset, animasi masuk dan keluar umum, easing, pegas, serta efeknya. Alat `wails_view_catalog` dalam `wails3 mcp` memberikan informasi yang sama kepada agen, dan `wails_view_check` memvalidasinya.

Kanvas Constructor menampilkan node dalam keadaan diam agar motion tidak mengganggu pengeditan, dan mempertahankan kunci `motion` saat menyimpan. Inspector-nya memiliki tab Motion, dengan Enter dan Exit, sedangkan Play menampilkan keduanya di kanvas tanpa mengubah file. `wails3 shot` dan `wails_view_shot` menunjukkan tempat motion berakhir. Pengurangan motion bekerja dengan cara yang sama seperti [di Go](/experimental/fluidui/motion/#reduced-motion).

`wails3 edit eject` menulis gerakan sebagai Go, dalam bentuk `WithMotion` dan `WithAnimationPreset`, serta menulis simpul halaman sebagai `fluidui.Pages` dengan pasangan adegannya dicantumkan. Status morf memerlukan kode Go yang menentukan perubahan, sehingga alat ini meninggalkan `TODO` yang menyebutkan nama status tersebut.

View dapat menganimasikan filter seperti `blur` dan `brightness`, serta memiliki efek `wipe` yang dijelaskan di atas. Beberapa hal hanya tersedia di Go: motion teks, `WithWipe`, varian, penyeretan, linimasa, partikel, kaca, dan shader. Node `go-element` dapat menempatkan semua itu dalam sebuah view: lihat panduan view di `AGENTS.md` proyek Anda.

Berikutnya: [Tangkapan layar dan agen AI](/experimental/fluidui/agents/).
