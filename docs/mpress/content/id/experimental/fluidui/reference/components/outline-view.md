---
title: "Tampilan kerangka"
description: "Tampilan kerangka menampilkan pohon besar yang simpulnya Anda sediakan sesuai permintaan, seperti elemen-elemen dokumen. Simpul tertutup menampilkan ringkasan, sedangkan simpul terbuka menampilkan baris penutupnya."
slug: "experimental/fluidui/reference/components/outline-view"
sourcePath: "experimental/fluidui/reference/components/outline-view.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/outline-view-dark.webp?theme=dark" alt="Kerangka dokumen HTML dengan html, body, dan main dalam keadaan terbuka, setiap elemen digambar sebagai tag, serta baris di bawahnya yang menyatakan elemen mana yang dipilih" width="417" height="237">
<img src="/assets/fluidui/reference/outline-view-light.webp?theme=light" alt="Kerangka dokumen HTML dengan html, body, dan main dalam keadaan terbuka, setiap elemen digambar sebagai tag, serta baris di bawahnya yang menyatakan elemen mana yang dipilih" width="417" height="237">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
// outlineSource serves the nodes of a small document to an OutlineView.
type outlineSource struct{ children map[string][]string }

func (s outlineSource) Children(id string) []string { return s.children[id] }

func (s outlineSource) Parent(id string) string {
	for parent, kids := range s.children {
		for _, kid := range kids {
			if kid == id {
				return parent
			}
		}
	}
	return ""
}

func (s outlineSource) Row(id string) fluidui.OutlineRow {
	return fluidui.OutlineRow{Text: "<" + id + ">", Close: "</" + id + ">", Summary: "…", Expandable: len(s.children[id]) > 0}
}

func outlineViewExample() fluidui.Element {
	status := fluidui.NewText("Choose an element", fluidui.TextProps{})
	// An outline asks its source for children only when a node is opened.
	source := outlineSource{children: map[string][]string{
		"":     {"html"},
		"html": {"head", "body"},
		"head": {"title", "style"},
		"body": {"header", "main", "footer"},
		"main": {"h1", "p"},
	}}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewOutlineView(fluidui.OutlineViewOptions{
			Source:   source,
			Expanded: []string{"html", "body"},
			Flex:     &fluidui.FlexStyle{Width: fluidui.Px(260), Height: fluidui.Px(104)},
			OnSelect: func(id string) { status.Widget.Text = "Selected <" + id + ">" },
		}),
		status)
}
```

## API

### NewOutlineView

```go
func NewOutlineView(o OutlineViewOptions) Element
```

NewOutlineView adalah pohon simpul dokumen yang dibaca dari Source saat baris mulai terlihat, sehingga tetap cepat berapa pun jumlah simpulnya. Options.ID diganti dengan id. Gunakan Into untuk mengakses \*OutlineView miliknya.

### OutlineViewOptions

```go
type OutlineViewOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Source     OutlineSource
	// RowHeight (20), Indent (14) and FontSize (12) in logical pixels.
	RowHeight, Indent, FontSize float64
	Expanded                    []string
	OnSelect, OnActivate        func(id string)
	OnHover                     func(id string) // "" when the pointer leaves the rows
	OnExpand                    func(id string, expanded bool)
}
```

### OutlineSource

```go
type OutlineSource interface {
	Children(id string) []string // the children of id; of the roots for ""
	Parent(id string) string     // "" for a root
	Row(id string) OutlineRow
}
```

OutlineSource menyediakan simpul kerangka sesuai permintaan berdasarkan ID yang stabil. Simpul anak diminta ketika suatu simpul diperluas, sehingga biaya pemrosesan pohon besar hanya bergantung pada bagian yang terbuka.

### OutlineRow

```go
type OutlineRow struct {
	Text  string
	Spans []TextSpan
	// Close is the row painted after the children while the node is expanded
	// (a closing tag); "" for none. Summary is painted after Text, muted,
	// while the node is collapsed ("…</div>").
	Close      string
	CloseSpans []TextSpan
	Summary    string
	Expandable bool
}
```

OutlineRow adalah tampilan yang digambar kerangka untuk satu simpul.

### UI.AddOutlineView

```go
func (ui *UI) AddOutlineView(o OutlineViewOptions) (*OutlineView, error)
```

AddOutlineView menambahkan tampilan kerangka ke UI, seperti yang dilakukan NewOutlineView dan AddTree.

### OutlineView

```go
type OutlineView struct {
	// contains filtered or unexported fields
}
```

OutlineView adalah pohon tervirtualisasi dengan baris berupa rentang teks monospace berwarna, lengkap dengan baris penutup dan ringkasan yang diciutkan, seperti pemeriksa markup menampilkan dokumen. Semua metode harus dijalankan pada goroutine UI.

#### Metode

```go
func (t *OutlineView) ExpandAll(id string, depth int)
```

ExpandAll membuka suatu simpul beserta turunannya hingga depth tingkat (0: hanya simpul tersebut), tanpa memanggil OnExpand.

```go
func (t *OutlineView) Expanded() []string
```

Expanded mencantumkan simpul yang terbuka tanpa urutan tertentu.

```go
func (t *OutlineView) Hovered() string
```

```go
func (t *OutlineView) IsExpanded(id string) bool
```

```go
func (t *OutlineView) Refresh()
```

Refresh membaca ulang sumber dengan mempertahankan status perluasan dan pilihan berdasarkan ID.

```go
func (t *OutlineView) Reveal(id string)
```

Reveal membuka leluhur suatu simpul dan menggulir barisnya hingga terlihat, tanpa mengubah pilihan.

```go
func (t *OutlineView) Root() *Widget
```

```go
func (t *OutlineView) RowBounds(id string) Rect
```

RowBounds adalah persegi panjang viewport untuk baris suatu simpul.

```go
func (t *OutlineView) RowID(index int) string
```

RowID adalah simpul pada indeks baris (baris penutup mengembalikan simpulnya).

```go
func (t *OutlineView) Select(id string)
```

Select menampilkan suatu simpul (dengan membuka leluhurnya) dan memilihnya tanpa memanggil OnSelect; "" menghapus pilihan.

```go
func (t *OutlineView) Selected() string
```

Selected adalah ID simpul yang dipilih ("" jika tidak ada); Hovered adalah ID simpul di bawah penunjuk.

```go
func (t *OutlineView) SetExpanded(id string, expanded bool)
```

SetExpanded membuka atau menutup suatu simpul tanpa memanggil OnExpand.

```go
func (t *OutlineView) SetHighlights(ids []string)
```

SetHighlights menandai simpul (hasil pencarian yang cocok) dengan baris berwarna semu.

```go
func (t *OutlineView) SetSource(src OutlineSource)
```

SetSource mengganti sumber simpul dan membangun ulang baris; status perluasan dan pilihan untuk ID yang masih ada di sumber baru tetap dipertahankan.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewOutlineView` dengan salah satu nama di atas.
