---
title: "Status dan binding"
description: "Properti, nilai turunan, dan binding: cara jendela FluidUI tetap mutakhir."
slug: "experimental/fluidui/state"
sourcePath: "experimental/fluidui/state.md"
---

Fungsi yang Anda berikan kepada `window.Content` dijalankan satu kali untuk setiap jendela sebelum frame pertama. FluidUI tidak menjalankannya lagi ketika sesuatu berubah. Sebagai gantinya, Anda mengikat widget ke suatu nilai, dan ketika nilai tersebut berubah, binding akan mengubah widget di tempatnya.

Jadi, nilai yang dibaca saat tree dibuat akan tetap seperti semula. `fluidui.Text(name.Get())` menampilkan nama sebagaimana adanya ketika jendela dibuka. `fluidui.Text("").BindText(name)` mengikuti perubahannya.

## Properti

`fluidui.Property` menyimpan satu nilai dari tipe apa pun:

```go
count := fluidui.NewProperty(0)

count.Set(5)
n := count.Get() // 5
```

- `Set` menyimpan nilai dan memberi tahu semua pemantaunya. Menetapkan nilai yang sama dengan nilai saat ini tidak melakukan apa pun.
- Aman digunakan dari goroutine mana pun. Binding meneruskan perubahan ke thread UI untuk Anda.
- Slice disalin oleh `NewProperty`, `Set`, dan `Get`. Mengubah slice Anda setelahnya tidak mengubah properti.
- Salinan tersebut bersifat dangkal. Map, pointer, dan apa pun yang dirujuk oleh item-item slice digunakan bersama dengan properti.

`Get` yang diikuti oleh `Set` merupakan dua langkah. Jika dua goroutine sama-sama menambahkan satu ke suatu hitungan dengan cara ini, salah satu penambahan dapat hilang. `Update` melakukan pembacaan dan penulisan sebagai satu langkah yang aman dari goroutine mana pun:

```go
count.Update(func(n int) int { return n + 1 })
```

Fungsi berjalan saat properti terkunci, jadi pastikan eksekusinya cepat dan jangan gunakan properti yang sama di dalamnya.

### Memantau properti

`Watch` memanggil fungsi Anda setelah setiap perubahan. Metode ini mengembalikan fungsi untuk menghentikan pemantauan:

```go
cancel := count.Watch(func(n int) {
	log.Println("count is now", n)
})
defer cancel()
```

- Fungsi tersebut tidak dipanggil untuk nilai yang dimiliki properti ketika Anda mulai memantaunya.
- Fungsi tersebut dijalankan pada goroutine yang memanggil `Set`. Jika sebuah kontrol menulis nilai, goroutine itu adalah thread UI. Pastikan fungsi tetap cepat dan jangan mengakses widget darinya.
- Jika beberapa goroutine menetapkan properti, panggilan dapat tiba tidak berurutan. Panggil `Get` ketika Anda memerlukan nilai terbaru.

Untuk menampilkan nilai di layar, Anda tidak memerlukan `Watch`. Ikat nilai tersebut.

## Ref

`fluidui.Ref[T]` adalah apa pun yang dapat diikat:

```go
type Ref[T any] interface {
	Get() T
	Set(T)
	Watch(func(T)) (cancel func())
}
```

`*fluidui.Property` adalah yang biasa digunakan. Nilai yang dikembalikan oleh `Computed`, `Mapped`, `FieldOf`, dan `Lens` juga merupakan `Ref`, begitu pula `fluidui.Nav`. Anda dapat membuat implementasi sendiri, misalnya nilai yang disimpan dalam database. `Set` miliknya seharusnya tidak memberi tahu pemantau tentang nilai yang sama.

## Nilai turunan

`fluidui.Computed` menghitung suatu nilai dari nilai lain. `Computed2` melakukan hal yang sama dari dua nilai:

```go
summary := fluidui.Computed(count, func(n int) string {
	return fmt.Sprintf("%d items", n)
})
greeting := fluidui.Computed2(first, last, func(a, b string) string {
	return "Hello, " + a + " " + b
})
```

- Hasilnya adalah `Ref` yang dapat Anda baca, tetapi tidak dapat Anda tulis. `Set` miliknya tidak melakukan apa pun.
- Selama sesuatu terikat ke nilai tersebut atau memantaunya, nilainya dihitung ulang setiap kali sumber berubah dan diteruskan hanya jika hasilnya berbeda. Jika tidak ada yang memantau, nilainya dihitung ketika Anda memanggil `Get`.
- Fungsi tersebut dijalankan pada goroutine yang menetapkan sumber atau meminta nilai. Fungsi itu hanya boleh melakukan komputasi. Jangan menetapkan properti atau mengakses widget di dalamnya.

## Menampilkan nilai sebagai tipe lain

`fluidui.Mapped` menyajikan `Ref` sebagai tipe lain dalam kedua arah tanpa menyimpan salinan. Dengan cara inilah tipe buatan Anda diteruskan ke suatu kontrol:

```go
type Mode string

mode := fluidui.NewProperty(Mode("light"))
choice := fluidui.Mapped(mode,
	func(m Mode) string { return string(m) },
	func(s string) Mode { return Mode(s) })
```

Ikat `choice` ke `Select`; memilih sebuah entri akan menetapkan `mode`. Berikan `nil` sebagai argumen terakhir untuk nilai hanya-baca.

Untuk mengedit satu field struct, gunakan `fluidui.FieldOf`. `fluidui.Lens` melakukan hal yang sama ketika Anda tidak dapat mengambil alamat field tersebut: berikan fungsi yang membaca bagian itu dan fungsi lain yang mengembalikan keseluruhan nilai dengan bagian tersebut telah diubah.

## Mengikat ke elemen

Masing-masing berikut ini merupakan metode pada suatu elemen. Metode tersebut menerima `Ref` dengan tipe yang ditampilkan.

| Metode | Nilai | Elemen | Arah |
| --- | --- | --- | --- |
| `BindText` | `string` | teks dan tipografi, label, badge, tombol, toggle, tombol keyboard, peringatan, tombol dropdown, area teks, tampilan teks, tampilan Markdown | menampilkan |
| `BindValue` | `string` | input, area teks, input prompt, pilihan, grup radio, grup toggle, tab, kotak kombo, perintah, input OTP, paginasi, breadcrumb, tampilan tree, sidebar, pemilih tanggal, kalender, pemilih waktu, akordeon | dua arah |
| `BindValue` | `string` | menu dropdown, menu konteks | menulis setiap pilihan |
| `BindChecked` | `bool` | kotak centang, sakelar, toggle | dua arah |
| `BindNumber` | `float64` | slider, carousel | dua arah |
| `BindNumber` | `float64` dari 0 hingga 1 | bilah progres | menampilkan |
| `BindItems` | `[]string` | pilihan, menu dropdown, menu konteks, kotak kombo, perintah | menampilkan |
| `BindItems` | `[]string` | input tag | dua arah |
| `BindOptions` | `[]fluidui.SelectOption` | pilihan, menu dropdown, menu konteks | menampilkan |
| `BindEnabled` | `bool` | elemen apa pun | menampilkan |
| `BindVisible` | `bool` | elemen apa pun; dialog atau overlay lain dibuka dan ditutup | menampilkan |
| `BindOpen` | `bool` | dialog, dialog peringatan, sheet, drawer, popover, kartu hover, elemen yang dapat diciutkan, akordeon | dua arah |
| `BindTitle` | `string` | dialog, dialog peringatan, lembar, popover, kartu saat diarahkan (drawer mengambil judulnya dari `DrawerOptions`) | menampilkan |
| `BindDescription` | `string` | dialog, dialog peringatan, lembar, popover, kartu saat diarahkan | menampilkan |
| `BindError` | `string` | input, area teks, pemilih tanggal, atau pemilih waktu yang berada dalam formulir; nilai kosong akan menghapusnya | menampilkan |
| `BindImage` | `string`, sumber gambar | gambar, avatar | menampilkan |
| `BindMorphState` | `string` | elemen dengan status morph | menampilkan |
| `BindMotionVariant` | `string` | elemen dengan `WithMotion`; panggil setelah `WithMotion` | menampilkan |

- Tanggal adalah `YYYY-MM-DD` dan waktu adalah `HH:MM:SS`. Beberapa tanggal, toggle, atau bagian akordeon dinyatakan sebagai satu string yang dipisahkan dengan koma.
- Field teks yang memiliki fokus mempertahankan apa yang sedang diketik pengguna. Field tersebut menerima nilai baru ketika kehilangan fokus atau pada pengeditan berikutnya.
- Mengikat sesuatu yang tidak dapat ditampilkan oleh elemen merupakan kesalahan, dan jendela tidak akan terbuka.
- Pemilih warna bukan elemen. Pemilih tersebut memiliki metode `BindValue` sendiri.

## Mengikat setelah jendela aktif

`fluidui.Bind` menghubungkan widget yang sudah berada dalam jendela. Metode ini memerlukan `*fluidui.UI` milik jendela, ID widget, `Ref`, dan `Target` yang menyebutkan apa yang harus diubah. Panggil metode ini pada thread UI:

```go
_, err := fluidui.Bind(ui, "status", status, fluidui.Target[string]{Name: "text"})
```

Fungsi ini mengembalikan fungsi untuk melepas binding, serta galat jika ID tidak dikenal atau widget tidak dapat menampilkan target. [Peristiwa dan tindakan](/experimental/fluidui/events/#reach-the-window-from-your-code) menjelaskan cara mendapatkan `ui`.

## Formulir

Untuk mengedit struct, bind setiap kontrol ke `fluidui.FieldOf` dari satu properti, lalu tempatkan semuanya dalam `fluidui.FormOf`, yang memeriksa dan mengirimkan seluruh nilai. Lihat [Daftar, formulir, dan data](/experimental/fluidui/notes-app/).

## Nama dan rahasia

`Named` mempertahankan nilai properti selama pembangunan ulang di bawah `wails3 dev`, sedangkan `MarkSecret` mencegahnya masuk ke rekaman pengembangan. Lihat [Mempertahankan state selama pembangunan ulang](/experimental/fluidui/rebuild-state/).

## Program lengkap

Tekan tombol untuk menambah hitungan. Hapus centang pada kotak untuk menyembunyikan hitungan.

<!-- compile: state -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const showBox = "show"

func main() {
	count, show := fluidui.NewProperty(0), fluidui.NewProperty(true)
	label := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("Pressed %d times", n)
	})
	counter := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(label).BindVisible(show).FontSize(24),
			fluidui.Button("Add one").OnClick(func() {
				count.Set(count.Get() + 1)
			}),
			fluidui.FlexRow(
				fluidui.Checkbox().ID(showBox).BindChecked(show),
				fluidui.NewLabel("Show the count").For(showBox),
			).Gap(8),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "counter",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "counter", Width: 420, Height: 220,
		Content: window.Content(counter),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- `count` dan `show` adalah state. `label` diturunkan dari `count`, sehingga tidak perlu ada mekanisme yang menjaga keduanya tetap sinkron.
- Tombol hanya mengubah `count`. Teks akan menyesuaikan.
- Kotak centang menulis ke `show` saat ditekan, sedangkan `BindVisible` menyembunyikan atau menampilkan teks.
- `NewLabel` dengan `For` menjadikan kata-kata tersebut bagian dari kotak centang: menekannya akan mencentang kotak.

## Kesalahan umum

- **Membaca nilai saat membangun tree.** `.Disabled(busy.Get())` ditentukan hanya sekali. Gunakan `BindEnabled` dengan `Ref`.
- **Mengubah hasil yang dikembalikan oleh `Get` lalu berhenti sampai di situ.** Properti belum diberi tahu. Panggil `Set`.
- **Mengubah map atau struct yang dirujuk pointer secara langsung, lalu memanggil `Set` dengannya.** Properti sudah menyimpan map atau pointer tersebut, sehingga keduanya sama dan tidak ada yang diberi tahu. Hal yang sama berlaku untuk slice berisi pointer. Sebagai gantinya, buat nilai baru:

  ```go
  next := maps.Clone(scores.Get())
  next["Ada"] = 10
  scores.Set(next)
  ```

- **Melakukan pekerjaan yang lambat di dalam `Watch` atau fungsi `Computed`.** Keduanya berjalan pada goroutine yang memanggil `Set`, yang mungkin merupakan thread UI, sehingga jendela membeku.

Berikutnya: [Peristiwa dan tindakan](/experimental/fluidui/events/)
