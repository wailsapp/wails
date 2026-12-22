---
title: "Tema dan skin"
description: "Ubah tampilan aplikasi dengan skin, tema buatan Anda sendiri, mode terang dan gelap, serta gerakan."
slug: "experimental/fluidui/themes"
sourcePath: "experimental/fluidui/themes.md"
---

Hanya ada satu set widget. Skin mengubah tampilan dan gerakannya, tetapi tidak pernah mengubah fungsinya,
dan setiap skin memiliki tema terang dan gelap. Jendela mengikuti tampilan sistem Anda,
termasuk ketika tampilan tersebut berubah saat jendela terbuka, dan di macOS bilah judulnya menyesuaikan. Di Linux,
hal ini memerlukan portal desktop yang melaporkan tampilan, dan desktop menyediakannya. Sebuah tampilan
dapat menetapkan salah satunya dengan `"mode": "light"` atau `"dark"` dalam `theme` miliknya; tampilan baru menggunakan `"system"`.

## Skin bawaan

Tersedia dua tampilan bawaan, yaitu `borealis` sebagai tampilan default dan `australis`. Cobalah tampilan lainnya
dengan menambahkan opsi ke `window.Content` dan mengimpor
`github.com/wailsapp/wails/v3/pkg/fluidui/skins`:

```go
Content: window.Content(notes, window.Skin(skins.Australis)),
```

## Buat tema Anda sendiri

Untuk membuat tema sendiri, jelaskan perubahan yang diinginkan dan gunakan `window.Theme`. Ganti `main` dalam
aplikasi catatan dengan ini:

<!-- compile: theme -->
```go
func main() {
	brand, err := skins.ParseTheme("brand", []byte(`{
		"extends": "australis",
		"tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
		"dark": { "primary": "#a78bfa" },
		"metrics": { "buttonHeight": 40 }
	}`))
	if err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes, window.Theme(brand)),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/themed-light.webp" dark="/assets/fluidui/themed-dark.webp" alt="Aplikasi catatan dengan tema buatan sendiri: tombol ungu, sudut yang lebih membulat, dan kontrol yang lebih tinggi" expand}

### Cara tema diterapkan

Tampilan dimiliki oleh konten, bukan oleh jendela, sehingga menjadi opsi
`window.Content`, dan dua jendela dapat memiliki dua tampilan berbeda. Setiap kontrol mengikutinya karena
tema mengubah widget yang sama, bukan menggantinya. Token yang salah eja akan dilaporkan beserta nama-nama yang dapat Anda gunakan. Format ini sama dengan
file tema dalam [tampilan JSON](/experimental/constructor/components-themes/#make-your-own-theme), sehingga tema juga dapat ditempatkan dalam file yang
Anda sematkan.

## Ketebalan teks

Teks dirender dengan cara yang sama di setiap platform, sebagaimana browser merendernya di macOS dengan
`-webkit-font-smoothing: antialiased`, yaitu pengaturan yang digunakan VS Code dan banyak aplikasi web. Untuk mendapatkan
guratan lebih tebal dari penghalusan font bawaan macOS, yang merupakan pengaturan default untuk aplikasi Mac native, Safari, dan
Chrome, tambahkan `window.FontSmoothing`:

```go
Content: window.Content(notes, window.FontSmoothing(fluidui.FontSmoothingMacOS)),
```

Pengaturan ini paling banyak menebalkan teks tipis pada latar belakang gelap, serta sedikit lebih menebalkan
teks besar daripada teks kecil, seperti yang dilakukan macOS. Pengaturan ini hanya mengubah ketebalan guratan: font, ukurannya, dan posisi setiap
glif tetap sama, sehingga tata letak tidak bergeser. Pengaturan ini disesuaikan dengan hasil render macOS menggunakan
font Inter yang disertakan. Jendela membacanya satu kali saat dibuka.

## Tambahkan gerakan

Animasi merupakan bagian dari setiap elemen, dalam setiap skin, dan tidak memerlukan penyiapan. Cara tercepat untuk melihat semuanya adalah melalui tur yang dapat Anda baca dan salin, yang merupakan satu `main.go`. Tur ini mencakup preset 97, animasi masuk dan keluar, transisi komponen dan shader, morphing, teks, partikel, serta kaca:

```sh
wails3 init -n tour -t fluid-motion
```

### Contoh lengkap

Ini adalah program lengkap. Tile memudar sambil bergerak naik saat muncul, terangkat ketika penunjuk diarahkan ke atasnya, dan tombol menyembunyikannya dengan animasi keluarnya serta mengubahnya ke ukuran lain melalui morphing:

<!-- compile: motion -->
```go
package main

import (
	"image/color"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func content() fluidui.Element {
	shown, look := fluidui.NewProperty(true), fluidui.NewProperty("small")
	spec := &fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithY(24),
		Animate:    animations.NewProps().WithOpacity(1),
		Exit:       animations.NewProps().WithOpacity(0).WithScale(.8),
		WhileHover: animations.NewProps().WithScale(1.04),
		Transition: animations.TweenTransition(.3, animations.EaseOut),
	}
	fill := fluidui.Paint{Color: color.NRGBA{R: 82, G: 104, B: 232, A: 255}}
	return fluidui.FlexColumn(
		fluidui.Card(fluidui.Text("Hello").Weight(600)).ID("tile").
			WithSurface(fluidui.SurfaceStyle{Radius: 14, Fill: fill}).Width(fluidui.Px(200)).
			WithMotion(spec).BindVisible(shown).
			WithMorphStates(fluidui.MorphStates{
				Initial: "small",
				States: map[string]func(*fluidui.ComponentMorph){
					"small": nil,
					"large": func(m *fluidui.ComponentMorph) {
						m.Part("tile").Flex.Width = fluidui.Px(360)
						m.Part("tile").Surface.Radius = 40
					},
				},
			}).BindMorphState(look),
		fluidui.Button("Show or hide").OnClick(func() { shown.Set(!shown.Get()) }),
		fluidui.Button("Morph").Variant(fluidui.Outline).OnClick(func() {
			look.Set(map[string]string{"small": "large", "large": "small"}[look.Get()])
		}),
	).Padding(24).Gap(12)
}

func main() {
	app := application.New(application.Options{
		Name: "Motion",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Motion", Width: 480, Height: 340,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/motion-light.webp" dark="/assets/fluidui/motion-dark.webp" alt="Contoh gerakan: sebuah ubin dengan opsi Tampilkan atau sembunyikan dan Morph" expand}

### Hal yang diubah oleh gerakan

Gerakan mengubah apa yang dirender, sehingga tata letak dan area klik tetap di tempatnya hingga animasi keluar berakhir. Morph
mengubah komponen itu sendiri, dan kontrolnya tetap berfungsi saat komponen bergerak. Jendela mengikuti pengaturan
**kurangi gerakan** sistem, dan ketika pengaturan tersebut aktif, semuanya langsung berpindah ke posisi akhirnya.

`wails3 shot` menunjukkan posisi akhir gerakan. Tampilan JSON memiliki gerakan yang sama dalam
[kunci `motion`](/experimental/constructor/more/#make-it-move-in-a-view). Seluruh fiturnya dijelaskan dalam
[Panduan gerakan](/experimental/fluidui/motion/), dan `AGENTS.md` setiap proyek memberi tahu agen cara
menggunakannya.

Berikutnya: [Latar belakang](/experimental/fluidui/backgrounds/).
