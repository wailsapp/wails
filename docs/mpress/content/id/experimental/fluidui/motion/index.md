---
title: "Gerakan"
description: "Animasikan antarmuka Go native: preset, masuk dan keluar, transisi dan shader, morphing, teks, partikel, dan kaca"
slug: "experimental/fluidui/motion"
sourcePath: "experimental/fluidui/motion/index.md"
---

FluidUI menggambar setiap widget di GPU, sehingga apa pun di layar dapat bergerak: kartu dapat masuk dengan preset bernama, panel dapat berubah bentuk menjadi panel yang lebih besar sementara kontrolnya tetap berfungsi, dan komponen dapat keluar melalui efek riak atau shader buatan Anda sendiri. Semuanya menggunakan Go, pada widget yang sama, di setiap skin. Tidak ada sistem animasi kedua yang perlu dipelajari untuk tampilan, dan tidak ada CSS.

@image{src="/assets/guides/motion/glass.webp" alt="Panel kaca buram di atas gelombang partikel yang berputar dalam 3D dan berubah dari warna emas menjadi hijau kebiruan; panel memburamkan gelombang saat melintas di belakangnya" expand}

@note{type="caution" title="Eksperimental"}
FluidUI adalah eksperimen yang harus diaktifkan secara khusus. [Aktifkan](/experimental/fluidui/#turn-it-on) sebelum mengikuti halaman ini.

@end

## Lihat terlebih dahulu

Cara tercepat untuk melihat semua ini adalah melalui tur, yang merupakan satu `main.go` yang dapat Anda baca dan salin:

```sh
wails3 init -n tour -t fluid-motion
cd tour
wails3 dev
```

@image{src="/assets/guides/motion/tour.png" alt="Tur gerakan" expand}

## Pilih yang Anda perlukan

| Yang Anda inginkan | Gunakan | Tata letak |
| --- | --- | --- |
| Animasi bernama | [Preset](/experimental/fluidui/motion/enter-and-exit/#presets) | Tetap diam |
| Untuk masuk, keluar, atau merespons saat penunjuk diarahkan dan saat ditekan | [`MotionSpec`](/experimental/fluidui/motion/enter-and-exit/) | Tetap diam hingga selesai |
| Efek sapuan, iris, pelarutan, riak, atau shader buatan Anda sendiri | [Transisi komponen](/experimental/fluidui/motion/transitions/) | Tetap pada tempatnya |
| Untuk mengubah ukuran, warna, dan radius secara bersamaan | [Status morph](/experimental/fluidui/motion/morphing/) | Bergerak bersamanya |
| Untuk memindahkan kontrol ke induk lain | [Elemen bersama](/experimental/fluidui/motion/morphing/#shared-elements) | Bergerak bersamanya |
| Untuk menyatukan dua kontrol menjadi satu | [Morph struktural](/experimental/fluidui/motion/morphing/#structural-morphs) | Bergerak bersamanya |
| Untuk berpindah antarlayar, dengan elemen yang cocok terbang melintas | [Transisi adegan](/experimental/fluidui/motion/scenes/) | Halaman baru mengambil tempatnya |
| Untuk menggerakkan teks huruf demi huruf | [Gerakan teks](/experimental/fluidui/motion/text-and-effects/#text) | Tetap diam |
| Partikel, kaca, sapuan, dan filter | [Efek](/experimental/fluidui/motion/text-and-effects/) | Tetap diam |
| Semua hal tersebut tanpa menulis Go | [Gerakan dalam tampilan](/experimental/fluidui/motion/views/) | |

Perbedaan pada kolom terakhir itu penting. Sebagian besar gerakan mengubah apa yang digambar, bukan letak berbagai hal: widget yang dianimasikan masuk sudah berada di tempatnya dalam tata letak dan menerima klik di sana. Morph mengubah tata letak itu sendiri, dan widget di sekitarnya ikut bergerak.

## UI jendela

Gerakan deklaratif hanya memerlukan elemennya. Tindakan yang diterapkan pada widget berdasarkan ID-nya dilakukan melalui `fluidui.UI` milik jendela, yang diberikan oleh `window.WithView` saat jendela terbuka:

<!-- compile: setup -->
```go
package main

import (
	"image/color"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// screen is the window's UI. Use it from OnClick, which runs on the UI thread.
var screen *fluidui.UI

// tile is a coloured box, which the examples in this guide animate.
func tile(id, label string) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(180), Height: fluidui.Px(96), Padding: fluidui.AllEdges(14), NoShrink: true},
		fluidui.Text(label).ID(id+"-label").Weight(600),
	).ID(id).WithSurface(fluidui.SurfaceStyle{Radius: 14, Fill: fluidui.Paint{Color: color.NRGBA{R: 82, G: 104, B: 232, A: 255}}})
}

func content() fluidui.Element {
	return fluidui.FlexColumn(tile("first", "Hello").WithAnimationPreset("fadeInUp")).Padding(24)
}

func main() {
	app := application.New(application.Options{
		Name: "Motion",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Motion", Width: 640, Height: 400,
		Content: window.Content(content, window.WithView(func(v *window.View) { screen = v.UI })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Tindakan dari `Do` berjalan di luar thread UI, sehingga tindakan tersebut mengakses panggilan ini melalui `screen.Post(func() { ... })`. Menetapkan `fluidui.Property` aman dilakukan dari mana saja. Karena itu, `BindVisible` dan `BindMorphState` biasanya merupakan cara yang lebih sederhana untuk memulai sesuatu dari suatu tindakan.

## Gerakan yang dikurangi

Orang yang mengaktifkan **Kurangi gerakan** dalam pengaturan sistem tidak seharusnya perlu mengaturnya lagi di setiap aplikasi. Jendela membaca pengaturan tersebut saat dibuka dan, jika pengaturan berubah, menerapkannya ke `UI.ReducedMotion`. Tetapkan sendiri bidang tersebut untuk menawarkan pilihan ini dalam pengaturan Anda. Perubahan berikutnya pada pengaturan sistem akan menggantikan nilai yang Anda tetapkan.

Saat pengurangan gerakan aktif, tidak ada yang bergerak dan semuanya tetap berakhir di tempat yang semestinya:

| Fitur | Dengan gerakan yang dikurangi |
| --- | --- |
| Preset dan animasi masuk `MotionSpec` | Langsung ke status akhir. Animasi berulang tetap diam |
| `RemoveAnimated` | Langsung dihapus |
| `BindVisible` dengan animasi keluar | Langsung disembunyikan |
| Transisi komponen | Langsung ditampilkan atau disembunyikan |
| `MorphComponent`, status morph, elemen bersama, morph struktural | Langsung ke tujuan |
| Transisi adegan | Langsung ke halaman baru |
| Gerakan teks | Teks biasa |
| Transisi kontrol, indikator tab, popup | Langsung |
| `OnFrame` | Berhenti dipanggil, sehingga jam berhenti dan jendela beristirahat |
| Menyeret dengan `MotionSpec.Drag` | Tetap berfungsi karena pengguna yang melakukan gerakan |

Fungsi penggambaran yang membaca jam harus memeriksa sendiri apakah gerakan dikurangi. `OnFrame` melakukannya untuk Anda. Jika menggunakan `Widget.OnStep`, periksa `UI.ReducedMotion`, seperti yang dapat dilakukan elemen khusus dengan `CustomElementContext.ReducedMotion`.

## Periksa pekerjaan Anda

`wails3 shot` menggambar dengan pengurangan gerakan aktif, sehingga yang ditampilkan adalah tempat gerakan berakhir, bukan pergerakannya. Untuk melihat gerakan, jalankan aplikasi dengan sebuah alamat dan rekam:

```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

Alat `start_video` dan `stop_video` merekam frame saat digambar, dan `input` menekan tombol. Aktifkan `show_input` terlebih dahulu agar rekaman menunjukkan tindakan yang dilakukan: penunjuk yang bergerak sesuai peristiwa `move` (dengan `duration_ms`, penunjuk meluncur), status saat penunjuk diarahkan dan saat ditekan milik aplikasi di bawahnya, lingkaran untuk setiap klik, serta tombol keyboard yang diketik. Begitulah gambar dalam panduan ini dibuat pada GPU sungguhan oleh `v3/internal/fluidui/scripts/motion-gifs.py`.

## Langkah berikutnya

- [Preset, animasi masuk, dan animasi keluar](/experimental/fluidui/motion/enter-and-exit/)
- [Transisi dan shader](/experimental/fluidui/motion/transitions/)
- [Morphing antarstatus](/experimental/fluidui/motion/morphing/)
- [Berpindah antarlayar](/experimental/fluidui/motion/scenes/)
- [Gerakan teks, partikel, dan kaca](/experimental/fluidui/motion/text-and-effects/)
- [Gerakan dalam tampilan](/experimental/fluidui/motion/views/)
