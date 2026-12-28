---
title: "Lencana"
description: "Lencana adalah label kecil berbentuk pil yang menandai sesuatu dengan satu atau dua kata, seperti status atau jumlah. Varian menentukan tampilannya, sedangkan corak memberinya warna berdasarkan makna."
slug: "experimental/fluidui/reference/components/badge"
sourcePath: "experimental/fluidui/reference/components/badge.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/badge-dark.webp?theme=dark" alt="Deretan empat lencana, Default, Secondary, Outline, dan Destructive, di atas deretan tiga lencana bercorak: Shipped berwarna hijau, In review berwarna kuning ambar, dan Beta berwarna ungu" width="485" height="134">
<img src="/assets/fluidui/reference/badge-light.webp?theme=light" alt="Deretan empat lencana, Default, Secondary, Outline, dan Destructive, di atas deretan tiga lencana bercorak: Shipped berwarna hijau, In review berwarna kuning ambar, dan Beta berwarna ungu" width="485" height="134">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
func badgeExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter},
			fluidui.NewBadge("Default", fluidui.Default),
			fluidui.NewBadge("Secondary", fluidui.Secondary),
			fluidui.NewBadge("Outline", fluidui.Outline),
			fluidui.NewBadge("Destructive", fluidui.Destructive)),
		// A tone colours a badge by what it means, in light and dark themes alike.
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter},
			fluidui.NewBadge("Shipped", fluidui.Secondary).Tone(fluidui.ToneSuccess),
			fluidui.NewBadge("In review", fluidui.Secondary).Tone(fluidui.ToneWarning),
			fluidui.NewBadge("Beta", fluidui.Secondary).Tone(fluidui.TonePurple)))
}
```

## API

### NewBadge

```go
func NewBadge(text string, variant Variant) Element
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

### Tone

```go
type Tone string
```

Tone adalah warna bernama untuk komponen yang tidak bergantung pada Variant-nya: lencana Success, peringatan Warning, tombol alih Purple, dan teks Muted. Setiap corak memiliki nilai terang dan gelap yang dipilih dari tema aktif. Gunakan Element.Color untuk warna Anda sendiri.

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive adalah warna destruktif tema, yaitu warna yang digunakan tombol Destructive, pada setiap skin dalam mode terang dan gelap: untuk status kesalahan, seperti StatusDot milik tugas yang gagal. Tones tidak mencantumkannya karena Variant Destructive sudah memberikan tampilan tersebut pada kontrol.

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted adalah warna teks tema yang lebih redup pada setiap skin, baik dalam mode terang maupun gelap. Corak ini ditujukan untuk teks dan tipografi, serta tidak memiliki aksen yang dapat diterapkan pada kontrol.

```go
const ToneNone Tone = ""
```

```go
const TonePink Tone = "pink"
```

```go
const TonePurple Tone = "purple"
```

```go
const ToneSuccess Tone = "success"
```

```go
const ToneTeal Tone = "teal"
```

```go
const ToneWarning Tone = "warning"
```

### Element.Tone

```go
func (e Element) Tone(t Tone) Element
```

Tone mewarnai ulang elemen dengan aksen bernama: Badge, Button, Toggle, ToggleGroup, Alert, Checkbox, Switch, Radio, Slider, Progress, Text, dan Typography mendukungnya.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBadge` dengan salah satu nama di atas.
