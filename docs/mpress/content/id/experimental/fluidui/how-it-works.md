---
title: "Cara kerja FluidUI"
description: "Model mental: elemen, fungsi konten, state dan binding, ID, thread, serta hal-hal yang dipertahankan saat build ulang."
slug: "experimental/fluidui/how-it-works"
sourcePath: "experimental/fluidui/how-it-works.md"
---

Halaman ini menjelaskan konsep di balik aplikasi FluidUI. Ini bukan serangkaian langkah. Bacalah setelah [Mulai cepat](/experimental/fluidui/first-app/) ketika Anda ingin memahami alasan kode ditulis seperti itu.

## Jendela adalah pohon elemen

Anda mendeskripsikan jendela sebagai pohon. Setiap simpul adalah `fluidui.Element`, dan Anda membuatnya dengan memanggil fungsi:

```go
fluidui.FlexColumn(
	fluidui.Text("Settings").FontSize(24),
	fluidui.FlexRow(
		fluidui.Button("Cancel").Variant(fluidui.Outline),
		fluidui.Button("Save"),
	).Gap(8),
).Padding(24).Gap(12)
```

Metode pada elemen, seperti `Padding` atau `Variant`, mengatur sesuatu pada elemen tersebut lalu mengembalikannya sehingga pemanggilan dapat dirangkai. Tata letaknya menggunakan flexbox: lihat [Tata letak](/experimental/fluidui/layout/).

Komponen buatan Anda sendiri adalah fungsi yang mengembalikan elemen. Lihat [Komponen buatan Anda sendiri](/experimental/fluidui/components-in-go/).

## Dua cara membuat elemen

Banyak widget memiliki nama pendek dan nama `New`.

```go
fluidui.Button("Save").Variant(fluidui.Outline).OnClick(save)
fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: save})
```

- **Nama pendek** menerima apa yang ditampilkan widget, lalu Anda menambahkan bagian lainnya dengan metode yang dirangkai. Panduan menggunakan gaya ini.
- **Nama `New`** menerima struct props atau opsi. Halaman [komponen](/experimental/fluidui/reference/components/) menggunakan gaya ini, dan beberapa widget yang lebih besar, seperti `NewDataTable`, hanya tersedia dalam bentuk ini.

Keduanya mengembalikan `Element`, menerima metode yang sama, dan dapat dipadukan dalam satu pohon.

## Fungsi konten dijalankan satu kali

`window.Content` menerima fungsi yang mengembalikan pohon. FluidUI memanggilnya **satu kali untuk setiap jendela** saat jendela dibuka. Fungsi ini bukan fungsi render: perubahan nilai tidak membuatnya dipanggil kembali, dan tidak ada proses yang membandingkan pohon lama dengan pohon baru.

Hasil yang dikembalikan fungsi menjadi widget nyata dan tetap ada. Setiap widget mempertahankan state-nya sendiri, seperti teks dalam kolom atau posisi gulir daftar. Untuk mengubah apa yang ditampilkan jendela, ubah nilai yang terikat ke widget. Metode pada elemen digunakan untuk membangunnya, jadi panggil metode tersebut sebelum elemen dimiliki oleh jendela.

Daftar adalah salah satu tempat kode Anda dijalankan kembali. `fluidui.List` memanggil fungsi baris Anda untuk setiap baris yang mulai terlihat atau berubah. Lihat [Daftar, formulir, dan data](/experimental/fluidui/notes-app/).

## State berada dalam properti

`fluidui.Property` menyimpan nilai. **Binding** menghubungkan properti ke satu aspek widget: ketika properti berubah, widget tersebut diperbarui langsung di tempatnya.

```go
name := fluidui.NewProperty("")

fluidui.Input().BindValue(name) // both ways: typing sets name, and setting name fills the field
fluidui.Text("").BindText(name) // one way: the text follows name
```

Buat properti di luar fungsi konten, atau di dalamnya jika hanya jendela tersebut yang menggunakannya. Properti yang diikat oleh dua jendela merupakan satu nilai, sehingga keduanya mengikuti nilai tersebut.

`Set` tidak melakukan apa pun jika nilai baru sama dengan nilai lama. Karena itu, jangan ubah objek yang dirujuk oleh pointer atau map lalu panggil `Set` lagi: tidak ada yang diberi tahu. Buat salinan yang telah diubah lalu panggil `Set` dengan salinan tersebut. Slice dari `Get` adalah salinan slice, sehingga Anda dapat menambahkan elemen ke dalamnya lalu memanggil `Set` dengan hasilnya.

[State dan binding](/experimental/fluidui/state/) membahas binding lainnya serta nilai yang dihitung dari nilai lain.

## ID

Sebagian besar elemen tidak memerlukan ID. FluidUI menamai setiap widget berdasarkan posisinya dalam pohon. Berikan ID pada elemen dengan `.ID(...)` jika sesuatu perlu menemukannya kembali: kode Anda, elemen lain (seperti tombol yang membuka dialog), pengujian, atau agen AI.

```go
const nameField = "name"

fluidui.Input().ID(nameField).Placeholder("Your name")
```

ID bersifat unik dalam satu jendela.

## Aksi dan thread

Jendela memiliki **thread UI** yang menggambar dan menangani input. Ada dua cara untuk merespons widget, dan keduanya dijalankan di tempat yang berbeda.

| Yang Anda tulis | Tempat eksekusi | Kegunaan |
| --- | --- | --- |
| `OnClick`, `OnChange` | Di thread UI | Pekerjaan cepat, seperti mengatur properti atau memindahkan fokus |
| `Do`, `DoWith` | Di luar thread UI, satu aksi pada satu waktu untuk setiap jendela, secara berurutan | Apa pun yang dapat berjalan lambat atau gagal: file, jaringan, atau basis data |

`OnClick` yang lambat membuat jendela macet. Aksi yang lambat tidak membuatnya macet, meskipun aksi di belakangnya harus menunggu. Error dari suatu aksi ditampilkan kepada pengguna.

```go
fluidui.Button("Clear").OnClick(func() { name.Set("") })
fluidui.Button("Save").DoWith(fluidui.With(name, save))
```

`DoWith` memberikan nilai kepada fungsi Anda sebagaimana adanya ketika tombol ditekan. Di sini, `save` adalah `func(string) error`.

Mengatur properti aman dilakukan dari goroutine mana pun, sehingga aksi atau goroutine buatan Anda sendiri cukup memanggil `Set`. Pemanggilan pada jendela itu sendiri, seperti `Focus`, harus dilakukan di thread UI. Dari tempat lain, teruskan pemanggilan tersebut ke `Post`, seperti ditunjukkan pada bagian berikutnya. Lihat [Peristiwa dan aksi](/experimental/fluidui/events/).

## Element, Widget, dan UI

Tiga nama muncul dalam API. Umumnya Anda hanya memerlukan yang pertama.

- **`Element`** mendeskripsikan apa yang harus dibuat. Anda membangun pohon dari objek-objek ini.
- **`Widget`** adalah kontrol aktif di balik sebuah elemen. Kontrol ini bersifat publik tetapi tidak stabil, jadi utamakan binding.
- **`UI`** adalah kumpulan widget aktif milik satu jendela. Gunakan untuk melakukan tindakan pada widget berdasarkan ID atau untuk menjalankan pekerjaan di thread UI.

`window.WithView` memberi Anda `UI` milik sebuah jendela ketika jendela tersebut dibuka:

```go
var ui *fluidui.UI

content := window.Content(build, window.WithView(func(v *window.View) { ui = v.UI }))
```

Kemudian, dari sebuah aksi:

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

## Saat Anda melakukan build ulang

Di bawah `wails3 dev`, menyimpan file Go akan membangun program baru dan memulai ulang program tersebut. Fungsi konten dijalankan kembali dalam program baru. Sebelum program lama berhenti, program tersebut menyerahkan state-nya: properti bernama serta apa yang telah diketik, dipilih, dan digulir. Mengikat properti akan memberinya nama. Lihat [Pertahankan state saat build ulang](/experimental/fluidui/rebuild-state/) untuk mengetahui apa yang dipulihkan dan apa yang tidak.

## Jika Anda berasal dari React, Flutter, atau SwiftUI

Kodenya tampak familier—pohon yang dibangun oleh fungsi—tetapi perilakunya berbeda.

| Yang mungkin Anda harapkan | Dalam FluidUI |
| --- | --- |
| Fungsi render, `build`, atau `body` yang dijalankan kembali ketika state berubah | Fungsi konten dijalankan satu kali untuk setiap jendela |
| Framework membandingkan pohon dan memperbarui bagian yang berbeda | Binding memperbarui widget-nya secara langsung |
| State dideklarasikan di dalam komponen | `Property` adalah nilai Go biasa: simpan di mana pun Anda inginkan dan teruskan sebagai argumen |
| Nilai turunan dihitung ulang selama proses render | `fluidui.Computed` mengikuti nilai-nilai yang dibacanya |
| Menampilkan sesuatu dengan `if` dalam pohon | Bangun elemen tersebut, lalu tampilkan atau sembunyikan dengan `BindVisible` |

`if` atau loop dalam fungsi konten tetap berfungsi. Keduanya menentukan isi awal jendela dan tidak dijalankan kembali.

Berikutnya: [Tata letak](/experimental/fluidui/layout/).
