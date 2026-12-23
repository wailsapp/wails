---
title: "Breadcrumb"
description: "Breadcrumb menunjukkan posisi pengguna dalam suatu hierarki sebagai rangkaian tautan dan memungkinkan mereka kembali ke tingkat yang lebih tinggi. Item yang ditandai Current adalah halaman saat ini."
slug: "experimental/fluidui/reference/components/breadcrumb"
sourcePath: "experimental/fluidui/reference/components/breadcrumb.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/breadcrumb-dark.webp?theme=dark" alt="Rangkaian yang menampilkan Beranda, Komponen, dan Breadcrumb yang dipisahkan oleh tanda chevron, dengan item terakhir dicetak tebal, di atas baris yang meminta pengguna mengeklik salah satu item breadcrumb" width="411" height="114">
<img src="/assets/fluidui/reference/breadcrumb-light.webp?theme=light" alt="Rangkaian yang menampilkan Beranda, Komponen, dan Breadcrumb yang dipisahkan oleh tanda chevron, dengan item terakhir dicetak tebal, di atas baris yang meminta pengguna mengeklik salah satu item breadcrumb" width="411" height="114">
</figure>

## Contoh

Berikut adalah kode yang menghasilkan gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di bagian mana pun dalam pohon jendela yang menerima nilai tersebut.

```go
func breadcrumbExample() fluidui.Element {
	status := fluidui.NewText("Click a crumb", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewBreadcrumb(fluidui.BreadcrumbProps{
			Items: []fluidui.BreadcrumbItem{
				{Value: "home", Text: "Home"},
				{Value: "components", Text: "Components"},
				{Value: "breadcrumb", Text: "Breadcrumb", Current: true},
			},
			OnNavigate: func(value string) { status.Widget.Text = "Go to " + value },
		}),
		status)
}
```

## API

### NewBreadcrumb

```go
func NewBreadcrumb(props BreadcrumbProps) Element
```

### BreadcrumbProps

```go
type BreadcrumbProps struct {
	Items      []BreadcrumbItem
	OnNavigate func(string)
}
```

### BreadcrumbItem

```go
type BreadcrumbItem struct {
	Value, Text string
	Current     bool
}
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBreadcrumb` dengan salah satu nama di atas.
