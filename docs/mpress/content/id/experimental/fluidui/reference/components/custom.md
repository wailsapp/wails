---
title: "Penggambaran kustom"
description: "Elemen kustom menggambar dirinya sendiri: NewCustom menerima fungsi yang menggambar dengan Renderer di dalam ruang yang diberikan oleh tata letak. Gunakan untuk bentuk yang tidak digambar oleh komponen mana pun. Elemen ini tidak memiliki ukuran sendiri, jadi berikan ukuran, dan ambil warna dari Theme milik Renderer agar mengikuti mode terang dan gelap. Renderer bersifat publik, tetapi dapat berubah."
slug: "experimental/fluidui/reference/components/custom"
sourcePath: "experimental/fluidui/reference/components/custom.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/custom-dark.webp?theme=dark" alt="Tiga bilah berlabel: Penyimpanan, 72% digunakan; Memori, 35% digunakan; dan Baterai, tersisa 90%. Masing-masing berupa jalur abu-abu bersudut membulat yang terisi warna aksen sesuai proporsi tersebut" width="459" height="229">
<img src="/assets/fluidui/reference/custom-light.webp?theme=light" alt="Tiga bilah berlabel: Penyimpanan, 72% digunakan; Memori, 35% digunakan; dan Baterai, tersisa 90%. Masing-masing berupa jalur abu-abu bersudut membulat yang terisi warna aksen sesuai proporsi tersebut" width="459" height="229">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun struktur jendela menerima elemen tersebut.

```go
func customExample() fluidui.Element {
	// meter is a bar filled to share, from 0 to 1, painted by hand.
	meter := func(share float64) fluidui.Element {
		return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
			r.Fill(b, 4, r.Theme.Muted)
			r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W * share, H: b.H}, 4, r.Theme.Primary)
		}).Height(fluidui.Px(8))
	}
	row := func(label string, share float64) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6},
			fluidui.NewText(label, fluidui.TextProps{}), meter(share))
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(320)},
		row("Storage, 72% used", .72), row("Memory, 35% used", .35), row("Battery, 90% left", .9))
}
```

## API

### NewCustom

```go
func NewCustom(paint func(*Renderer, Rect)) Element
```

NewCustom menyimpan callback penggambaran kustom di dalam sistem tata letak, pemotongan, dan opasitas standar. Metode Renderer menggunakan backend rendering yang dipilih.

### Renderer

```go
type Renderer struct {
	Theme Theme
	Font  string
	// contains filtered or unexported fields
}
```

### Rect

```go
type Rect struct{ X, Y, W, H float64 }
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCustom` dengan salah satu nama di atas.
