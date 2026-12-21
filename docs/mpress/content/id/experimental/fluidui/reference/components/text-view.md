---
title: "Tampilan teks"
description: "Tampilan teks menampilkan teks baca-saja dengan rupa huruf monospace, serta dapat dilengkapi nomor baris dan pewarnaan sintaks. Pengguna dapat menggulir dan memilih teks, sedangkan kode Anda menyimpan salinannya."
slug: "experimental/fluidui/reference/components/text-view"
sourcePath: "experimental/fluidui/reference/components/text-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/text-view-dark.webp?theme=dark" alt="Berkas sumber Go dengan nomor baris serta kata kunci, string, dan pemanggilan fungsi yang diwarnai berdasarkan sintaks" width="814" height="425">
<img src="/assets/fluidui/reference/text-view-light.webp?theme=light" alt="Berkas sumber Go dengan nomor baris serta kata kunci, string, dan pemanggilan fungsi yang diwarnai berdasarkan sintaks" width="814" height="425">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon suatu jendela menerima nilai tersebut.

```go
func textViewExample() fluidui.Element {
	return fluidui.NewTextView(fluidui.TextViewOptions{
		Text: `package main

import (
	"log"
	"net/http"
)

func main() {
	http.Handle("/", http.FileServer(http.Dir("public")))
	log.Fatal(http.ListenAndServe(":8080", nil))
}
`,
		Language:    syntax.Go,
		LineNumbers: true,
		Flex:        &fluidui.FlexStyle{Height: fluidui.Px(270)},
	}).ID("server")
}
```

## API

### NewTextView

```go
func NewTextView(options TextViewOptions) Element
```

NewTextView adalah dokumen teks baca-saja yang dapat digulir. Options.ID digantikan oleh id. Gunakan Into untuk mengakses \*TextView miliknya.

### TextViewOptions

```go
type TextViewOptions struct {
	ID, Parent, Text string
	Bounds           Rect
	Flex             *FlexStyle
	LineNumbers      bool
	Language         syntax.Language
}
```

TextViewOptions mengonfigurasi dokumen baca-saja berhuruf monospace tanpa pembungkusan baris. Penyalinan dikelola oleh aplikasi; Text mengembalikan teks asli secara persis, termasuk karakter baris baru.

### UI.AddTextView

```go
func (ui *UI) AddTextView(options TextViewOptions) (*TextView, error)
```

### TextView

```go
type TextView struct {
	// contains filtered or unexported fields
}
```

TextView hanya menggambar baris yang terlihat dan menggunakan bilah gulir native standar. Komponen ini merupakan pratinjau dokumen, bukan editor; tidak tersedia antarmuka untuk menyeleksi atau mengubah teks.

#### Metode

```go
func (v *TextView) Root() *Widget
```

```go
func (v *TextView) SetLanguage(language syntax.Language) error
```

```go
func (v *TextView) SetText(text string) error
```

SetText mengganti dokumen dan mengembalikan posisi gulir ke sudut kiri atas.

```go
func (v *TextView) Text() string
```


Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTextView` dengan salah satu nama di atas.
