---
title: "Indikator putar"
description: "Indikator putar adalah busur berputar yang menunjukkan bahwa suatu proses sedang berjalan ketika progresnya tidak dapat ditentukan. Untuk progres yang diketahui, gunakan bilah progres."
slug: "experimental/fluidui/reference/components/spinner"
sourcePath: "experimental/fluidui/reference/components/spinner.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/spinner-dark.webp?theme=dark" alt="Indikator putar kecil di samping teks Menyinkronkan pustaka Anda" width="289" height="84">
<img src="/assets/fluidui/reference/spinner-light.webp?theme=light" alt="Indikator putar kecil di samping teks Menyinkronkan pustaka Anda" width="289" height="84">
</figure>

## Contoh

Berikut adalah kode yang menghasilkan gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada pohon jendela yang menerima nilai tersebut.

```go
func spinnerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewSpinner().WithWidth(fluidui.Px(24)).WithHeight(fluidui.Px(24)),
		fluidui.NewText("Syncing your library…", fluidui.TextProps{}))
}
```

## API

### NewSpinner

```go
func NewSpinner() Element
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSpinner` dengan salah satu nama di atas.
