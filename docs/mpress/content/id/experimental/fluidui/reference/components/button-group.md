---
title: "Grup tombol"
description: "Grup tombol menggabungkan tombol-tombol terkait menjadi satu kontrol bersegmen, dengan pemisah dan label teks opsional di antaranya."
slug: "experimental/fluidui/reference/components/button-group"
sourcePath: "experimental/fluidui/reference/components/button-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/button-group-dark.webp?theme=dark" alt="Baris gabungan berisi tiga tombol sekunder, Daftar, Kisi, dan Papan, dengan pemisah tipis; grup gabungan kedua yang memuat label Zoom dan dua tombol khusus ikon; serta baris bertuliskan Pilih tata letak" width="322" height="214">
<img src="/assets/fluidui/reference/button-group-light.webp?theme=light" alt="Baris gabungan berisi tiga tombol sekunder, Daftar, Kisi, dan Papan, dengan pemisah tipis; grup gabungan kedua yang memuat label Zoom dan dua tombol khusus ikon; serta baris bertuliskan Pilih tata letak" width="322" height="214">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima objek tersebut.

```go
func buttonGroupExample() fluidui.Element {
	status := fluidui.NewText("Choose a layout", fluidui.TextProps{})
	pick := func(name string) func() { return func() { status.Widget.Text = name + " layout" } }
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, AlignItems: fluidui.AlignStart},
		fluidui.NewButtonGroup(fluidui.ButtonGroupOptions{},
			fluidui.NewButton("List", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("List")}),
			fluidui.NewButtonGroupSeparator(fluidui.ButtonGroupSeparatorOptions{}),
			fluidui.NewButton("Grid", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("Grid")}).ID("grid"),
			fluidui.NewButtonGroupSeparator(fluidui.ButtonGroupSeparatorOptions{}),
			fluidui.NewButton("Board", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("Board")})),
		// A group can also hold plain text, and stack its buttons.
		fluidui.NewButtonGroup(fluidui.ButtonGroupOptions{},
			fluidui.NewButtonGroupText("Zoom"),
			fluidui.NewButton("Zoom out", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Minus}, IconOnly: true}),
			fluidui.NewButton("Zoom in", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Plus}, IconOnly: true})).ID("zoom"),
		status)
}
```

## API

### NewButtonGroup

```go
func NewButtonGroup(options ButtonGroupOptions, children ...Element) Element
```

NewButtonGroup menggabungkan tombol-tombol terkait menjadi satu kontrol: elemen anak berbagi garis tepi, dan hanya sudut luar grup yang dibulatkan. Setiap tombol tetap menjadi titik perhentian Tab tersendiri dengan event-nya sendiri. Elemen anak dapat berupa tombol, toggle, label NewButtonGroupText, dan garis NewButtonGroupSeparator; grup bersarang mempertahankan penggabungannya sendiri. Vertical menyusunnya secara vertikal.

### ButtonGroupOptions

```go
type ButtonGroupOptions struct {
	Vertical bool
}
```

ButtonGroupOptions menggabungkan sudut dan garis tepi elemen anak langsung. Grup bersarang dipisahkan sejauh delapan piksel dan mempertahankan elemen anaknya yang tergabung. Tombol tetap menjadi titik perhentian Tab tersendiri dengan event klik dan papan ketik biasa.

### NewButtonGroupSeparator

```go
func NewButtonGroupSeparator(options ButtonGroupSeparatorOptions) Element
```

NewButtonGroupSeparator adalah garis tipis di antara tombol-tombol dalam grup, yang digunakan untuk memisahkan tombol dengan varian yang tidak memiliki garis tepi sendiri.

### ButtonGroupSeparatorOptions

```go
type ButtonGroupSeparatorOptions struct {
	Horizontal bool
}
```

Secara default, ButtonGroupSeparatorOptions menggunakan pemisah vertikal, terlepas dari orientasi grupnya. Atur Horizontal untuk menggunakan pemisah horizontal dalam grup vertikal.

### NewButtonGroupText

```go
func NewButtonGroupText(text string) Element
```

NewButtonGroupText adalah label di dalam grup tombol, seperti satuan atau keterangan untuk tombol-tombol di sebelahnya.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewButtonGroup` dengan salah satu nama di atas.
