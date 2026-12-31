---
title: "Paginasi"
description: "Paginasi memungkinkan pengguna menelusuri daftar panjang satu halaman demi satu, dengan halaman bernomor. Penomoran halaman dimulai dari satu."
slug: "experimental/fluidui/reference/components/pagination"
sourcePath: "experimental/fluidui/reference/components/pagination.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pagination-dark.webp?theme=dark" alt="Deretan nomor halaman 1 hingga 12 dengan halaman 4 diberi garis tepi sebagai halaman saat ini, di atas baris bertuliskan Halaman 4 dari 12" width="704" height="147">
<img src="/assets/fluidui/reference/pagination-light.webp?theme=light" alt="Deretan nomor halaman 1 hingga 12 dengan halaman 4 diberi garis tepi sebagai halaman saat ini, di atas baris bertuliskan Halaman 4 dari 12" width="704" height="147">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada hierarki jendela yang menerima nilai tersebut.

```go
func paginationExample() fluidui.Element {
	status := fluidui.NewText("Page 4 of 12", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewPagination(fluidui.PaginationProps{
			Pages: 12,
			Page:  4,
			OnChange: func(page int) {
				status.Widget.Text = fmt.Sprintf("Page %d of 12", page)
			},
		}),
		status)
}
```

## API

### NewPagination

```go
func NewPagination(props PaginationProps) Element
```

### PaginationProps

```go
type PaginationProps struct {
	Pages, Page int
	OnChange    func(int)
}
```

PaginationProps menggunakan nomor halaman berbasis satu; nilai Page nol akan memilih halaman satu.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPagination` dengan salah satu nama di atas.
