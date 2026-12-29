---
title: "Teks"
description: "Teks menampilkan rangkaian kata dengan font isi dari skin. Teks terbungkus sesuai lebar yang diberikan, atau tetap pada satu baris dan diakhiri elipsis jika diatur agar dipotong."
slug: "experimental/fluidui/reference/components/text"
sourcePath: "experimental/fluidui/reference/components/text.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/text-dark.webp?theme=dark" alt="Tiga baris teks: kalimat biasa, baris lebih besar yang dicetak tebal, dan baris panjang yang dipotong dengan elipsis" width="698" height="161">
<img src="/assets/fluidui/reference/text-light.webp?theme=light" alt="Tiga baris teks: kalimat biasa, baris lebih besar yang dicetak tebal, dan baris panjang yang dipotong dengan elipsis" width="698" height="161">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada pohon jendela yang menerima nilai tersebut.

```go
func textExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewText("Text wraps at the width it is given, and a single line is only as wide as itself.", fluidui.TextProps{}),
		fluidui.NewText("Heavier and larger", fluidui.TextProps{Size: 20, Weight: 700}),
		// Truncate keeps one line and ends it with an ellipsis where the width runs out.
		fluidui.NewText("Quarterly planning notes, revised after the review with the whole design and platform teams", fluidui.TextProps{Truncate: true}).
			WithWidth(fluidui.Px(320)))
}
```

## API

### NewText

```go
func NewText(text string, props TextProps) Element
```

### TextProps

```go
type TextProps struct {
	// Size zero uses the skin's text size.
	Size   float64
	Weight int
	// Truncate keeps the text to one line, shortened with an ellipsis to fit its width.
	Truncate bool
	// Align places each line across the width: start, centre or end.
	Align TextAlign
}
```

TextProps mengatur gaya Text. Text terbungkus sesuai lebar yang diberikan tata letak, dan tingginya mengikuti jumlah baris hasil pembungkusan; teks yang cukup ruang ditampilkan dalam satu baris dengan lebar sesuai teks itu sendiri.

### TextAlign

```go
type TextAlign uint8
```

TextAlign menempatkan setiap baris Text di sepanjang lebarnya. Nilai nol menempatkannya di tepi awal, yaitu tepi kanan untuk teks yang ditulis dari kanan ke kiri.

```go
const (
	TextAlignStart TextAlign = iota
	TextAlignCenter
	TextAlignEnd
)
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewText` dengan salah satu nama di atas.
