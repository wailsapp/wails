---
title: "Geser dan zoom"
description: "Kanvas geser dan zoom adalah area tanpa batas untuk widget biasa. Roda mouse atau gerakan mencubit melakukan zoom di sekitar penunjuk, sedangkan menyeret latar belakang menggeser kanvas, dengan latar belakang bertitik yang ikut bergerak."
slug: "experimental/fluidui/reference/components/pan-zoom"
sourcePath: "experimental/fluidui/reference/components/pan-zoom.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pan-zoom-dark.webp?theme=dark" alt="Kanvas bertitik yang memuat kartu berjudul Launch poster, dengan sebaris teks yang meminta pembaca menggulir untuk melakukan zoom dan menyeret latar belakang untuk menggeser kanvas" width="798" height="394">
<img src="/assets/fluidui/reference/pan-zoom-light.webp?theme=light" alt="Kanvas bertitik yang memuat kartu berjudul Launch poster, dengan sebaris teks yang meminta pembaca menggulir untuk melakukan zoom dan menyeret latar belakang untuk menggeser kanvas" width="798" height="394">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
func panZoomExample() fluidui.Element {
	var surface *fluidui.PanZoom
	canvas := fluidui.NewPanZoom(fluidui.PanZoomOptions{
		Viewport: flow.Viewport{X: 40, Y: 30, Zoom: 1},
		MinZoom:  0.25,
		MaxZoom:  4,
	}).Into(&surface).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(260)})
	// The content is an ordinary widget tree; the viewport moves and scales it.
	poster := fluidui.NewCard(fluidui.CardProps{Layout: &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(16), Width: fluidui.Px(280)}},
		fluidui.NewTypography("Launch poster", fluidui.TypographyProps{Style: fluidui.Heading4}),
		fluidui.NewText("Scroll to zoom, drag the background to pan.", fluidui.TextProps{})).ID("poster")
	poster.Widget.Transform = surface.ContentTransform()
	surface.SetContent("poster")
	return canvas.WithChildren(poster)
}
```

## API

### NewPanZoom

```go
func NewPanZoom(options PanZoomOptions) Element
```

### PanZoomOptions

```go
type PanZoomOptions struct {
	ID, Parent       string
	Bounds           Rect
	Viewport         flow.Viewport
	MinZoom, MaxZoom float64 // Default to the flow canvas's.
	Background       FlowBackground
	BackgroundGap    float64
	// Paint draws over the background and under the content, in the canvas's bounds.
	Paint func(*Renderer, Rect)
	// OnViewportChange reports every change, a gesture's or a call's.
	OnViewportChange func(flow.Viewport)
}
```

PanZoomOptions mengonfigurasi PanZoom. Viewport bernilai nol dimulai pada tingkat zoom 1.

### UI.AddPanZoom

```go
func (ui *UI) AddPanZoom(options PanZoomOptions) (*PanZoom, error)
```

### PanZoom

```go
type PanZoom struct {
	// contains filtered or unexported fields
}
```

PanZoom adalah kanvas tanpa batas untuk widget biasa, yang digerakkan dan diskalakan oleh flow.Viewport. Bagi konten berupa pohon widget, perannya sama seperti Flow bagi node-nodenya: roda mouse atau gerakan mencubit melakukan zoom di sekitar penunjuk, gerakan dua jari pada trackpad dan penyeretan ruang kosong menggeser kanvas, dan latar belakang ikut bergerak. Flow dan PanZoom berbagi viewport, arti tindakan roda mouse, kurvanya, dan latar belakangnya.

Tambahkan konten sebagai anak Root dan beri nama dengan SetContent. Semua metode harus dijalankan pada goroutine UI.

#### Metode

```go
func (p *PanZoom) ContentTransform() *Transform
```

ContentTransform adalah transformasi yang diberikan viewport kepada konten, untuk pohon yang sedang dibuat dan belum didaftarkan.

```go
func (p *PanZoom) Fit(bounds flow.Rect, maxZoom, padding float64)
```

Fit menempatkan sebuah persegi panjang kanvas di tengah, dengan zoom tidak melebihi maxZoom. padding adalah bagian dari kanvas yang dibiarkan kosong pada setiap sisi.

```go
func (p *PanZoom) Root() *Widget
```

```go
func (p *PanZoom) SetBackground(background FlowBackground)
```

SetBackground mengubah pola. FlowBackgroundNone membiarkan kanvas tanpa pola.

```go
func (p *PanZoom) SetContent(id string)
```

SetContent menetapkan anak yang digerakkan oleh viewport.

```go
func (p *PanZoom) SetContentOrigin(x, y float64)
```

SetContentOrigin menetapkan titik konten, dalam satuan pikselnya sendiri, yang berada pada 0,0 kanvas, untuk konten yang memiliki sesuatu di sekitar titik yang menjadi pusat viewport.

```go
func (p *PanZoom) SetGestures(on bool)
```

SetGestures mengaktifkan atau menonaktifkan roda mouse dan penyeretan. Saat keduanya dinonaktifkan, konten menangani roda mousenya sendiri dan kanvas tetap di tempatnya.

```go
func (p *PanZoom) SetGrab(on bool)
```

SetGrab membuat penekanan di mana pun pada kanvas menggeser kanvas, termasuk di atas kontennya: perilaku yang biasanya dimaksud dengan menahan Space. Jika dinonaktifkan, metode ini mengakhiri penyeretan yang sedang berlangsung.

```go
func (p *PanZoom) SetViewport(view flow.Viewport)
```

SetViewport memindahkan kanvas dalam batas zoom.

```go
func (p *PanZoom) Viewport() flow.Viewport
```

Viewport menunjukkan posisi kanvas. Sebuah titik pada viewport dipetakan ke koordinat widget itu sendiri dengan screen = point\*Zoom + (X, Y).

```go
func (p *PanZoom) ZoomAt(x, y, zoom float64)
```

ZoomAt melakukan zoom sambil mempertahankan titik pada x, y dalam koordinat widget itu sendiri agar tetap di tempatnya.

```go
func (p *PanZoom) ZoomBy(factor float64)
```

ZoomBy melakukan zoom di sekitar tengah kanvas.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPanZoom` dengan salah satu nama di atas.
