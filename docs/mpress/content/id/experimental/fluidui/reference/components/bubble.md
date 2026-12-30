---
title: "Gelembung"
description: "Gelembung adalah bentuk membulat yang mengelilingi pesan chat. Gelembung tersedia dalam beberapa varian, berada di salah satu ujung baris, dan dapat memuat reaksi yang diaktifkan atau dinonaktifkan oleh pengguna."
slug: "experimental/fluidui/reference/components/bubble"
sourcePath: "experimental/fluidui/reference/components/bubble.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/bubble-dark.webp?theme=dark" alt="Gelembung pesan masuk bertuliskan Makan siang pukul dua belas, dan gelembung pesan terkirim di sebelah kanan dengan reaksi Suka yang menampilkan jumlah 2" width="828" height="281">
<img src="/assets/fluidui/reference/bubble-light.webp?theme=light" alt="Gelembung pesan masuk bertuliskan Makan siang pukul dua belas, dan gelembung pesan terkirim di sebelah kanan dengan reaksi Suka yang menampilkan jumlah 2" width="828" height="281">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada pohon jendela yang menerima nilai tersebut.

```go
func bubbleExample() fluidui.Element {
	status := fluidui.NewText("React to a message", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewBubble("Lunch at noon?", fluidui.BubbleProps{Variant: fluidui.BubbleSecondary}),
		fluidui.NewBubble("Sounds good, see you there.", fluidui.BubbleProps{
			End: true,
			Reactions: []fluidui.BubbleReaction{
				{Label: "Like", Count: 2, OnChange: func(on bool) { status.Widget.Text = fmt.Sprintf("Liked: %t", on) }},
			},
		}),
		status)
}
```

## API

### NewBubble

```go
func NewBubble(text string, props BubbleProps, children ...Element) Element
```

### BubbleProps

```go
type BubbleProps struct {
	Variant   BubbleVariant
	End       bool
	Reactions []BubbleReaction
}
```

### BubbleVariant

```go
type BubbleVariant string
```

```go
const (
	BubblePrimary     BubbleVariant = ""
	BubbleSecondary   BubbleVariant = "secondary"
	BubbleMuted       BubbleVariant = "muted"
	BubbleTinted      BubbleVariant = "tinted"
	BubbleOutline     BubbleVariant = "outline"
	BubbleGhost       BubbleVariant = "ghost"
	BubbleDestructive BubbleVariant = "destructive"
)
```

### BubbleReaction

```go
type BubbleReaction struct {
	Label    string
	Count    int
	Selected bool
	OnChange func(bool)
}
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBubble` dengan salah satu nama di atas.
