---
title: "Menu konteks"
description: "Menu konteks terbuka di lokasi pengguna mengklik kanan, atau melalui papan ketik dengan Shift+F10, dan menyediakan tindakan untuk objek di bawah penunjuk. Menu ini menerima opsi yang sama seperti menu tarik-turun."
slug: "experimental/fluidui/reference/components/context-menu"
sourcePath: "experimental/fluidui/reference/components/context-menu.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/context-menu-dark.webp?theme=dark" alt="Baris file bernama Quarterly report.pdf dengan menu terbuka di sebelahnya yang mencantumkan Buka, Ganti nama, pemisah, dan Pindahkan ke sampah berwarna merah" width="639" height="260">
<img src="/assets/fluidui/reference/context-menu-light.webp?theme=light" alt="Baris file bernama Quarterly report.pdf dengan menu terbuka di sebelahnya yang mencantumkan Buka, Ganti nama, pemisah, dan Pindahkan ke sampah berwarna merah" width="639" height="260">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada pohon jendela yang menerima nilai tersebut.

```go
func contextMenuExample() fluidui.Element {
	status := fluidui.NewText("Right-click the file", fluidui.TextProps{})
	file := fluidui.NewContextMenu(fluidui.ContextMenuProps{
		Options: []fluidui.SelectOption{
			{Value: "open", Label: "Open", Shortcut: "Enter"},
			{Value: "rename", Label: "Rename", Shortcut: "F2"},
			{Value: "sep", Kind: fluidui.MenuSeparator},
			{Value: "delete", Label: "Move to trash", Variant: fluidui.Destructive},
		},
		OnAction: func(value string) { status.Widget.Text = "Chose " + value },
	}, fluidui.NewItem("Quarterly report.pdf", fluidui.ItemProps{Description: "2.4 MB, edited yesterday", Variant: fluidui.Outline})).ID("file").
		WithWidth(fluidui.Px(320))
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart}, file, status)
}
```

## API

### NewContextMenu

```go
func NewContextMenu(props ContextMenuProps, children ...Element) Element
```

### ContextMenuProps

```go
type ContextMenuProps = DropdownMenuProps
```

### SelectOption

```go
type SelectOption struct {
	Value, Label string
	// Icons occupies the label row; selection marks, shortcuts and submenu arrows retain their own slots.
	Icons    IconSlots
	Disabled bool
	Kind     MenuItemKind
	Checked  bool
	Group    string
	Variant  Variant
	// Children turn an action into a submenu trigger. Values are unique across
	// the whole menu tree so Click and Change identify a single item.
	Children     []SelectOption
	SubmenuWidth float64
	Shortcut     string
	Inset        bool
}
```

SelectOption memisahkan nilai yang dikirim ke Go dari label yang ditampilkan.

### UI.OpenContextMenu

```go
func (ui *UI) OpenContextMenu(id string, x, y float64) error
```

OpenContextMenu membuka menu pada suatu titik di area pandang, dalam piksel logis. Menu mengutamakan posisi di sebelah kanan titik tersebut dan berbalik arah atau bergeser agar tetap berada di dalam area pandang.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewContextMenu` dengan salah satu nama di atas.
