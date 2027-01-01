---
title: "Tombol alih"
description: "Tombol alih adalah tombol yang tetap ditekan hingga ditekan kembali. Tombol ini cocok untuk pilihan aktif atau nonaktif, seperti teks tebal, dan melaporkan setiap perubahan."
slug: "experimental/fluidui/reference/components/toggle"
sourcePath: "experimental/fluidui/reference/components/toggle.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toggle-dark.webp?theme=dark" alt="Tiga tombol alih berbingkai dalam satu baris: Tebal, Miring (ditekan), dan Garis Bawah yang hanya menampilkan ikon, di atas baris yang menyatakan bahwa Tebal nonaktif" width="368" height="137">
<img src="/assets/fluidui/reference/toggle-light.webp?theme=light" alt="Tiga tombol alih berbingkai dalam satu baris: Tebal, Miring (ditekan), dan Garis Bawah yang hanya menampilkan ikon, di atas baris yang menyatakan bahwa Tebal nonaktif" width="368" height="137">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
func toggleExample() fluidui.Element {
	status := fluidui.NewText("Bold is off", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
			fluidui.NewToggle("Bold", fluidui.ToggleProps{
				Variant: fluidui.Outline,
				Icons:   fluidui.IconSlots{Leading: lucide.Bold},
				OnChange: func(on bool) {
					if on {
						status.Widget.Text = "Bold is on"
					} else {
						status.Widget.Text = "Bold is off"
					}
				},
			}),
			fluidui.NewToggle("Italic", fluidui.ToggleProps{Variant: fluidui.Outline, Pressed: true, Icons: fluidui.IconSlots{Leading: lucide.Italic}}),
			fluidui.NewToggle("Underline", fluidui.ToggleProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Underline}, IconOnly: true})),
		status)
}
```

## API

### NewToggle

```go
func NewToggle(text string, props ToggleProps) Element
```

### ToggleProps

```go
type ToggleProps struct {
	Pressed, Disabled bool
	Variant           Variant
	// Icons place Lucide icons before and/or after the label.
	Icons IconSlots
	// IconOnly shows the icon and not the label, on a square toggle. The label is still
	// its name: the tooltip and what a screen reader says.
	IconOnly bool
	OnChange func(bool)
}
```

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

IconSlots menyusun ikon Lucide sebelum dan sesudah teks komponen. Ini adalah cara yang disarankan untuk menempatkan ikon dalam komponen: ikon tersebut berupa nilai lucide.Icon bertipe yang diperiksa saat kode dikompilasi. Element.Icon(name) melakukan hal yang sama berdasarkan nama string, sedangkan NewIcon membuat ikon yang berdiri sendiri. Komponen mengatur ukuran, jarak, warna status, dan opasitas saat dinonaktifkan. Untuk kontrol yang hanya menampilkan ikonnya, tetapkan IconOnly pada ButtonProps atau ToggleProps. Options mengganti warna atau goresan ikon, bukan tampilan label. Ikon bertipe memerlukan GPU IconBackend, sama seperti Renderer.DrawIcon.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToggle` dengan salah satu nama di atas.
