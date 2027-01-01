---
title: "Dapat Diciutkan"
description: "Komponen yang dapat diciutkan menampilkan atau menyembunyikan satu bagian konten saat pemicunya ditekan. Konten tersebut mempertahankan statusnya, seperti teks yang telah diketik, ketika disembunyikan."
slug: "experimental/fluidui/reference/components/collapsible"
sourcePath: "experimental/fluidui/reference/components/collapsible.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/collapsible-dark.webp?theme=dark" alt="Tombol bergaris tepi berlabel Tampilkan file yang diubah dengan ikon perluas, dan di bawahnya terdapat daftar terbuka berisi tiga nama file" width="308" height="214">
<img src="/assets/fluidui/reference/collapsible-light.webp?theme=light" alt="Tombol bergaris tepi berlabel Tampilkan file yang diubah dengan ikon perluas, dan di bawahnya terdapat daftar terbuka berisi tiga nama file" width="308" height="214">
</figure>

## Contoh

Berikut adalah kode yang menghasilkan gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun dalam hierarki jendela yang menerima nilai tersebut.

```go
func collapsibleExample() fluidui.Element {
	return fluidui.NewCollapsible(fluidui.CollapsibleProps{Open: true},
		fluidui.NewButton("Show changed files", fluidui.ButtonProps{
			Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.ChevronsUpDown}, Trigger: "repo-files",
		}).WithFlex(fluidui.FlexStyle{AlignSelf: fluidui.AlignStart}),
		// The content keeps its state while it is closed.
		fluidui.NewCollapsibleContent(
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6, Padding: fluidui.AllEdges(8)},
				fluidui.NewText("README.md", fluidui.TextProps{}),
				fluidui.NewText("docs/install.md", fluidui.TextProps{}),
				fluidui.NewText("cmd/server/main.go", fluidui.TextProps{})))).ID("repo-files")
}
```

## API

### NewCollapsible

```go
func NewCollapsible(props CollapsibleProps, children ...Element) Element
```

### NewCollapsibleContent

```go
func NewCollapsibleContent(children ...Element) Element
```

### CollapsibleProps

```go
type CollapsibleProps struct {
	Open         bool
	OnOpenChange func(bool)
}
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCollapsible` dengan salah satu nama di atas.
