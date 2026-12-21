---
title: "Tampilan diff"
description: "Tampilan diff menunjukkan perubahan di antara dua teks, baris demi baris, dengan nomor baris lama dan baru, penanda plus dan minus, serta baris berlatar berbayang. Baris yang ditambahkan dan dihapus mempertahankan warna sintaksnya."
slug: "experimental/fluidui/reference/components/diff-view"
sourcePath: "experimental/fluidui/reference/components/diff-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/diff-view-dark.webp?theme=dark" alt="Diff terpadu dari sebuah fungsi Go, dengan satu baris yang dihapus berwarna merah dan dua baris yang ditambahkan berwarna hijau, serta nomor baris di sebelah kiri" width="828" height="319">
<img src="/assets/fluidui/reference/diff-view-light.webp?theme=light" alt="Diff terpadu dari sebuah fungsi Go, dengan satu baris yang dihapus berwarna merah dan dua baris yang ditambahkan berwarna hijau, serta nomor baris di sebelah kiri" width="828" height="319">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun struktur pohon jendela menerima nilai tersebut.

```go
func diffViewExample() fluidui.Element {
	before := "func parseConfig(path string) (Config, error) {\n\tif path == \"\" {\n\t\treturn Config{}, errNoPath\n\t}\n\tcfg, err := load(path)\n\treturn cfg, err\n}\n"
	after := "func parseConfig(path string) (Config, error) {\n\tif path == \"\" {\n\t\treturn Config{}, errNoPath\n\t}\n\tcfg := defaults()\n\terr := load(path, &cfg)\n\treturn cfg, err\n}\n"
	// CompareText can take a while on large files; call it off the UI goroutine there.
	changes, err := fluidui.CompareText(context.Background(), before, after)
	if err != nil {
		return fluidui.NewText(err.Error(), fluidui.TextProps{})
	}
	return fluidui.NewDiffView(fluidui.DiffViewOptions{
		Diff:     changes,
		Language: syntax.Go,
		Flex:     &fluidui.FlexStyle{Height: fluidui.Px(215)},
	}).ID("config")
}
```

## API

### NewDiffView

```go
func NewDiffView(options DiffViewOptions) Element
```

NewDiffView adalah diff terpadu dengan nomor baris dan penanda +/-. Options.ID digantikan oleh id. Gunakan Into untuk mengakses \*DiffView miliknya.

### DiffViewOptions

```go
type DiffViewOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Diff       TextDiff
	Language   syntax.Language
}
```

### CompareText

```go
func CompareText(ctx context.Context, before, after string) (TextDiff, error)
```

CompareText menghitung diff per baris tanpa menormalkan akhir baris. Fungsi ini dapat dijalankan pada goroutine pekerja. Pembatalan konteks membatasi fase pencocokan; input besar yang tidak cocok menggunakan penggantian penuh alih-alih pekerjaan dengan kompleksitas kuadratik.

### TextDiff

```go
type TextDiff struct {
	Lines                 []DiffLine
	Insertions, Deletions int
	// Coarse reports a large unmatched block shown as deletions then insertions.
	// All text remains represented; matching is bounded to four million cells.
	Coarse bool
}
```

### UI.AddDiffView

```go
func (ui *UI) AddDiffView(options DiffViewOptions) (*DiffView, error)
```

### DiffView

```go
type DiffView struct {
	// contains filtered or unexported fields
}
```

DiffView menampilkan perbandingan baris terpadu dengan nomor baris sebelum/sesudah, penanda +/-, dan bayangan baris yang menyesuaikan tema. Dokumennya menggunakan pengguliran TextView dan penggambaran viewport. Hitung perbedaan di luar thread dengan CompareText.

#### Metode

```go
func (d *DiffView) ChangeCount() int
```

ChangeCount menghitung blok perubahan yang bersebelahan. ScrollToChange menggunakan indeks berbasis nol.

```go
func (d *DiffView) ChangeRows() []int
```

```go
func (d *DiffView) Root() *Widget
```

```go
func (d *DiffView) ScrollToChange(index int) error
```

```go
func (d *DiffView) SetDiff(diff TextDiff) error
```

SetDiff menyalin datanya dan mengatur ulang pengguliran. Jenis baris yang tidak valid membiarkan dokumen sebelumnya tetap utuh. Teks baris diff harus memuat paling banyak satu baris sumber.

```go
func (d *DiffView) SetLanguage(language syntax.Language) error
```


Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDiffView` dengan salah satu nama di atas.
