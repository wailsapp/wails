---
title: "Daftar sumber"
description: "Daftar sumber adalah bilah sisi bergaya macOS: panel berwarna lembut dengan judul bagian kecil dan baris yang masing-masing memiliki ikon, serta pilihan bersudut membulat. Bilah ini dapat diciutkan hingga hilang sepenuhnya, seperti di Finder."
slug: "experimental/fluidui/reference/components/source-list"
sourcePath: "experimental/fluidui/reference/components/source-list.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/source-list-dark.webp?theme=dark" alt="Bilah sisi berwarna lembut dengan bagian Favorit yang berisi Terbaru, Dokumen, dan Unduhan serta bagian Lokasi yang berisi Macintosh HD dan Cloud, dengan Terbaru dipilih, di samping nama pilihan tersebut" width="457" height="420">
<img src="/assets/fluidui/reference/source-list-light.webp?theme=light" alt="Bilah sisi berwarna lembut dengan bagian Favorit yang berisi Terbaru, Dokumen, dan Unduhan serta bagian Lokasi yang berisi Macintosh HD dan Cloud, dengan Terbaru dipilih, di samping nama pilihan tersebut" width="457" height="420">
</figure>

## Contoh

Berikut adalah kode yang menghasilkan gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
func sourceListExample() fluidui.Element {
	status := fluidui.NewText("Recents", fluidui.TextProps{})
	list, err := fluidui.NewSourceList("places", fluidui.SourceListProps{
		Sections: []fluidui.SourceListSection{
			{Title: "Favourites", Items: []fluidui.SourceListItem{
				{ID: "recents", Title: "Recents", Icon: lucide.Clock},
				{ID: "documents", Title: "Documents", Icon: lucide.FileText},
				{ID: "downloads", Title: "Downloads", Icon: lucide.Download},
			}},
			{Title: "Locations", Items: []fluidui.SourceListItem{
				{ID: "disk", Title: "Macintosh HD", Icon: lucide.HardDrive},
				{ID: "cloud", Title: "Cloud", Icon: lucide.Cloud},
			}},
		},
		Selected: "recents",
		OnSelect: func(id string) { status.Widget.Text = id },
	})
	if err != nil {
		return fluidui.NewText(err.Error(), fluidui.TextProps{})
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(260)},
		list.Element,
		fluidui.NewFlex(fluidui.FlexStyle{Grow: 1, Padding: fluidui.AllEdges(16)}, status))
}
```

## API

### NewSourceList

```go
func NewSourceList(id string, p SourceListProps) (*SourceList, error)
```

NewSourceList membuat bilah sisi. ID harus unik dan tidak boleh kosong.

### SourceListProps

```go
type SourceListProps struct {
	Sections []SourceListSection
	Selected string  // ID of the initially selected item; default is the first item
	Width    float64 // default 232
	// OnSelect runs on the UI goroutine after the selection changes.
	OnSelect func(id string)
}
```

SourceListProps mengonfigurasi NewSourceList.

### SourceListSection

```go
type SourceListSection struct {
	Title string
	Items []SourceListItem
}
```

SourceListSection mengelompokkan item di bawah judul kecil berwarna redup, seperti Favorit / iCloud / Lokasi di Finder.

### SourceListItem

```go
type SourceListItem struct {
	ID, Title string
	Icon      lucide.Icon
}
```

SourceListItem adalah satu tujuan dalam bagian bilah sisi.

### SourceList

```go
type SourceList struct {
	// Element is the sidebar to place in a Row. When collapsed it takes no space.
	Element Element

}
```

SourceList adalah daftar sumber bergaya macOS: permukaan bilah sisi berwarna lembut, judul bagian berwarna redup, serta baris dengan ikon biru dan pilihan bersudut membulat. Daftar ini dapat diciutkan sepenuhnya (seperti di Finder) dan ditampilkan atau disembunyikan dengan SourceListToggle.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSourceList` dengan salah satu nama di atas.
