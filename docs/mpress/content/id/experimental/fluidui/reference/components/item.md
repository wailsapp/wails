---
title: "Item"
description: "Item adalah satu baris dalam daftar: ikon, judul, dan deskripsi. Gunakan untuk pengaturan, hasil pencarian, dan daftar apa pun yang setiap entrinya menamai sesuatu."
slug: "experimental/fluidui/reference/components/item"
sourcePath: "experimental/fluidui/reference/components/item.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/item-dark.webp?theme=dark" alt="Dua baris daftar: Dokumentasi dengan ikon dan garis tepi, serta Catatan rilis tanpa ikon dan tanpa garis tepi" width="644" height="263">
<img src="/assets/fluidui/reference/item-light.webp?theme=light" alt="Dua baris daftar: Dokumentasi dengan ikon dan garis tepi, serta Catatan rilis tanpa ikon dan tanpa garis tepi" width="644" height="263">
</figure>

## Contoh

Berikut adalah kode yang menghasilkan gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun struktur hierarki jendela menerima nilai tersebut.

```go
func itemExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(420)},
		fluidui.NewItem("Documentation", fluidui.ItemProps{Description: "Guides and the API reference.", Icon: "info", Variant: fluidui.Outline}),
		fluidui.NewItem("Release notes", fluidui.ItemProps{Description: "What changed in version 3.2."}))
}
```

## API

### NewItem

```go
func NewItem(title string, props ItemProps) Element
```

### ItemProps

```go
type ItemProps struct {
	Description, Icon string
	Variant           Variant
}
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewItem` dengan salah satu nama di atas.
