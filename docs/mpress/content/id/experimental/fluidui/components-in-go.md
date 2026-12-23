---
title: "Komponen buatan Anda sendiri"
description: "Gunakan kembali bagian antarmuka FluidUI dengan menulis fungsi Go yang mengembalikan sebuah elemen."
slug: "experimental/fluidui/components-in-go"
sourcePath: "experimental/fluidui/components-in-go.md"
---

Komponen buatan Anda sendiri adalah fungsi Go yang mengembalikan `fluidui.Element`. Tidak ada yang perlu didaftarkan maupun dibuat secara otomatis.

## Fungsi yang mengembalikan elemen

```go
// statTile is a caption over a large number.
func statTile(caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).FontSize(12).Muted(),
		fluidui.Text("").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}
```

Parameterlah yang berbeda dari satu penggunaan ke penggunaan berikutnya. `caption` adalah teks tetap. `value` adalah `fluidui.Ref`, seperti halnya `fluidui.Property`, sehingga angka akan ikut berubah saat nilainya berubah. `Grow(1).Basis(fluidui.Px(0))` membuat petak dalam satu baris memiliki [lebar yang sama](/experimental/fluidui/layout/#growing-and-shrinking).

Fungsi tersebut mengembalikan elemen biasa, sehingga pemanggilnya dapat melanjutkan perangkaian, seperti pada `statTile("Visits", visits).Width(fluidui.Px(200))`. Jika parameternya banyak, gunakan struct sebagai gantinya.

Panggil fungsi tersebut setiap kali Anda memerlukan satu elemen. Sebuah `Element` hanya dapat berada dalam sebuah jendela satu kali, jadi jangan menyimpannya dalam variabel lalu menggunakannya dua kali.

## State

Tempat Anda membuat properti menentukan siapa yang menggunakannya bersama-sama.

- **Diteruskan sebagai argumen**, seperti `value` di atas: pemanggil memilikinya serta dapat membaca dan mengubahnya. Gunakan cara ini jika sesuatu di luar komponen berkepentingan terhadap nilainya.
- **Dibuat di dalam** fungsi: setiap pemanggilan mendapatkan miliknya sendiri dan tidak ada hal lain yang dapat mengaksesnya. Gunakan cara ini untuk state yang hanya menjadi urusan komponen itu sendiri.

```go
// tally counts presses. Each tally has a count of its own.
func tally(label string) fluidui.Element {
	count := fluidui.NewProperty(0)
	shown := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("%s: %d", label, n)
	})
	return fluidui.Button("").BindText(shown).Variant(fluidui.Outline).OnClick(func() {
		count.Set(count.Get() + 1)
	})
}
```

Fungsi konten jendela dijalankan satu kali, sehingga `tally` tidak dipanggil lagi ketika hitungan berubah dan hitungan tersebut tidak diatur ulang.

## Program lengkap

Satu petak yang digunakan tiga kali dan dua penghitung:

<!-- compile: components -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// statTile is a caption over a large number.
func statTile(caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).FontSize(12).Muted(),
		fluidui.Text("").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}

// tally counts presses. Each tally has a count of its own.
func tally(label string) fluidui.Element {
	count := fluidui.NewProperty(0)
	shown := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("%s: %d", label, n)
	})
	return fluidui.Button("").BindText(shown).Variant(fluidui.Outline).OnClick(func() {
		count.Set(count.Get() + 1)
	})
}

func main() {
	visits := fluidui.NewProperty("1,204")
	signups := fluidui.NewProperty("87")
	revenue := fluidui.NewProperty("£3,420")

	dashboard := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.FlexRow(
				statTile("Visits", visits),
				statTile("Sign-ups", signups),
				statTile("Revenue", revenue),
			).Gap(12),
			fluidui.FlexRow(tally("Coffee"), tally("Tea")).Gap(8),
			fluidui.Button("Refresh").OnClick(func() {
				visits.Set("1,311")
				signups.Set("92")
				revenue.Set("£3,610")
			}),
		).Padding(24).Gap(16)
	}

	app := application.New(application.Options{
		Name: "Dashboard",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Dashboard", Width: 600, Height: 280,
		Content: window.Content(dashboard),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

## ID dalam komponen

Komponen tidak memerlukan ID sendiri, sehingga Anda dapat menggunakannya sesering yang diinginkan. Sebuah jendela menamai setiap widget berdasarkan posisinya.

Berikan ID kepada widget hanya jika sesuatu harus menemukannya: kode Anda, agen AI atau pengujian, maupun elemen lain melalui `Trigger`, `CloseTarget`, atau `For`. ID bersifat unik dalam sebuah jendela, jadi jangan pernah menulis ID tetap di dalam fungsi yang Anda panggil dua kali. Teruskan ID tersebut sebagai parameter:

```go
// setting is a switch with a caption. Pressing the caption flips the switch.
func setting(id, label string, on fluidui.Ref[bool]) fluidui.Element {
	return fluidui.FlexRow(
		fluidui.Switch().ID(id).BindChecked(on),
		fluidui.NewLabel(label).For(id),
	).Gap(8).Align(fluidui.AlignCenter)
}
```

Untuk menamai seluruh komponen, panggil `ID` pada nilai yang dikembalikan fungsi.

## Mengendalikan widget kemudian

Beberapa widget yang menyimpan data, seperti tabel atau toaster, memiliki controller. `Into` menyimpannya dalam variabel, dan Anda dapat mengembalikan sesuatu yang menggunakannya:

```go
// notices returns a place for toasts, and a function that shows one.
func notices() (fluidui.Element, func()) {
	var toasts *fluidui.Toaster
	element := fluidui.NewToaster(fluidui.ToasterOptions{}).Into(&toasts)
	return element, func() { toasts.Add(fluidui.ToastOptions{Title: "Saved"}) }
}
```

Tempatkan elemen tersebut dalam tree, lalu panggil fungsi dari handler seperti `OnClick`, yang berjalan pada UI thread. `Into` akan mengalami panic pada widget yang tidak memiliki controller.

## Menggambar sendiri

Sebagian besar komponen dibangun dari widget lain. Jika Anda memerlukan bentuk yang tidak digambar oleh widget mana pun, `fluidui.NewCustom` menerima fungsi untuk menggambarnya:

```go
// meter is a bar filled to share, from 0 to 1.
func meter(share float64) fluidui.Element {
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 4, r.Theme.Muted)
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W * share, H: b.H}, 4, r.Theme.Primary)
	}).Height(fluidui.Px(8))
}
```

`b` adalah ruang yang diberikan layout kepada elemen, jadi gambarlah dari `b.X` dan `b.Y`. Elemen kustom tidak memiliki ukuran sendiri, jadi berikan ukuran kepadanya. Ambil warna dari `r.Theme` agar elemen mengikuti tema terang dan gelap. `Renderer` bersifat publik tetapi [belum stabil](/experimental/fluidui/what-to-expect/), jadi bersiaplah mengubah kode penggambaran.

## Titik ekstensi lanjutan

Ketiganya bersifat publik untuk kasus yang tidak tercakup di atas. Yang melakukan penggambaran menggunakan `Renderer`, yang dapat berubah.

**Elemen kustom.** `fluidui.NewCustomElement` menerima tipe buatan Anda yang memiliki metode `Measure`, `Layout`, dan `Paint`, sehingga elemen dapat meminta ukurannya sendiri. Tipe tersebut juga dapat mengimplementasikan interface opsional untuk menerima input pointer dan keyboard, diperbarui seiring waktu, serta diberi tahu ketika dihapus. Buat satu nilai bertipe tersebut untuk setiap elemen. Elemen yang menerima fokus juga harus mendeskripsikan dirinya kepada pembaca layar melalui `CustomElementOptions`. Lihat `go doc github.com/wailsapp/wails/v3/pkg/fluidui CustomElement`.

**Permukaan tersemat.** `fluidui.NewEmbeddedSurface` menampung renderer lain di dalam layout FluidUI. Anda memberinya callback untuk menggambar serta menerima input pointer, roda gulir, keyboard, dan teks, sedangkan FluidUI menangani posisi, clipping, dan fokusnya. Callback tersebut berjalan pada UI thread.

**Web view sistem.** `fluidui.NewSystemWebView` menempatkan browser sistem operasi dalam layout untuk menampilkan `URL` atau `HTML`, bukan keduanya. JavaScript dinonaktifkan kecuali Anda mengaktifkannya, dan halaman tersebut tidak mendapatkan akses ke layanan maupun file Anda. Web view digambar secara terpisah dari widget lain, sehingga efek kaca dan filter tidak berlaku padanya, dan web view disembunyikan ketika diputar, dibuat transparan, atau diberi filter. Web view ini belum ditampilkan di ponsel.

Berikutnya: [Jendela](/experimental/fluidui/windows/).
