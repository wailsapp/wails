---
title: "Flex"
description: "Kontainer flex menata elemen turunannya dalam baris atau kolom, dengan jarak di antaranya, serta membagi ruang kosong. Kontainer ini merupakan komponen dasar sebagian besar tata letak serta dapat membungkus, menyelaraskan, dan meratakan seperti flexbox CSS."
slug: "experimental/fluidui/reference/components/flex"
sourcePath: "experimental/fluidui/reference/components/flex.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/flex-dark.webp?theme=dark" alt="Kartu rilis: sebuah baris dengan judul Rilis 2.4 serta tombol Bagikan dan Publikasikan di sebelah kanan, baris tag yang dapat terbungkus, garis pemisah, dan footer dengan tanggal di sebelah kiri serta ukuran di sebelah kanan" width="829" height="219">
<img src="/assets/fluidui/reference/flex-light.webp?theme=light" alt="Kartu rilis: sebuah baris dengan judul Rilis 2.4 serta tombol Bagikan dan Publikasikan di sebelah kanan, baris tag yang dapat terbungkus, garis pemisah, dan footer dengan tanggal di sebelah kiri serta ukuran di sebelah kanan" width="829" height="219">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun struktur pohon jendela menerimanya.

```go
func flexExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		// A row: the title takes the free space and the buttons keep their size.
		fluidui.NewFlex(fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 8},
			fluidui.NewText("Release 2.4", fluidui.TextProps{Size: 18, Weight: 600}).WithFlex(fluidui.FlexStyle{Grow: 1}),
			fluidui.NewButton("Share", fluidui.ButtonProps{Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: lucide.Share2}}),
			fluidui.NewButton("Publish", fluidui.ButtonProps{})),
		// Wrap lets the tags continue on the next line when they run out of room.
		fluidui.NewFlex(fluidui.FlexStyle{Wrap: fluidui.Wrap, Gap: 6},
			fluidui.NewBadge("performance", fluidui.Secondary),
			fluidui.NewBadge("accessibility", fluidui.Secondary),
			fluidui.NewBadge("windows", fluidui.Outline),
			fluidui.NewBadge("macos", fluidui.Outline),
			fluidui.NewBadge("linux", fluidui.Outline),
			fluidui.NewBadge("breaking change", fluidui.Destructive)),
		fluidui.NewSeparator(),
		// Justify spreads the free space between the items.
		fluidui.NewFlex(fluidui.FlexStyle{Justify: fluidui.SpaceBetween, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Released 12 November", fluidui.TextProps{Size: 12}),
			fluidui.NewText("18.4 MB", fluidui.TextProps{Size: 12})))
}
```

## API

### NewFlex

```go
func NewFlex(style FlexStyle, children ...Element) Element
```

NewFlex menata elemen turunannya menggunakan mesin tata letak flex yang sudah ada.

### FlexStyle

```go
type FlexStyle struct {
	Direction                           FlexDirection
	Wrap                                FlexWrap
	Justify                             FlexJustify
	AlignItems, AlignContent, AlignSelf FlexAlign
	Gap, RowGap, ColumnGap              float64
	Padding, Margin                     Edges
	AutoMargin                          AutoMargins
	Grow, Shrink                        float64
	NoShrink                            bool
	// AspectRatio is the preferred border-box width/height ratio. Zero is auto
	// (ImageKind uses its bitmap's natural ratio);
	// a positive finite ratio supplies an automatic dimension from the other
	// dimension. Two definite dimensions and cross-axis stretching take precedence.
	AspectRatio                              float64
	Basis, Width, Height                     Length
	MinWidth, MinHeight, MaxWidth, MaxHeight Length
	Order                                    int
	Position                                 FlexPosition
	Left, Right, Top, Bottom                 Length
}
```

FlexStyle menyediakan properti kontainer sekaligus properti item. FlexKind menata elemen turunannya; jenis widget lain hanya menggunakan properti item. Width dan Height adalah panjang border-box. Dimensi minimum otomatis bernilai nol. Nilai nol pada Shrink berarti 1; NoShrink secara eksplisit menonaktifkan penyusutan. Tata letak tidak menggunakan mesin eksternal, Rust, Cgo, ataupun pustaka native tambahan.

### Edges

```go
type Edges struct{ Top, Right, Bottom, Left float64 }
```

### Length

```go
type Length struct {
	Value float64
	Unit  LengthUnit
}
```

Nilai nol pada Length berarti auto. Percent menggunakan nilai seperti Percent(50), bukan .5.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewFlex` dengan salah satu nama di atas.
