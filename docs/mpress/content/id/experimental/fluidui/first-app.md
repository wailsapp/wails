---
title: "Mulai cepat"
description: "Bangun aplikasi fluid-starter bagian demi bagian: aplikasi Wails, jendela FluidUI, tata letak, state, dan tindakan."
slug: "experimental/fluidui/first-app"
sourcePath: "experimental/fluidui/first-app.md"
---

Jika Anda pernah menulis aplikasi Wails, sebagian besar hal ini sudah Anda ketahui. FluidUI mengubah apa yang ada di dalam jendela, bukan aplikasi di sekelilingnya. Halaman ini membangun aplikasi `fluid-starter` bagian demi bagian dan menjelaskan fungsi setiap baris.

`wails3 init -n hello -t fluid-starter` menyediakan `main.go` yang sudah selesai. Untuk mengikuti panduan ini, kosongkan `main` lalu tambahkan setiap bagian sambil membaca.

## Aplikasi

```go
app := application.New(application.Options{
	Name: "hello",
	Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
})
if err := app.Run(); err != nil {
	log.Fatal(err)
}
```

- `application.New` dan `app.Run` sama seperti dalam aplikasi Wails lainnya. Menu, dialog, layanan, dan event tetap berfungsi seperti biasanya.
- `Assets` tidak diatur. Jendela FluidUI menggambar widget-nya sendiri, sehingga tidak ada frontend web yang perlu disajikan.
- Baris `Mac` meminta macOS keluar saat jendela terakhir ditutup. Windows dan Linux sudah melakukan itu tanpa pengaturan tersebut.

## Jendela

Sebelum `app.Run`, minta sebuah jendela:

```go
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "hello", Width: 420, Height: 220,
	Content: window.Content(func() fluidui.Element {
		return fluidui.Text("Who are you?")
	}),
})
```

- `NewFluidUIWindow` menggantikan `NewWithOptions`. Opsinya sama dengan yang Anda kenal dari `WebviewWindowOptions`, kecuali opsi yang hanya relevan untuk halaman web.
- `Content` menggantikan `URL`. Ini adalah fungsi yang mengembalikan apa yang ditampilkan jendela. `window.Content` menjalankannya satu kali untuk setiap jendela sebelum frame pertama.
- `fluidui.Text` adalah sebuah elemen: satu widget, dalam hal ini sebaris teks.

Jalankan `wails3 dev`, lalu jendela akan terbuka dengan pertanyaan di dalamnya.

## Tata letak

Ganti `Text` dengan kolom berisi tiga widget:

```go
return fluidui.FlexColumn(
	fluidui.Text("Who are you?").FontSize(24).Weight(600),
	fluidui.Input().Placeholder("Your name").Fluid(),
	fluidui.Button("Greet"),
).Padding(24).Gap(12)
```

- Setiap konstruktor menerima konten yang ditampilkan widget dan mengembalikan sebuah `Element`.
- Metode pada elemen mengatur tampilan dan perilakunya, lalu mengembalikan elemen tersebut sehingga metode dapat dirangkai. `FontSize` dan `Weight` memberi gaya pada teks, `Placeholder` adalah petunjuk untuk bidang kosong, dan `Fluid` membuat bidang selebar kolom.
- Tata letaknya menggunakan flexbox. `FlexColumn` menumpuk elemen turunannya, `Padding` memberi jarak dari tepi, dan `Gap` memberi jarak di antara elemen-elemen tersebut.

Simpan perubahan, lalu `wails3 dev` membangun ulang aplikasi dengan bidang dan tombol tersebut.

## State

Bidang tersebut belum melakukan apa pun. Di bagian atas `main`, buat dua properti:

```go
name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?")
```

Kemudian ikat judul dan bidang ke properti tersebut:

```go
fluidui.Text("").BindText(greeting).FontSize(24).Weight(600),
fluidui.Input().Placeholder("Your name").BindValue(name).Fluid(),
```

- Sebuah `fluidui.Property` menyimpan nilai, dan apa pun yang terikat dengannya akan mengikuti nilai tersebut. Properti ini aman digunakan dari goroutine mana pun. State Anda tetap berada di Go: tidak ada binding yang dihasilkan dan tidak ada JavaScript yang harus terus diselaraskan.
- `BindText` bersifat satu arah: ketika `greeting` berubah, judul ikut berubah. Teks milik judul kini kosong karena properti memberinya teks.
- `BindValue` bersifat dua arah: mengetik mengubah `name`, dan mengatur `name` mengubah bidang.

## Tindakan

Beri tombol sesuatu untuk dilakukan:

```go
fluidui.Button("Greet").Do(func() error {
	greeting.Set("Hello, " + name.Get())
	return nil
}),
```

- `Do` menjalankan fungsinya saat tombol ditekan. Fungsi tersebut berjalan di luar thread UI, satu tindakan pada satu waktu sesuai urutan terjadinya, sehingga prosesnya boleh lambat tanpa membuat jendela macet.
- Mengatur properti akan memperbarui apa pun yang terikat dengannya, baik dari suatu tindakan maupun dari tempat lain.
- Error yang Anda kembalikan ditampilkan kepada pengguna.

Ketik nama lalu tekan **Sapa**.

## Seluruh file

Inilah `main.go` sebagaimana dibuat oleh `wails3 init`. Fungsi yang membangun konten diberi nama `hello` dan diteruskan ke `window.Content`:

<!-- compile: hello -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?")
	hello := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(greeting).FontSize(24).Weight(600),
			fluidui.Input().Placeholder("Your name").BindValue(name).Fluid(),
			fluidui.Button("Greet").Do(func() error {
				greeting.Set("Hello, " + name.Get())
				return nil
			}),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "hello",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "hello", Width: 420, Height: 220,
		Content: window.Content(hello),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/greeted-light.webp" dark="/assets/fluidui/greeted-dark.webp" alt="Aplikasi awal setelah mengetik Ada Lovelace dan menekan Sapa: judul menampilkan Halo, Ada Lovelace" expand}

## Ubah dan bangun ulang

Ketik nama Anda, lalu ubah `"Greet"` menjadi `"Say hello"` dan simpan. `wails3 dev` membangun ulang dan memulai ulang aplikasi, sementara nama Anda tetap berada di bidang: build yang sedang berjalan menyerahkan state-nya kepada build penggantinya. Jika kode tidak dapat dikompilasi, error akan muncul di terminal dan aplikasi tetap terbuka sampai Anda memperbaikinya.

Nama Anda muncul kembali karena binding pada bidang memberi nama kepada propertinya, dan properti yang memiliki nama akan dipertahankan. Beri nama pada properti yang tidak terikat dengan apa pun menggunakan `Named`, seperti pada `fluidui.NewProperty(0).Named("count")`, dan properti itu juga akan muncul kembali. Jika Anda mengubah nilai awal properti dalam kode, seperti `""` dalam `fluidui.NewProperty("")`, nilai baru akan ditampilkan sebagai gantinya. Untuk memulai tanpa mempertahankan apa pun, ketik `n` lalu tekan Enter di terminal `wails3 dev`. Selengkapnya ada di [Pertahankan state saat membangun ulang](/experimental/fluidui/rebuild-state/).

## Beri ID pada elemen

Tidak ada bagian dalam aplikasi ini yang memiliki ID, dan memang tidak diperlukan. Jendela menamai setiap widget berdasarkan posisinya, seperti `@flex1/input1` untuk bidang pertama dalam kolom pertama. Beri elemen ID menggunakan `ID` ketika sesuatu perlu menemukannya kembali:

- kode Anda, melalui `Focus`, `Lookup`, `ScrollTo`, dan metode `UI` lainnya;
- elemen lain: `Trigger`, `CloseTarget`, dan `For` menyebutkan elemen yang dibuka, ditutup, atau diberi label;
- agen AI atau pengujian yang berinteraksi dengan widget berdasarkan ID;
- proses pembangunan ulang saat Anda memindahkan elemen. Posisi bidang berubah jika Anda menambahkan bidang lain di atasnya, dan teksnya hanya muncul kembali jika bidang tersebut memiliki ID.

Deklarasikan ID sebagai konstanta agar kesalahan ketik menyebabkan kegagalan kompilasi, bukan pencarian yang tidak menemukan apa pun:

```go
const nameField = "name"

fluidui.Input().ID(nameField).Placeholder("Your name").BindValue(name).Fluid()
```

ID bersifat unik dalam jendelanya dan tidak boleh kosong atau diawali dengan `@`.

## Temukan apa lagi yang tersedia

Tanyakan kepada Go:

```sh
go doc github.com/wailsapp/wails/v3/pkg/fluidui
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element.BindValue
go doc github.com/wailsapp/wails/v3/pkg/fluidui/window
```

Selanjutnya: [Tutorial: aplikasi catatan](/tutorials/05-notes-fluidui/), atau, jika ingin mempelajari konsepnya terlebih dahulu, [Cara kerja FluidUI](/experimental/fluidui/how-it-works/).
