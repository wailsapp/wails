---
title: "Area teks"
description: "Area teks adalah bidang teks multibaris. Area ini akan bergulir saat teks melebihi ukurannya dan dapat memungkinkan pengguna menyeret sudutnya untuk mengubah ukurannya."
slug: "experimental/fluidui/reference/components/textarea"
sourcePath: "experimental/fluidui/reference/components/textarea.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/textarea-dark.webp?theme=dark" alt="Area teks berlabel Pesan dengan teks placeholder dan sudut pengubah ukuran, serta baris bertuliskan 0 karakter di bawahnya" width="588" height="274">
<img src="/assets/fluidui/reference/textarea-light.webp?theme=light" alt="Area teks berlabel Pesan dengan teks placeholder dan sudut pengubah ukuran, serta baris bertuliskan 0 karakter di bawahnya" width="588" height="274">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di bagian mana pun pada pohon jendela yang menerima nilai tersebut.

```go
func textareaExample() fluidui.Element {
	count := fluidui.NewText("0 characters", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(380)},
		fluidui.NewLabel("Message").For("message"),
		fluidui.NewTextarea(fluidui.TextareaProps{
			Placeholder: "Tell us what you think",
			Resizable:   true,
			OnChange: func(text string) {
				count.Widget.Text = fmt.Sprintf("%d characters", len([]rune(text)))
			},
		}).ID("message").WithHeight(fluidui.Px(110)),
		count)
}
```

## API

### NewTextarea

```go
func NewTextarea(props TextareaProps) Element
```

### TextareaProps

```go
type TextareaProps = InputProps
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTextarea` dengan salah satu nama di atas.
