---
title: "Progres"
description: "Bilah progres menunjukkan sejauh mana suatu tugas telah berjalan, sebagai pecahan dari 0 hingga 1. Ubah Widget.Value seiring kemajuan pekerjaan, atau ikat ke sebuah angka."
slug: "experimental/fluidui/reference/components/progress"
sourcePath: "experimental/fluidui/reference/components/progress.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/progress-dark.webp?theme=dark" alt="Dua bilah progres dengan keterangan: Mengunggah foto pada 60 persen, terisi sebagian, dan Pencadangan selesai, terisi hingga ujung" width="560" height="184">
<img src="/assets/fluidui/reference/progress-light.webp?theme=light" alt="Dua bilah progres dengan keterangan: Mengunggah foto pada 60 persen, terisi sebagian, dan Pencadangan selesai, terisi hingga ujung" width="560" height="184">
</figure>

## Contoh

Berikut adalah kode yang menggambar ilustrasi di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di bagian mana pun pada struktur pohon jendela yang menerima nilai tersebut.

```go
func progressExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(360)},
		fluidui.NewText("Uploading photos, 60%", fluidui.TextProps{}),
		fluidui.NewProgress(0.6),
		fluidui.NewText("Backup complete", fluidui.TextProps{}),
		fluidui.NewProgress(1))
}
```

## API

### NewProgress

```go
func NewProgress(value float64) Element
```

NewProgress menunjukkan sejauh mana suatu tugas telah berjalan, sebagai nilai dari 0 (belum dimulai) hingga 1 (selesai). Ubah Widget.Value seiring kemajuan pekerjaan, atau ikat dengan BindNumber.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewProgress` dengan salah satu nama di atas.
