---
title: "Perintah"
description: "Palet perintah adalah kotak pencarian untuk daftar tindakan. Teks yang diketik memfilter daftar, tombol panah menelusurinya, dan Enter menjalankan tindakan yang dipilih."
slug: "experimental/fluidui/reference/components/command"
sourcePath: "experimental/fluidui/reference/components/command.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/command-dark.webp?theme=dark" alt="Palet perintah dengan kotak pencarian bertuliskan Ketik perintah atau cari, serta dua grup tindakan, File dan Tampilan, dengan pintasan papan ketik pada setiap tindakan" width="644" height="567">
<img src="/assets/fluidui/reference/command-light.webp?theme=light" alt="Palet perintah dengan kotak pencarian bertuliskan Ketik perintah atau cari, serta dua grup tindakan, File dan Tampilan, dengan pintasan papan ketik pada setiap tindakan" width="644" height="567">
</figure>

## Contoh

Berikut adalah kode yang menghasilkan gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun struktur jendela menerima nilai tersebut.

```go
func commandExample() fluidui.Element {
	status := fluidui.NewText("Type to search, Enter to run", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewCommand(fluidui.CommandProps{
			Options: fluidui.CommandOptions{
				Placeholder: "Type a command or search...",
				EmptyText:   "No results found.",
				Groups: []fluidui.CommandGroup{
					{ID: "file", Heading: "File"},
					{ID: "view", Heading: "View", SeparatorBefore: true},
				},
				Items: []fluidui.CommandItem{
					{ID: "new", Text: "New file", Group: "file", Shortcut: "Ctrl+N"},
					{ID: "open", Text: "Open folder", Group: "file", Shortcut: "Ctrl+O"},
					{ID: "save", Text: "Save all", Group: "file", Shortcut: "Ctrl+Shift+S"},
					{ID: "sidebar", Text: "Toggle sidebar", Group: "view", Shortcut: "Ctrl+B"},
					{ID: "zoom", Text: "Zoom in", Group: "view", Keywords: []string{"bigger"}},
				},
			},
			OnSelect: func(selection fluidui.CommandSelection) { status.Widget.Text = "Ran " + selection.Text },
		}).WithWidth(fluidui.Px(420)),
		status)
}
```

## API

### NewCommand

```go
func NewCommand(props CommandProps) Element
```

### CommandProps

```go
type CommandProps struct {
	Options  CommandOptions
	Disabled bool
	OnChange func(CommandState)
	OnSelect func(CommandSelection)
}
```

### CommandOptions

```go
type CommandOptions struct {
	Items                                       []CommandItem
	Groups                                      []CommandGroup
	Query, Selected, Placeholder, EmptyText     string
	Loop, DisableFiltering                      bool
	DisablePointerSelection, DisableVimBindings bool
	Filter                                      func(value, search string, keywords []string) float64
	// contains filtered or unexported fields
}
```

CommandOptions mengonfigurasi daftar tindakan yang dapat dicari. Turunan InputKind yang dihasilkannya, ID+"::input", memiliki fokus papan ketik dan mendukung API pengeditan teks serta papan klip standar. Selected adalah ID item. Query dan Selected dapat diubah dengan SetCommandQuery dan SetCommandSelected. Filter mengembalikan skor positif untuk kecocokan (skor lebih tinggi diurutkan lebih dahulu); nil menggunakan pemberi skor fuzzy bawaan cmdk. DisableFiltering menampilkan setiap item sesuai urutan deklarasi.

### CommandItem

```go
type CommandItem struct {
	ID, Text, Value, Group, Icon, Shortcut string
	Icons                                  IconSlots
	Keywords                               []string
	Disabled                               bool
	// PaintIcon draws custom content in the 16px icon slot. When present it
	// takes precedence over Icons.Leading and Icon and inherits clipping and opacity.
	PaintIcon func(*Renderer, Rect)
}
```

CommandItem adalah tindakan dalam menu perintah. ID harus unik dalam menunya. Nilai default Value adalah Text; Keywords merupakan alias pencarian tambahan. Group menentukan ID CommandGroup, atau dikosongkan untuk tindakan tanpa grup. Shortcut adalah petunjuk visual, bukan pintasan papan ketik global yang didaftarkan secara otomatis.

### CommandGroup

```go
type CommandGroup struct {
	ID, Heading     string
	SeparatorBefore bool
}
```

CommandGroup menyediakan judul dan pemisah opsional sebelum grup. Saat tidak ada kueri, grup mempertahankan urutan deklarasi; selama pemfilteran, grup diperingkat berdasarkan itemnya dengan kecocokan terbaik. Pemisah disembunyikan selama pemfilteran.

### CommandSelection

```go
type CommandSelection struct {
	ID, Value, Text, Query string
}
```

CommandSelection dipancarkan bersama Commit ketika Enter ditekan atau klik pada item selesai. Sekadar memindahkan hasil aktif atau mengedit kueri tidak akan menjalankan tindakan.

### CommandState

```go
type CommandState struct {
	Query, Selected string
	VisibleIDs      []string
}
```

CommandState dipancarkan bersama Change ketika kueri atau hasil aktif berubah. VisibleIDs adalah salinan dalam urutan tampilan; hasil yang dinonaktifkan tetap terlihat.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCommand` dengan salah satu nama di atas.
