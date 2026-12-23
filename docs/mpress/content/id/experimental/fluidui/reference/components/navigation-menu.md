---
title: "Menu navigasi"
description: "Menu navigasi adalah bilah tautan tingkat situs; beberapa tautan akan membuka popup berisi konten yang lebih lengkap saat penunjuk diarahkan ke atasnya atau saat ditekan. Pengguna keyboard berpindah di antara tautan dan masuk ke popup menggunakan tombol panah."
slug: "experimental/fluidui/reference/components/navigation-menu"
sourcePath: "experimental/fluidui/reference/components/navigation-menu.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/navigation-menu-dark.webp?theme=dark" alt="Bilah menu dengan Panduan, Komponen, dan Catatan perubahan; popup Panduan terbuka di bawahnya dengan judul Pelajari toolkit serta dua tombol transparan, Instalasi dan Aplikasi pertama" width="574" height="316">
<img src="/assets/fluidui/reference/navigation-menu-light.webp?theme=light" alt="Bilah menu dengan Panduan, Komponen, dan Catatan perubahan; popup Panduan terbuka di bawahnya dengan judul Pelajari toolkit serta dua tombol transparan, Instalasi dan Aplikasi pertama" width="574" height="316">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di bagian mana pun dalam hierarki jendela yang menerima nilai tersebut.

```go
func navigationMenuExample() fluidui.Element {
	status := fluidui.NewText("Open a menu", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Height: fluidui.Px(300)},
		fluidui.NewNavigationMenu(fluidui.NavigationMenuOptions{
			Items: []fluidui.NavigationItem{
				// An item with Content opens a popup when it is hovered or pressed.
				{ID: "guides", Label: "Guides", Content: []fluidui.Element{
					fluidui.NewTypography("Learn the toolkit", fluidui.TypographyProps{Style: fluidui.Heading4}),
					fluidui.NewButton("Installation", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { status.Widget.Text = "Installation" }}),
					fluidui.NewButton("First app", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { status.Widget.Text = "First app" }}),
				}},
				{ID: "components", Label: "Components", Content: []fluidui.Element{
					fluidui.NewInput(fluidui.InputProps{Placeholder: "Search components"})}},
				// An item with OnClick and no Content is a plain link.
				{ID: "changelog", Label: "Changelog", OnClick: func() { status.Widget.Text = "Changelog" }},
			},
		}).ID("site-menu"),
		status)
}
```

## API

### NewNavigationMenu

```go
func NewNavigationMenu(options NavigationMenuOptions) Element
```

NewNavigationMenu adalah baris tautan dan panel. Options.ID diganti dengan id. Gunakan Into untuk mengakses \*NavigationMenu miliknya.

### NavigationMenuOptions

```go
type NavigationMenuOptions struct {
	ID, Parent   string
	Bounds       Rect
	Flex         *FlexStyle
	Items        []NavigationItem
	ContentWidth float64
}
```

### NavigationItem

```go
type NavigationItem struct {
	ID, Label string
	// Choice is copied to the trigger, for a host reading it from the Click event.
	Choice   string
	Disabled bool
	Content  []Element
	OnClick  func()
}
```

### UI.AddNavigationMenu

```go
func (ui *UI) AddNavigationMenu(options NavigationMenuOptions) (*NavigationMenu, error)
```

### NavigationMenu

```go
type NavigationMenu struct {
	// contains filtered or unexported fields
}
```

#### Metode

```go
func (n *NavigationMenu) Root() *Widget
```


Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNavigationMenu` dengan salah satu nama di atas.
