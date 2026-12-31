---
title: "Peringatan"
description: "Peringatan adalah banner pada halaman yang menyampaikan sesuatu kepada pembaca, dengan judul, deskripsi, dan ikon. Varian destruktif digunakan untuk kesalahan."
slug: "experimental/fluidui/reference/components/alert"
sourcePath: "experimental/fluidui/reference/components/alert.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/alert-dark.webp?theme=dark" alt="Dua banner berbingkai: Perubahan disimpan beserta deskripsi, dan Tidak dapat terhubung dengan gaya destruktif merah" width="828" height="296">
<img src="/assets/fluidui/reference/alert-light.webp?theme=light" alt="Dua banner berbingkai: Perubahan disimpan beserta deskripsi, dan Tidak dapat terhubung dengan gaya destruktif merah" width="828" height="296">
</figure>

## Contoh

Berikut adalah kode yang menghasilkan gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada hierarki jendela yang menerima nilai tersebut.

```go
func alertExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewAlert("Changes saved", fluidui.AlertProps{Description: "Your profile is up to date.", Icon: "info"}),
		fluidui.NewAlert("Could not connect", fluidui.AlertProps{
			Description: "Check your network and try again.", Icon: "info", Variant: fluidui.Destructive}))
}
```

## API

### NewAlert

```go
func NewAlert(title string, props AlertProps) Element
```

### AlertProps

```go
type AlertProps struct {
	Description, Icon string
	Variant           Variant
}
```

### Variant

```go
type Variant string
```

Variant menentukan tampilan kontrol. Nilai nolnya setara dengan Default.

```go
const (
	Default     Variant = "default"
	Secondary   Variant = "secondary"
	Outline     Variant = "outline"
	Destructive Variant = "destructive"
	Ghost       Variant = "ghost"
	Link        Variant = "link"
	// Line is the underlined style of tabs.
	Line Variant = "line"
)
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAlert` dengan salah satu nama di atas.
