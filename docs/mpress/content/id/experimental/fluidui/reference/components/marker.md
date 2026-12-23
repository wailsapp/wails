---
title: "Penanda"
description: "Penanda adalah garis berlabel dalam obrolan yang membaginya menjadi beberapa bagian, misalnya judul hari atau posisi dimulainya pesan yang belum dibaca."
slug: "experimental/fluidui/reference/components/marker"
sourcePath: "experimental/fluidui/reference/components/marker.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/marker-dark.webp?theme=dark" alt="Penanda Hari Ini di atas sebuah pesan, dan di bawahnya penanda Pesan belum dibaca dengan catatan bahwa aktivitas baru dimulai di sini" width="828" height="271">
<img src="/assets/fluidui/reference/marker-light.webp?theme=light" alt="Penanda Hari Ini di atas sebuah pesan, dan di bawahnya penanda Pesan belum dibaca dengan catatan bahwa aktivitas baru dimulai di sini" width="828" height="271">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di bagian mana pun dalam hierarki jendela yang menerima nilai tersebut.

```go
func markerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		fluidui.NewMarker("Today", fluidui.MarkerProps{}),
		fluidui.NewMessage("Let's pick this up tomorrow.", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}).ID("message"),
		fluidui.NewMarker("Unread messages", fluidui.MarkerProps{Unread: true, Description: "New activity starts here."}))
}
```

## API

### NewMarker

```go
func NewMarker(text string, props MarkerProps) Element
```

### MarkerProps

```go
type MarkerProps struct {
	Description string
	Unread      bool
}
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMarker` dengan salah satu nama di atas.
