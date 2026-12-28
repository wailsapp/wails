---
title: "Area gulir"
description: "Area gulir menyediakan viewport bergulir untuk konten yang lebih besar daripada kotaknya, lengkap dengan bilah gulir serta dukungan pengguliran menggunakan roda tetikus, sentuhan, dan papan ketik. Area ini melaporkan offset-nya dan dapat diperintahkan untuk menggulir ke posisi tertentu."
slug: "experimental/fluidui/reference/components/scroll-area"
sourcePath: "experimental/fluidui/reference/components/scroll-area.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/scroll-area-dark.webp?theme=dark" alt="Kotak bergaris tepi yang menampilkan daftar versi dari 2.30.0 ke bawah, terpotong di bagian bawah kotak dan dilengkapi bilah gulir, di atas baris yang meminta pengguna menggulir daftar" width="828" height="345">
<img src="/assets/fluidui/reference/scroll-area-light.webp?theme=light" alt="Kotak bergaris tepi yang menampilkan daftar versi dari 2.30.0 ke bawah, terpotong di bagian bawah kotak dan dilengkapi bilah gulir, di atas baris yang meminta pengguna menggulir daftar" width="828" height="345">
</figure>

## Contoh

Berikut adalah kode yang menghasilkan gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun struktur sebuah jendela menerimanya.

```go
func scrollAreaExample() fluidui.Element {
	status := fluidui.NewText("Scroll the list", fluidui.TextProps{})
	list := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 4, Padding: fluidui.AllEdges(8)})
	for i := range 30 {
		list = list.WithChildren(fluidui.NewText(fmt.Sprintf("Version 2.%d.0", 30-i), fluidui.TextProps{}).ID(fmt.Sprintf("version-%d", i)))
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewScrollArea(fluidui.ScrollAreaProps{
			Variant:  fluidui.Outline,
			OnScroll: func(offset fluidui.ScrollOffset) { status.Widget.Text = fmt.Sprintf("Scrolled %.0f px", offset.Y) },
		}, list).ID("changelog").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(180)}),
		status)
}
```

## API

### NewScrollArea

```go
func NewScrollArea(props ScrollAreaProps, children ...Element) Element
```

NewScrollArea dimulai dengan viewport berukuran 300x200; gunakan WithBounds/WithFlex untuk mengatur ukurannya. Dimensi konten dapat dihilangkan jika ditentukan oleh elemen anak yang dipertahankan.

### ScrollAreaProps

```go
type ScrollAreaProps struct {
	ContentWidth, ContentHeight float64
	Offset                      ScrollOffset
	Variant                     Variant
	OnScroll                    func(ScrollOffset)
}
```

### ScrollOffset

```go
type ScrollOffset struct{ X, Y float64 }
```

ScrollOffset dinyatakan dalam piksel konten logis.

### ScrollAreaOptions

```go
type ScrollAreaOptions struct {
	// AnchorOnResize keeps the first visible descendant at its vertical position
	// when the application viewport changes size. It uses layout coordinates;
	// transforms do not change the scroll extent. Default preserves raw offsets.
	AnchorOnResize bool
	// FadeWidth fades overflowing content at viewport edges; zero disables it.
	FadeWidth                                float64
	Behavior                                 ScrollBehavior
	HorizontalElasticity, VerticalElasticity ScrollElasticity
	PullToRefresh                            bool
	// FreeAxes lets one gesture move both axes at once, as a drawing canvas wants. By
	// default a gesture over an area that overflows both ways keeps to one axis.
	FreeAxes bool
	// RequireChildScrollFocus leaves wheel input with this area until a nested
	// scroller or control contains keyboard focus. Open popup menus are exempt.
	// This is useful for galleries containing independently scrollable examples.
	RequireChildScrollFocus bool
	// Zero selects 64 and 48 logical pixels respectively. Threshold measures
	// visible resisted displacement, not raw device movement.
	RefreshThreshold, RefreshHold float64
	// Scrollbars overrides UI.Scrollbars for this area.
	Scrollbars *ScrollbarStyle
}
```

ScrollAreaOptions mengonfigurasi ScrollAreaKind. Nil memilih gerakan halus dan elastisitas otomatis. Instant juga menghapus animasi pegas/easing untuk mengurangi gerakan; penarikan langsung dan penahanan penyegaran eksplisit tetap tersedia.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewScrollArea` dengan salah satu nama di atas.
