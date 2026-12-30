---
title: "Kolom pencarian"
description: "Kolom pencarian adalah input teks dengan ikon kaca pembesar dan tombol hapus, yang dirancang untuk mencari sesuatu dalam dokumen. Kolom ini melaporkan kueri serta menyediakan tindakan sebelumnya dan berikutnya untuk menelusuri hasil yang cocok."
slug: "experimental/fluidui/reference/components/search-field"
sourcePath: "experimental/fluidui/reference/components/search-field.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/search-field-dark.webp?theme=dark" alt="Kolom pencarian dengan ikon kaca pembesar, placeholder Cari file, serta chevron sebelumnya dan berikutnya di sebelah kanannya, di atas baris status yang menampilkan 5 file" width="511" height="137">
<img src="/assets/fluidui/reference/search-field-light.webp?theme=light" alt="Kolom pencarian dengan ikon kaca pembesar, placeholder Cari file, serta chevron sebelumnya dan berikutnya di sebelah kanannya, di atas baris status yang menampilkan 5 file" width="511" height="137">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima elemen tersebut.

```go
func searchFieldExample() fluidui.Element {
	files := []string{"README.md", "main.go", "main_test.go", "go.mod", "ui.go"}
	status := fluidui.NewText("5 files", fluidui.TextProps{})
	var matches []string
	step := 0
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(340)},
		fluidui.NewSearchField(fluidui.SearchFieldProps{
			Placeholder: "Find a file",
			OnChange: func(query string) {
				matches, step = nil, 0
				for _, f := range files {
					if query != "" && strings.Contains(f, strings.ToLower(query)) {
						matches = append(matches, f)
					}
				}
				status.Widget.Text = fmt.Sprintf("%d matches", len(matches))
			},
			OnNext: func() {
				if len(matches) > 0 {
					step = (step + 1) % len(matches)
					status.Widget.Text = "Showing " + matches[step]
				}
			},
			OnPrevious: func() {
				if len(matches) > 0 {
					step = (step + len(matches) - 1) % len(matches)
					status.Widget.Text = "Showing " + matches[step]
				}
			},
		}),
		status)
}
```

## API

### NewSearchField

```go
func NewSearchField(p SearchFieldProps) Element
```

NewSearchField mengembalikan SearchField sebagai elemen. Gunakan Into untuk mengakses \*SearchField-nya.

### SearchFieldProps

```go
type SearchFieldProps struct {
	Placeholder        string
	OnChange           func(query string)
	OnNext, OnPrevious func()
}
```

SearchFieldProps mengonfigurasi kolom pencarian: input kueri dengan keterangan status serta tindakan sebelumnya/berikutnya. Enter berpindah ke hasil cocok berikutnya, Shift+Enter ke hasil sebelumnya, dan Escape menghapus kueri.

### SearchField

```go
type SearchField struct {
	// contains filtered or unexported fields
}
```

SearchField adalah elemen gabungan; gunakan Element untuk memasangnya dan gunakan metode-metodenya untuk membaca serta memperbaruinya setelah itu.

#### Metode

```go
func (s *SearchField) InputID() string
```

```go
func (s *SearchField) Query() string
```

```go
func (s *SearchField) SetQuery(q string)
```

```go
func (s *SearchField) SetStatus(text string)
```

SetStatus menampilkan jumlah hasil yang cocok, seperti "3 dari 12".

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSearchField` dengan salah satu nama di atas.
