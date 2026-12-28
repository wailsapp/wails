---
title: "Label"
description: "Label adalah nama kontrol yang terlihat. Menautkannya dengan For membuat klik pada label memfokuskan kontrol dan memberikan nama aksesibel kepada kontrol tersebut."
slug: "experimental/fluidui/reference/components/label"
sourcePath: "experimental/fluidui/reference/components/label.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/label-dark.webp?theme=dark" alt="Label Alamat email di atas input teks kosong dengan placeholder name@example.com" width="475" height="134">
<img src="/assets/fluidui/reference/label-light.webp?theme=light" alt="Label Alamat email di atas input teks kosong dengan placeholder name@example.com" width="475" height="134">
</figure>

## Contoh

Ini adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun dalam pohon jendela yang menerima elemen tersebut.

```go
func labelExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(300)},
		// For links the label to its control: clicking the label focuses it.
		fluidui.NewLabel("Email address").For("email"),
		fluidui.NewInput(fluidui.InputProps{Placeholder: "name@example.com"}).ID("email"))
}
```

## API

### NewLabel

```go
func NewLabel(text string) Element
```

### Element.For

```go
func (e Element) For(controlID string) Element
```

For membuat Label berfungsi sebagai keterangan kontrol dengan ID yang diberikan: menekan label akan memfokuskan kontrol dan, untuk Checkbox, Switch, Radio, atau Toggle, mengaktifkannya seperti ketika kontrol itu sendiri diklik.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewLabel` dengan salah satu nama di atas.
