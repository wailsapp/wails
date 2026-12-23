---
title: "Tombol"
description: "Tombol menjalankan tindakan saat ditekan dengan penunjuk, Enter, atau Spasi. Tombol tersedia dalam enam varian, dapat memuat ikon, dan dapat hanya berupa ikon."
slug: "experimental/fluidui/reference/components/button"
sourcePath: "experimental/fluidui/reference/components/button.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/button-dark.webp?theme=dark" alt="Tujuh tombol: Default, Secondary, Outline, Ghost, Destructive, Link yang ditampilkan sebagai teks berwarna, dan Disabled yang diredupkan, kemudian satu baris tombol dengan ikon, serta satu baris teks yang menyatakan berapa kali salah satu tombol ditekan" width="772" height="270">
<img src="/assets/fluidui/reference/button-light.webp?theme=light" alt="Tujuh tombol: Default, Secondary, Outline, Ghost, Destructive, Link yang ditampilkan sebagai teks berwarna, dan Disabled yang diredupkan, kemudian satu baris tombol dengan ikon, serta satu baris teks yang menyatakan berapa kali salah satu tombol ditekan" width="772" height="270">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
func buttonExample() fluidui.Element {
	presses := 0
	status := fluidui.NewText("Press any button", fluidui.TextProps{})
	press := func() {
		presses++
		status.Widget.Text = fmt.Sprintf("Pressed %d times", presses)
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("Default", fluidui.ButtonProps{OnClick: press}),
			fluidui.NewButton("Secondary", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: press}),
			fluidui.NewButton("Outline", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: press}),
			fluidui.NewButton("Ghost", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: press}),
			fluidui.NewButton("Destructive", fluidui.ButtonProps{Variant: fluidui.Destructive, OnClick: press}),
			fluidui.NewButton("Link", fluidui.ButtonProps{Variant: fluidui.Link, OnClick: press}),
			fluidui.NewButton("Disabled", fluidui.ButtonProps{Disabled: true})),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("Download", fluidui.ButtonProps{Icons: fluidui.IconSlots{Leading: lucide.Download}, OnClick: press}),
			fluidui.NewButton("Next", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Trailing: lucide.ChevronRight}, OnClick: press}),
			// An icon-only button keeps its text as its tooltip and accessible name.
			fluidui.NewButton("Add", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Plus}, IconOnly: true, OnClick: press})),
		status)
}
```

## API

### NewButton

```go
func NewButton(text string, props ButtonProps) Element
```

NewButton adalah tombol berlabel teks yang menjalankan props.OnClick saat ditekan dengan penunjuk, Enter, atau Spasi. Jika IconOnly digunakan, text menjadi tooltip dan nama yang dibacakan oleh pembaca layar.

### ButtonProps

```go
type ButtonProps struct {
	Variant  Variant
	Disabled bool
	// Icons place Lucide icons before and/or after the label.
	Icons IconSlots
	// IconOnly shows the icon and not the label, on a square button. The label is still
	// its name: the tooltip and what a screen reader says.
	IconOnly             bool
	Trigger, CloseTarget string
	OnClick              func()
}
```

ButtonProps mengonfigurasi tindakan. Trigger membuka overlay atau mengalihkan status komponen yang dapat diciutkan; CloseTarget menutup overlay. OnClick dijalankan setelah aktivasi.

### Variant

```go
type Variant string
```

Variant memilih tampilan kontrol. Nilai nolnya setara dengan Default.

```go
const (
	Default     Variant = "default"
	Secondary   Variant = "secondary"
	Outline     Variant = "outline"
	Destructive Variant = "destructive"
	Ghost       Variant = "ghost"
	Link        Variant = "link"
	// Line is the underlined style of tabs.
	Line Variant = "line"
)
```

### IconSlots

```go
type IconSlots struct {
	Leading, Trailing lucide.Icon
	Options           IconOptions
	// contains filtered or unexported fields
}
```

IconSlots menyusun ikon Lucide sebelum dan sesudah teks komponen. Ini adalah cara yang disarankan untuk menempatkan ikon dalam komponen: ikon bertipe lucide.Icon dan diperiksa saat kode dikompilasi. Element.Icon(name) melakukan hal yang sama berdasarkan nama string, sedangkan NewIcon membuat ikon yang berdiri sendiri. Komponen mengatur ukuran, jarak, warna status, dan opasitas saat dinonaktifkan. Untuk kontrol yang hanya menampilkan ikonnya, tetapkan IconOnly pada ButtonProps atau ToggleProps. Options mengganti warna atau goresan ikon, bukan tampilan label. Ikon bertipe memerlukan GPU IconBackend, sama seperti Renderer.DrawIcon.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewButton` dengan salah satu nama di atas.
