---
title: "Tooltip"
description: "Tooltip adalah petunjuk singkat yang muncul di samping kontrol saat penunjuk berhenti di atasnya atau kontrol tersebut menerima fokus papan ketik. Setiap elemen dapat memiliki tooltip dengan WithTooltip, sedangkan WithTooltipOptions mengatur sisi, perataan, dan lebarnya."
slug: "experimental/fluidui/reference/components/tooltip"
sourcePath: "experimental/fluidui/reference/components/tooltip.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/tooltip-dark.webp?theme=dark" alt="Tombol Save dengan petunjuk kecil di bawahnya yang diratakan ke tepi kirinya dan bertuliskan Save the document (Ctrl+S), di samping tombol Share" width="313" height="151">
<img src="/assets/fluidui/reference/tooltip-light.webp?theme=light" alt="Tombol Save dengan petunjuk kecil di bawahnya yang diratakan ke tepi kirinya dan bertuliskan Save the document (Ctrl+S), di samping tombol Share" width="313" height="151">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada pohon jendela yang menerima nilai tersebut.

```go
func tooltipExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		// Any element can have a tooltip. It shows on hover, and at once on keyboard focus.
		fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline}).ID("save").
			WithTooltip("Save the document (Ctrl+S)").
			WithTooltipOptions(fluidui.TooltipOptions{Side: fluidui.HoverBottom, Align: fluidui.HoverStart}),
		fluidui.NewButton("Share", fluidui.ButtonProps{Variant: fluidui.Outline}).
			WithTooltip("Anyone with the link can view").
			WithTooltipOptions(fluidui.TooltipOptions{MaxWidth: 160}))
}
```

## API

### Element.WithTooltip

```go
func (e Element) WithTooltip(text string) Element
```

WithTooltip menambahkan tooltip ke widget akar elemen.

### Element.WithTooltipOptions

```go
func (e Element) WithTooltipOptions(options TooltipOptions) Element
```

WithTooltipOptions mengonfigurasi penempatan, penundaan, dan perilaku saat penunjuk berada di atas WithTooltip.

### TooltipOptions

```go
type TooltipOptions struct {
	Side              TooltipSide
	Align             TooltipAlign
	SideOffset        float64
	AlignOffset       float64
	CollisionPadding  float64
	DisableCollisions bool
	// MaxWidth limits the content's border-box width in logical pixels. Zero
	// preserves the natural width. A positive limit also fits the viewport.
	MaxWidth float64
	// OpenDelay overrides UI.TooltipTiming.OpenDelay; nil inherits it.
	OpenDelay *time.Duration
	// DisableHoverableContent closes the tooltip when the pointer leaves its trigger.
	DisableHoverableContent bool
}
```

TooltipOptions mengontrol tooltip yang dilampirkan. Nilai default mengikuti Australis: sisi atas, rata tengah, offset sisi nol, dan penanganan benturan dengan viewport diaktifkan. Panah berukuran 10px yang telah diukur ditambahkan ke SideOffset. Start/end mengikuti arah teks pemicu. Lebar dan tinggi TooltipBounds positif yang ditetapkan secara eksplisit mempertahankan penempatan manual.

### TooltipTiming

```go
type TooltipTiming struct {
	OpenDelay time.Duration
	SkipDelay time.Duration
}
```

TooltipTiming mengonfigurasi semua tooltip yang dilampirkan dalam sebuah UI. Nilai default OpenDelay adalah nol (Australis). NewUI menggunakan SkipDelay sebesar 300ms: setelah sebuah tooltip ditutup, mengarahkan penunjuk ke pemicu lain dalam interval tersebut akan langsung membukanya. Nilai nol menonaktifkan pelewatan penundaan. Fokus papan ketik selalu langsung membuka tooltip. Durasi negatif diperlakukan sebagai nol.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui Element.WithTooltip` dengan salah satu nama di atas.
