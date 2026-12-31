---
title: "Pemisah"
description: "Pemisah adalah garis tipis yang membagi konten, baik melintasi kolom maupun di antara elemen yang bersebelahan dalam satu baris. Berikan tinggi satu piksel agar garis membentang melintang, atau lebar satu piksel dan tinggi tertentu agar garis berdiri di antara item."
slug: "experimental/fluidui/reference/components/separator"
sourcePath: "experimental/fluidui/reference/components/separator.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/separator-dark.webp?theme=dark" alt="Judul dan slogan, garis horizontal, lalu tiga tautan di bawahnya—Docs, Source, dan Blog—yang dipisahkan oleh garis vertikal pendek" width="503" height="189">
<img src="/assets/fluidui/reference/separator-light.webp?theme=light" alt="Judul dan slogan, garis horizontal, lalu tiga tautan di bawahnya—Docs, Source, dan Blog—yang dipisahkan oleh garis vertikal pendek" width="503" height="189">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun dalam pohon jendela yang menerima nilai tersebut.

```go
func separatorExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(320)},
		fluidui.NewTypography("Wails", fluidui.TypographyProps{Style: fluidui.Heading4}).ID("name"),
		fluidui.NewText("Desktop apps in Go.", fluidui.TextProps{}),
		fluidui.NewSeparator().WithHeight(fluidui.Px(1)),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter, Height: fluidui.Px(20)},
			fluidui.NewText("Docs", fluidui.TextProps{}),
			fluidui.NewSeparator().WithWidth(fluidui.Px(1)).WithHeight(fluidui.Px(16)),
			fluidui.NewText("Source", fluidui.TextProps{}),
			fluidui.NewSeparator().WithWidth(fluidui.Px(1)).WithHeight(fluidui.Px(16)),
			fluidui.NewText("Blog", fluidui.TextProps{})))
}
```

## API

### NewSeparator

```go
func NewSeparator() Element
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSeparator` dengan nama mana pun di atas.
