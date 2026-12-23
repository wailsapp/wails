---
title: "Tampilan Markdown"
description: "Tampilan Markdown menampilkan teks berformat: judul, daftar, tabel, blok kode, tautan, dan gambar. Teks menyesuaikan lebar tampilan, dapat digulir dan dipilih oleh pengguna, serta klik pada tautan diteruskan ke kode Anda alih-alih membukanya."
slug: "experimental/fluidui/reference/components/markdown-view"
sourcePath: "experimental/fluidui/reference/components/markdown-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/markdown-view-dark.webp?theme=dark" alt="Dokumen Markdown dengan judul Memulai, sebuah tautan, tabel perintah dua kolom, blok kode Go, dan baris di bawahnya untuk tautan terakhir" width="723" height="469">
<img src="/assets/fluidui/reference/markdown-view-light.webp?theme=light" alt="Dokumen Markdown dengan judul Memulai, sebuah tautan, tabel perintah dua kolom, blok kode Go, dan baris di bawahnya untuk tautan terakhir" width="723" height="469">
</figure>

## Contoh

Ini adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
func markdownViewExample() fluidui.Element {
	status := fluidui.NewText("Links report where they point", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewMarkdownView(fluidui.MarkdownViewOptions{
			Text: "# Getting started\n\nInstall the CLI, then read the [guide](https://wails.io/docs).\n\n" +
				"| Command | What it does |\n| --- | --- |\n| `wails3 init` | Create a project |\n| `wails3 dev` | Run with live reload |\n\n" +
				"```go\napp := application.New(application.Options{Name: \"notes\"})\n```\n",
			Flex:   &fluidui.FlexStyle{Height: fluidui.Px(290)},
			OnLink: func(url string) { status.Widget.Text = "Link: " + url },
		}).ID("readme"),
		status)
}
```

## API

### NewMarkdownView

```go
func NewMarkdownView(options MarkdownViewOptions) Element
```

NewMarkdownView adalah dokumen Markdown di dalam area gulir biasa atau, dengan Options.AutoHeight, kolom setinggi dokumen. Options.ID diganti dengan id. Gunakan Into untuk mengakses \*MarkdownView miliknya.

### MarkdownViewOptions

```go
type MarkdownViewOptions struct {
	ID, Parent string
	Text       string
	Bounds     Rect
	Flex       *FlexStyle
	// AutoHeight lays the document out at its natural height for the width it
	// is given, with no scroll area of its own, so that it sits in a
	// MessageScroller or a FlexColumn like a paragraph: a chat reply, say. It
	// measures again when its width or its text changes. Whatever holds it does
	// the scrolling, and a Height or MaxHeight in Flex is ignored. Selection,
	// links, tables and code blocks work as usual.
	AutoHeight bool
	// Images configures inline image sources and their display limits.
	Images MarkdownImageOptions
	// Padding is the space around the document. Nil keeps 16 on every side.
	// A transcript sets it smaller so a reply lines up with the rows around it.
	Padding *Edges
	// OnLink receives a sanitised destination after a click, Enter or Space.
	// The viewer never launches a browser itself. Links with active content
	// schemes (javascript:, data:, vbscript:, file:) are not activated.
	OnLink func(url string)
}
```

MarkdownViewOptions mengonfigurasi dokumen Markdown hanya-baca. Penampil dapat digulir secara vertikal, membungkus teks sesuai viewport-nya, serta menggambar teks dan bentuk menggunakan penggambaran GPU yang sama dengan komponen lain dalam pustaka.

### UI.AddMarkdownView

```go
func (ui *UI) AddMarkdownView(options MarkdownViewOptions) (*MarkdownView, error)
```

AddMarkdownView memasang dokumen Markdown native di dalam area gulir biasa. Tata letak teks menggunakan pengukur UI atau fallback deterministik jika pemanggil headless belum menyediakannya.

### MarkdownView

```go
type MarkdownView struct {
	// contains filtered or unexported fields
}
```

MarkdownView adalah dokumen native yang dipertahankan. SetText mengurai ulang sumber dan mengembalikan viewport ke bagian atas, seperti TextView.

#### Metode

```go
func (v *MarkdownView) CopyMarkdownSelection() error
```

CopyMarkdownSelection menulis Markdown asli untuk blok yang tersentuh ke papan klip host jika pemetaan sumber tersedia.

```go
func (v *MarkdownView) CopySelection() error
```

CopySelection menulis teks biasa yang dipilih ke papan klip host. Pilihan kosong tidak mengubah papan klip. Penampil tidak pernah menulis HTML.

```go
func (v *MarkdownView) Images() []MarkdownImage
```

Images mengembalikan gambar dalam tata letak saat ini. Panggil Layout setelah WaitForImages untuk mendapatkan hasil pemuatan yang telah selesai beserta batas akhirnya.

```go
func (v *MarkdownView) Root() *Widget
```

```go
func (v *MarkdownView) SelectAll()
```

SelectAll memilih seluruh teks biasa dalam dokumen.

```go
func (v *MarkdownView) SelectedMarkdown() (string, bool)
```

SelectedMarkdown mengembalikan Markdown asli yang telah dinormalisasi dan mencakup baris visual yang dipilih. Pilihan parsial diperluas hingga mencakup seluruh blok sumber yang mendasari setiap baris yang tersentuh, sehingga hasilnya selalu berupa Markdown yang valid. Nilai boolean adalah false jika ada baris yang tersentuh tanpa rentang sumber.

```go
func (v *MarkdownView) SelectedText() string
```

SelectedText mengembalikan teks yang dipilih sesuai urutan dokumen. Baris visual yang dibungkus secara lunak digabungkan; pemisah baris eksplisit dan batas blok tetap berupa baris baru.

```go
func (v *MarkdownView) Selection() (anchor, caret int)
```

Selection mengembalikan jangkar dan tanda sisip aktif sebagai offset rune dalam teks biasa dokumen yang telah diratakan.

```go
func (v *MarkdownView) SetSelection(anchor, caret int)
```

SetSelection menempatkan jangkar dan tanda sisip aktif. Offset dibatasi agar tetap dalam teks biasa saat ini. Pemilihan memerlukan dokumen yang sudah diukur; panggil metode ini setelah tata letak atau dari callback peristiwa.

```go
func (v *MarkdownView) SetText(text string) error
```

SetText mengganti sumber dan mengembalikan penampil ke bagian atas. Tampilan AutoHeight menggunakan tinggi dokumen baru pada proses tata letak berikutnya.

```go
func (v *MarkdownView) Text() string
```

```go
func (v *MarkdownView) WaitForImages(ctx context.Context) error
```

WaitForImages memblokir hingga setiap pemuatan gambar yang tertunda selesai atau ctx berakhir. Panggil metode ini dari goroutine aplikasi; dekode gambar tidak pernah berjalan pada goroutine UI, sehingga sementara itu tampilan dapat terus menggambar placeholder-nya.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMarkdownView` dengan salah satu nama di atas.
