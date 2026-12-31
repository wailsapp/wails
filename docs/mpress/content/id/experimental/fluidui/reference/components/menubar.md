---
title: "Bilah menu"
description: "Bilah menu adalah deretan menu di bagian atas aplikasi: File, Edit, View. Setiap menu membuka menu tindakan, dan setelah salah satunya terbuka, menu lainnya akan terbuka saat penunjuk atau tombol panah melewatinya."
slug: "experimental/fluidui/reference/components/menubar"
sourcePath: "experimental/fluidui/reference/components/menubar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/menubar-dark.webp?theme=dark" alt="Baris bertuliskan Tindakan terakhir: tidak ada di atas bilah menu yang berisi File, Edit, dan View, dengan menu File terbuka di bawahnya yang mencantumkan Jendela baru, Buka, sebuah pemisah, dan Keluar, masing-masing dengan pintasan" width="645" height="320">
<img src="/assets/fluidui/reference/menubar-light.webp?theme=light" alt="Baris bertuliskan Tindakan terakhir: tidak ada di atas bilah menu yang berisi File, Edit, dan View, dengan menu File terbuka di bawahnya yang mencantumkan Jendela baru, Buka, sebuah pemisah, dan Keluar, masing-masing dengan pintasan" width="645" height="320">
</figure>

## Contoh

Ini adalah kode yang menghasilkan gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada pohon jendela yang menerima nilai tersebut.

```go
func menubarExample() fluidui.Element {
	status := fluidui.NewText("Last action: none", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(420)},
		status,
		fluidui.NewMenubar(fluidui.MenubarOptions{
			Menus: []fluidui.MenubarMenu{
				{ID: "file", Label: "File", Items: []fluidui.SelectOption{
					{Value: "new", Label: "New window", Shortcut: "Ctrl+N"},
					{Value: "open", Label: "Open...", Shortcut: "Ctrl+O"},
					{Value: "sep", Kind: fluidui.MenuSeparator},
					{Value: "quit", Label: "Quit", Shortcut: "Ctrl+Q"}}},
				{ID: "edit", Label: "Edit", Items: []fluidui.SelectOption{
					{Value: "undo", Label: "Undo", Shortcut: "Ctrl+Z"}, {Value: "redo", Label: "Redo", Shortcut: "Ctrl+Shift+Z"}}},
				{ID: "view", Label: "View", Items: []fluidui.SelectOption{
					{Value: "sidebar", Label: "Sidebar", Kind: fluidui.MenuCheckbox, Checked: true}, {Value: "zoom", Label: "Zoom in"}}},
			},
			OnAction: func(value string) { status.Widget.Text = "Last action: " + value },
		}).ID("bar"))
}
```

## API

### NewMenubar

```go
func NewMenubar(options MenubarOptions) Element
```

NewMenubar adalah bilah menu aplikasi. Options.ID diganti dengan id. Gunakan Into untuk mengakses \*Menubar miliknya.

### MenubarOptions

```go
type MenubarOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Menus      []MenubarMenu
	OnAction   func(string)
	OnChange   func(MenuChange)
}
```

### MenubarMenu

```go
type MenubarMenu struct {
	ID, Label string
	Disabled  bool
	Items     []SelectOption
}
```

### Menubar

```go
type Menubar struct {
	// contains filtered or unexported fields
}
```

#### Metode

```go
func (m *Menubar) Root() *Widget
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

SelectOption memisahkan nilai yang dikirimkan ke Go dari label yang ditampilkan.

### UI.AddMenubar

```go
func (ui *UI) AddMenubar(options MenubarOptions) (*Menubar, error)
```

### UI.OpenMenu

```go
func (ui *UI) OpenMenu(id string) error
```

OpenMenu membuka menu tarik-turun. Item menggunakan penanganan papan ketik, roda gulir, dan tabrakan yang sama dengan Select; item tindakan memancarkan Click dengan string nilainya.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMenubar` dengan salah satu nama di atas.
