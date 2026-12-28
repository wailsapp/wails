---
title: "Status kosong"
description: "Status kosong mengisi ruang yang belum berisi apa pun, dengan menjelaskan apa yang belum tersedia dan tindakan yang perlu dilakukan. Pasangkan dengan tombol yang memulai tindakan pertama."
slug: "experimental/fluidui/reference/components/empty"
sourcePath: "experimental/fluidui/reference/components/empty.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/empty-dark.webp?theme=dark" alt="Ikon folder di atas judul Belum ada proyek, satu baris deskripsi, dan tombol Buat proyek, semuanya rata tengah" width="337" height="340">
<img src="/assets/fluidui/reference/empty-light.webp?theme=light" alt="Ikon folder di atas judul Belum ada proyek, satu baris deskripsi, dan tombol Buat proyek, semuanya rata tengah" width="337" height="340">
</figure>

## Contoh

Berikut adalah kode yang menghasilkan gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun struktur jendela menerima nilai tersebut.

```go
func emptyExample() fluidui.Element {
	status := fluidui.NewText("", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewEmpty("No projects yet", fluidui.EmptyProps{Description: "Create a project to get started.", Icon: "folder"}),
		fluidui.NewButton("Create project", fluidui.ButtonProps{OnClick: func() { status.Widget.Text = "Creating a project…" }}),
		status)
}
```

## API

### NewEmpty

```go
func NewEmpty(title string, props EmptyProps) Element
```

### EmptyProps

```go
type EmptyProps struct{ Description, Icon string }
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewEmpty` dengan salah satu nama di atas.
