---
title: "Layar dan navigasi"
description: "Beberapa layar dalam satu jendela FluidUI, dengan bilah samping, tombol Kembali dan Maju, serta status setiap layar yang tetap dipertahankan."
slug: "experimental/fluidui/screens"
sourcePath: "experimental/fluidui/screens.md"
---

Aplikasi FluidUI dengan beberapa layar tidak memerlukan beberapa jendela. `fluidui.Pages`
menampung layar-layar tersebut dan menampilkan satu layar pada satu waktu, sedangkan `fluidui.Nav` menentukan layar yang ditampilkan.

## Page dan Nav

```go
nav := fluidui.NewNav("home")

fluidui.Pages(nav).
	Page("home", fluidui.Text("Welcome back.")).
	Page("settings", fluidui.Input().Placeholder("Your name"))
```

- `NewNav("home")` dimulai pada halaman bernama `"home"`. Nama tersebut bukan ID elemen. Nama itu
  cocok dengan argumen pertama dari `Page`.
- `Page` menambahkan layar: namanya, lalu konten yang ditampilkannya.
- Nama yang tidak cocok dengan halaman mana pun dilaporkan sebagai kesalahan, dan layar tetap seperti sebelumnya.

## Buka layar

Panggil `Set` dengan nama halaman, dari handler atau action:

```go
fluidui.Button("Settings").OnClick(func() { nav.Set("settings") })
```

`Nav` menyimpan riwayat seperti peramban web. `Back` dan `Forward` menelusuri riwayat tersebut, sedangkan
`CanBack` dan `CanForward` menunjukkan apakah keduanya akan melakukan sesuatu. Menetapkan halaman yang
sudah sedang Anda buka tidak menambahkan apa pun ke riwayat.

`CanBack` adalah metode yang mengembalikan `bool`. Untuk menonaktifkan tombol saat tidak ada tujuan
navigasi, ubah hasilnya menjadi nilai yang mengikuti `Nav` dengan `fluidui.Computed`:

```go
canBack := fluidui.Computed(nav, func(string) bool { return nav.CanBack() })

fluidui.Button("Back").OnClick(nav.Back).BindEnabled(canBack)
```

## Bilah samping atau tab

`Nav` menyimpan string, sehingga widget yang memilih string dapat mengendalikannya. Ikat bilah samping ke nilai tersebut
dengan `BindValue`, lalu berikan nama halaman kepada setiap item:

```go
fluidui.NewSidebar(fluidui.SidebarOptions{
	Items: []fluidui.SidebarItem{
		{Value: "home", Text: "Home"},
		{Value: "settings", Text: "Settings"},
	},
	Active: "home",
}).BindValue(nav)
```

Binding berlaku dua arah: memilih item akan mengubah halaman, dan `nav.Back` akan memindahkan
sorotan.

Untuk tab, `fluidui.Tabs` menampung sendiri layar-layarnya sehingga tidak memerlukan `Pages`:

```go
fluidui.Tabs().
	Tab("home", "Home", fluidui.Text("Welcome back.")).
	Tab("settings", "Settings", fluidui.Input().Placeholder("Your name")).
	BindValue(nav)
```

## Yang dipertahankan oleh layar

`Pages` membangun setiap layar saat jendela terbuka dan menyembunyikan layar yang tidak sedang Anda buka. Karena itu,
apa pun yang diketik, dipilih, atau digulir oleh pengguna tetap ada saat mereka kembali, dan fokus
kembali ke posisi sebelumnya. Tidak ada yang perlu disimpan atau dipulihkan.

## Gulir kembali ke atas

Terkadang Anda menginginkan perilaku sebaliknya, yaitu layar harus dimulai dari bagian atas setiap kali dibuka. Berikan setiap
layar sebuah [area gulir](/experimental/fluidui/layout/#scrolling) dengan ID, pantau `Nav`,
lalu panggil `ScrollTo` pada `*fluidui.UI` milik jendela.

`window.WithView` menyediakan `UI` saat jendela terbuka:

```go
var screen *fluidui.UI

window.Content(content, window.WithView(func(v *window.View) { screen = v.UI }))
```

`Watch` berjalan pada goroutine yang mengubah halaman, sedangkan widget berada di thread UI.
`Post` menjalankan panggilan tersebut di thread UI:

```go
nav.Watch(func(place string) {
	if screen != nil {
		screen.Post(func() { _ = screen.ScrollTo(place+"-scroll", 0, 0) })
	}
})
```

`screen` ditetapkan setelah widget jendela selesai dibangun, sedangkan `Nav` dapat berubah sebelum itu,
misalnya ketika `wails3 dev` mengembalikan Anda ke halaman yang sebelumnya dibuka. Karena itu, pemeriksaan tersebut diperlukan.

`ScrollToSmooth` menerima argumen yang sama, tetapi bergerak ke posisi tersebut dengan transisi halus.

## Program lengkap

Tiga layar, bilah samping, serta tombol Kembali dan Maju. Setiap layar dimulai dari bagian atas:

<!-- compile: screens -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// The names of the pages. A scroll area's ID is its page's name and "-scroll".
const (
	homePage     = "home"
	booksPage    = "books"
	settingsPage = "settings"
)

// screen is the window's UI, which ScrollTo is called on.
var screen *fluidui.UI

// page is one screen: a title over its content, in a scroll area of its own.
func page(name, title string, children ...fluidui.Element) fluidui.Element {
	body := append([]fluidui.Element{fluidui.Text(title).FontSize(24).Weight(600)}, children...)
	return fluidui.ScrollArea(
		fluidui.FlexColumn(body...).Gap(12).Padding(24).Fluid(),
	).ID(name + "-scroll").Fill()
}

func content() fluidui.Element {
	nav := fluidui.NewNav(homePage)
	nav.Watch(func(place string) {
		if screen != nil { // not yet set while the window is being built
			screen.Post(func() { _ = screen.ScrollTo(place+"-scroll", 0, 0) })
		}
	})
	canBack := fluidui.Computed(nav, func(string) bool { return nav.CanBack() })
	canForward := fluidui.Computed(nav, func(string) bool { return nav.CanForward() })

	var books []fluidui.Element
	for i := range 30 {
		books = append(books, fluidui.Text(fmt.Sprintf("Book %d", i+1)))
	}

	home := page(homePage, "Home",
		fluidui.Text("Welcome back."),
		fluidui.Button("Browse books").OnClick(func() { nav.Set(booksPage) }),
	)
	library := page(booksPage, "Books", books...)
	settings := page(settingsPage, "Settings",
		fluidui.Input().Placeholder("Your name").Fluid(),
	)

	return fluidui.FlexRow(
		fluidui.NewSidebar(fluidui.SidebarOptions{
			Items: []fluidui.SidebarItem{
				{Value: homePage, Text: "Home"},
				{Value: booksPage, Text: "Books"},
				{Value: settingsPage, Text: "Settings"},
			},
			Active: homePage,
		}).BindValue(nav),
		fluidui.FlexColumn(
			fluidui.FlexRow(
				fluidui.Button("Back").Variant(fluidui.Outline).OnClick(nav.Back).BindEnabled(canBack),
				fluidui.Button("Forward").Variant(fluidui.Outline).OnClick(nav.Forward).BindEnabled(canForward),
			).Gap(8).Padding(12),
			fluidui.Pages(nav).
				Page(homePage, home).
				Page(booksPage, library).
				Page(settingsPage, settings),
		).Grow(1),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Screens",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Screens", Width: 800, Height: 500,
		Content: window.Content(content, window.WithView(func(v *window.View) { screen = v.UI })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`Nav` dibuat di dalam `content`, yang berjalan sekali untuk setiap jendela, sehingga setiap jendela memiliki
riwayatnya sendiri. `screen` menyimpan `UI` milik satu jendela: jika Anda membuka lebih dari satu jendela, simpan satu untuk masing-masing jendela.

Untuk berpindah antarlayar dengan animasi, ketika kartu pada satu layar membesar menjadi header
pada layar berikutnya, lihat [Berpindah antarlayar](/experimental/fluidui/motion/scenes/). Untuk mempertahankan
layar saat ini ketika Anda mengerjakan kode, lihat
[Pertahankan status saat pembangunan ulang](/experimental/fluidui/rebuild-state/).

Berikutnya: [Komponen Anda sendiri](/experimental/fluidui/components-in-go/).
