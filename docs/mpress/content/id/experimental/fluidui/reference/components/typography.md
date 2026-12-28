---
title: "Tipografi"
description: "Tipografi adalah teks dengan peran tertentu: judul, paragraf pembuka, isi, kutipan, atau catatan redup. Setiap peran memiliki ukuran, ketebalan, dan warna dari skin, sehingga halaman mempertahankan ritme yang konsisten tanpa perlu memilih ukuran secara manual."
slug: "experimental/fluidui/reference/components/typography"
sourcePath: "experimental/fluidui/reference/components/typography.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/typography-dark.webp?theme=dark" alt="Judul besar, judul bagian yang lebih kecil, paragraf pembuka, teks isi, kutipan berindentasi, dan catatan redup, dari yang terbesar hingga yang terkecil" width="814" height="430">
<img src="/assets/fluidui/reference/typography-light.webp?theme=light" alt="Judul besar, judul bagian yang lebih kecil, paragraf pembuka, teks isi, kutipan berindentasi, dan catatan redup, dari yang terbesar hingga yang terkecil" width="814" height="430">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun dalam hierarki jendela yang menerima nilai tersebut.

```go
func typographyExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewTypography("Project FluidUI", fluidui.TypographyProps{Style: fluidui.Heading1}),
		fluidui.NewTypography("Getting started", fluidui.TypographyProps{Style: fluidui.Heading3}),
		fluidui.NewTypography("Build a desktop app with one codebase and a native look.", fluidui.TypographyProps{Style: fluidui.Lead}),
		fluidui.NewTypography("Typography picks the size, weight and colour for a role, so a page keeps one rhythm.", fluidui.TypographyProps{}),
		fluidui.NewTypography("Simplicity is the ultimate sophistication.", fluidui.TypographyProps{Style: fluidui.Blockquote}),
		fluidui.NewTypography("Last edited two days ago", fluidui.TypographyProps{Style: fluidui.MutedText}))
}
```

## API

### NewTypography

```go
func NewTypography(text string, props TypographyProps) Element
```

NewTypography membuat prosa yang dibungkus sebagai leaf tata letak retained. BindText menampilkan Ref, sedangkan Tone mengubah warnanya. Gunakan Input atau Textarea jika pengguna perlu mengedit dan memilih teks.

### TypographyProps

```go
type TypographyProps struct{ Style TypographyStyle }
```

TypographyProps memilih perlakuan teks semantik. Teks dibungkus sesuai lebar yang dialokasikan dan tinggi hasil pengukurannya diperhitungkan dalam tata letak flex.

### TypographyStyle

```go
type TypographyStyle string
```

```go
const (
	Paragraph  TypographyStyle = ""
	Heading1   TypographyStyle = "h1"
	Heading2   TypographyStyle = "h2"
	Heading3   TypographyStyle = "h3"
	Heading4   TypographyStyle = "h4"
	Lead       TypographyStyle = "lead"
	SmallText  TypographyStyle = "small"
	MutedText  TypographyStyle = "muted"
	Blockquote TypographyStyle = "blockquote"
	InlineCode TypographyStyle = "code"
	CodeBlock  TypographyStyle = "pre"
)
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTypography` dengan salah satu nama di atas.
