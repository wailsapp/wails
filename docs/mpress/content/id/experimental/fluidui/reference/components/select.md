---
title: "Pilihan"
description: "Kontrol pilihan menampilkan opsi yang dipilih pada tombol dan mencantumkan opsi yang tersedia dalam popup. Kontrol ini mendukung grup, ikon, dan pencarian melalui papan ketik."
slug: "experimental/fluidui/reference/components/select"
sourcePath: "experimental/fluidui/reference/components/select.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/select-dark.webp?theme=dark" alt="Kontrol pilihan yang menampilkan Pisang dengan popup terbuka di bawahnya, berisi Apel, Pisang (dicentang), Ceri, dan Anggur" width="436" height="312">
<img src="/assets/fluidui/reference/select-light.webp?theme=light" alt="Kontrol pilihan yang menampilkan Pisang dengan popup terbuka di bawahnya, berisi Apel, Pisang (dicentang), Ceri, dan Anggur" width="436" height="312">
</figure>

## Contoh

Berikut adalah kode yang menghasilkan gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di bagian mana pun dalam hierarki jendela yang menerima nilai tersebut.

```go
func selectExample() fluidui.Element {
	status := fluidui.NewText("Pick a fruit", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(260)},
		fluidui.NewSelect(fluidui.SelectProps{
			Placeholder: "Select a fruit",
			Value:       "banana",
			Options: []fluidui.SelectOption{
				{Value: "apple", Label: "Apple"},
				{Value: "banana", Label: "Banana"},
				{Value: "cherry", Label: "Cherry"},
				{Value: "grape", Label: "Grape"},
			},
			OnChange: func(fruit string) { status.Widget.Text = "You picked " + fruit },
		}).ID("fruit"),
		status)
}
```

## API

### NewSelect

```go
func NewSelect(props SelectProps) Element
```

### SelectProps

```go
type SelectProps struct {
	Value, Placeholder string
	Options            []SelectOption
	Disabled, Invalid  bool
	// PopupAnimation overrides the entrance of this select's menu.
	PopupAnimation PopupAnimation
	OnChange       func(string)
}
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

### UI.OpenSelect

```go
func (ui *UI) OpenSelect(id string) error
```

OpenSelect membuka daftar milik kontrol pilihan yang diaktifkan. PopupBounds dapat mengganti penempatan default-nya di bawah pemicu; opsi ditampilkan dalam baris setinggi 32px.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSelect` dengan salah satu nama di atas.
