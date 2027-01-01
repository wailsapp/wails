---
title: "Model kotak"
description: "Diagram model kotak menampilkan ukuran margin, border, padding, dan konten suatu elemen sebagai kotak bersarang, seperti pada alat pengembang peramban."
slug: "experimental/fluidui/reference/components/box-model"
sourcePath: "experimental/fluidui/reference/components/box-model.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/box-model-dark.webp?theme=dark" alt="Kotak bersarang berlabel margin, border, dan padding yang mengelilingi kotak konten berukuran 320 × 96" width="817" height="352">
<img src="/assets/fluidui/reference/box-model-light.webp?theme=light" alt="Kotak bersarang berlabel margin, border, dan padding yang mengelilingi kotak konten berukuran 320 × 96" width="817" height="352">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
func boxModelExample() fluidui.Element {
	return fluidui.NewBoxModel(&fluidui.BoxModelValues{
		Present: true,
		Margin:  [4]float64{16, 24, 16, 24},
		Border:  [4]float64{1, 1, 1, 1},
		Padding: [4]float64{12, 16, 12, 16},
		Width:   320,
		Height:  96,
	}).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(220), NoShrink: true})
}
```

## API

### NewBoxModel

```go
func NewBoxModel(values *BoxModelValues) Element
```

NewBoxModel menggambar kotak margin, border, padding, dan konten bersarang berdasarkan nilai \*, yang diperbarui langsung oleh aplikasi (lalu aplikasi menginvalidasi host). Saat Hover ditetapkan, mengarahkan penunjuk ke sebuah lapisan akan melaporkannya melalui OnHover ("margin", "border", "padding", "content", atau "").

### BoxModelValues

```go
type BoxModelValues struct {
	Margin, Border, Padding [4]float64
	Width, Height           float64
	Present                 bool
	// Position names the element's position when it is not static, for the
	// diagram's caption.
	Position string
}
```

BoxModelValues memuat hal yang ditampilkan oleh diagram model kotak: sisi aktual bagian atas, kanan, bawah, dan kiri, serta ukuran konten. Present bernilai false untuk elemen yang tidak memiliki kotak.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBoxModel` dengan salah satu nama di atas.
