---
title: "Tombol papan ketik"
description: "Kbd menggambar tutup tombol, sehingga teks bantuan dan menu dapat menampilkan pintasan sebagai tombol-tombol yang ditekan pengguna. Gunakan satu Kbd untuk setiap tombol."
slug: "experimental/fluidui/reference/components/kbd"
sourcePath: "experimental/fluidui/reference/components/kbd.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/kbd-dark.webp?theme=dark" alt="Dua baris teks yang masing-masing diikuti tutup tombol: Simpan dengan Ctrl dan S, serta Palet perintah dengan tombol command, shift, dan P" width="308" height="118">
<img src="/assets/fluidui/reference/kbd-light.webp?theme=light" alt="Dua baris teks yang masing-masing diikuti tutup tombol: Simpan dengan Ctrl dan S, serta Palet perintah dengan tombol command, shift, dan P" width="308" height="118">
</figure>

## Contoh

Ini adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
func kbdExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Save", fluidui.TextProps{}),
			fluidui.NewKbd("Ctrl"), fluidui.NewKbd("S")).ID("save"),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Command palette", fluidui.TextProps{}),
			fluidui.NewKbd("⌘").ID("cmd"), fluidui.NewKbd("⇧"), fluidui.NewKbd("P")))
}
```

## API

### NewKbd

```go
func NewKbd(text string) Element
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewKbd` dengan salah satu nama di atas.
