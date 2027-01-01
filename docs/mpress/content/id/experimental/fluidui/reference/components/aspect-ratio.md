---
title: "Rasio aspek"
description: "Kotak rasio aspek mempertahankan tinggi yang sebanding dengan lebarnya, sehingga video atau gambar tetap memiliki bentuk yang sama pada ukuran apa pun. Elemen turunannya memenuhi kotak tersebut jika menggunakan .Fill()."
slug: "experimental/fluidui/reference/components/aspect-ratio"
sourcePath: "experimental/fluidui/reference/components/aspect-ratio.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/aspect-ratio-dark.webp?theme=dark" alt="Kartu dengan teks 16 : 9, lebih lebar daripada tinggi, dengan rasio 16 terhadap 9" width="503" height="308">
<img src="/assets/fluidui/reference/aspect-ratio-light.webp?theme=light" alt="Kartu dengan teks 16 : 9, lebih lebar daripada tinggi, dengan rasio 16 terhadap 9" width="503" height="308">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima elemen tersebut.

```go
func aspectRatioExample() fluidui.Element {
	// The box is 16:9 whatever its width, so a picture placed in it never jumps.
	return fluidui.NewAspectRatio(16.0/9,
		fluidui.NewCard(fluidui.CardProps{},
			fluidui.NewTypography("16 : 9", fluidui.TypographyProps{Style: fluidui.Heading2})).ID("poster").Fill()).ID("video").
		WithWidth(fluidui.Px(320))
}
```

## API

### NewAspectRatio

```go
func NewAspectRatio(ratio float64, children ...Element) Element
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAspectRatio` dengan salah satu nama di atas.
