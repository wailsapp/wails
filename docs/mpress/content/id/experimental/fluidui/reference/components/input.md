---
title: "Input"
description: "Input adalah bidang teks satu baris. Komponen ini melaporkan setiap perubahan, dapat menampilkan teks contoh, dan dapat ditandai sebagai tidak valid."
slug: "experimental/fluidui/reference/components/input"
sourcePath: "experimental/fluidui/reference/components/input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-dark.webp?theme=dark" alt="Input teks berlabel Nama Anda dengan teks contoh Ada Lovelace, baris sapaan di bawahnya, dan input berlabel Email yang berisi ada@example dengan garis tepi merah sebagai penanda bahwa input tersebut tidak valid" width="503" height="268">
<img src="/assets/fluidui/reference/input-light.webp?theme=light" alt="Input teks berlabel Nama Anda dengan teks contoh Ada Lovelace, baris sapaan di bawahnya, dan input berlabel Email yang berisi ada@example dengan garis tepi merah sebagai penanda bahwa input tersebut tidak valid" width="503" height="268">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana saja dalam hierarki jendela yang menerima nilai tersebut.

```go
func inputExample() fluidui.Element {
	greeting := fluidui.NewText("Hello, stranger!", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(320)},
		fluidui.NewLabel("Your name").For("name"),
		fluidui.NewInput(fluidui.InputProps{
			Placeholder: "Ada Lovelace",
			OnChange: func(name string) {
				if name == "" {
					name = "stranger"
				}
				greeting.Widget.Text = "Hello, " + name + "!"
			},
		}).ID("name"),
		greeting,
		fluidui.NewLabel("Email").For("email"),
		// Invalid marks the value as wrong with a red outline.
		fluidui.NewInput(fluidui.InputProps{Value: "ada@example", Invalid: true}).ID("email"))
}
```

## API

### NewInput

```go
func NewInput(props InputProps) Element
```

### InputProps

```go
type InputProps struct {
	Value, Placeholder string
	Disabled, Invalid  bool
	// Resizable adds a drag grip so users can change a Textarea's height.
	// Textareas are fixed-size by default; Inputs ignore it.
	Resizable bool
	// LineNumbers adds a gutter to a Textarea. Wrapped continuations share the
	// source line's number; Inputs ignore this option.
	LineNumbers        bool
	OnChange, OnCommit func(string)
}
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInput` dengan salah satu nama di atas.
