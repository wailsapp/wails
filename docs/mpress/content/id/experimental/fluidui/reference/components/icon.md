---
title: "Ikon"
description: "Ikon menggambar satu glif dari kumpulan Lucide bawaan sebagai gambar garis yang tajam. Ikon menggunakan warna teks tema kecuali Anda menentukan warna lain, dan ukurannya menyesuaikan dengan ukuran apa pun yang Anda tetapkan."
slug: "experimental/fluidui/reference/components/icon"
sourcePath: "experimental/fluidui/reference/components/icon.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/icon-dark.webp?theme=dark" alt="Empat ikon berjajar: kaca pembesar, hati merah, roda gigi dengan garis tipis, dan bintang yang lebih besar" width="302" height="115">
<img src="/assets/fluidui/reference/icon-light.webp?theme=light" alt="Empat ikon berjajar: kaca pembesar, hati merah, roda gigi dengan garis tipis, dan bintang yang lebih besar" width="302" height="115">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada pohon jendela yang menerima nilai tersebut.

```go
func iconExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 20, AlignItems: fluidui.AlignCenter},
		fluidui.NewIcon(lucide.Search, fluidui.IconOptions{}),
		// With no colour an icon follows the theme's foreground.
		fluidui.NewIcon(lucide.Heart, fluidui.IconOptions{Color: color.NRGBA{R: 225, G: 29, B: 72, A: 255}}),
		fluidui.NewIcon(lucide.Settings, fluidui.IconOptions{StrokeWidth: 1}).ID("settings"),
		fluidui.NewIcon(lucide.Star, fluidui.IconOptions{}).WithWidth(fluidui.Px(48)).WithHeight(fluidui.Px(48)))
}
```

## API

### NewIcon

```go
func NewIcon(glyph lucide.Icon, options IconOptions) Element
```

NewIcon menampilkan satu ikon Lucide secara mandiri. Ukuran alaminya adalah 24×24. Untuk menempatkan ikon di dalam tombol, pengalih, atau komponen serupa, berikan IconSlots kepada komponen tersebut. Element.Icon(name) menerima nama berupa string dan cocok untuk nama yang baru diketahui saat runtime.

### IconOptions

```go
type IconOptions struct {
	// Nil inherits Theme.Foreground. A ThemeColor is read from the theme as the icon
	// draws, so it follows a theme change. Explicit transparent colours draw nothing.
	Color color.Color
	// Zero selects Lucide's default 2; negative or nonfinite widths draw nothing.
	StrokeWidth float64
	// Keep stroke width in logical pixels as the icon is resized. Device scale
	// still applies, just as CSS pixels become physical pixels on Retina screens.
	AbsoluteStrokeWidth bool
}
```

IconOptions mengikuti nilai default SVG Lucide: ujung dan sambungan garis berbentuk bulat, tanpa isian kecuali detail berisi dari sumber upstream, serta lebar garis sebesar 2 unit viewBox.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewIcon` dengan nama mana pun di atas.
