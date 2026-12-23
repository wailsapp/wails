---
title: "Daftar virtual"
description: "Daftar virtual menggulir daftar baris yang sangat panjang. Anda menyimpan datanya dan menggambar satu baris pada satu waktu; hanya baris yang terlihat di layar yang digambar, sehingga seratus ribu baris tidak memerlukan biaya lebih besar daripada belasan baris."
slug: "experimental/fluidui/reference/components/virtual-list"
sourcePath: "experimental/fluidui/reference/components/virtual-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/virtual-list-dark.webp?theme=dark" alt="Daftar baris log bernomor yang dapat digulir, menggunakan fon monospace, dengan baris di bawahnya yang menunjukkan baris mana" width="826" height="427">
<img src="/assets/fluidui/reference/virtual-list-light.webp?theme=light" alt="Daftar baris log bernomor yang dapat digulir, menggunakan fon monospace, dengan baris di bawahnya yang menunjukkan baris mana" width="826" height="427">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima objek tersebut.

```go
func virtualListExample() fluidui.Element {
	status := fluidui.NewText("Choose a line", fluidui.TextProps{})
	const count = 100000
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewVirtualList(fluidui.VirtualListOptions{
			Count:      count,
			RowHeight:  24,
			FontFamily: fluidui.MonospaceFont,
			Flex:       &fluidui.FlexStyle{Height: fluidui.Px(240)},
			// Paint draws one row. Only the rows on screen are ever painted.
			Paint: func(r *fluidui.Renderer, index int, b fluidui.Rect, s fluidui.VirtualRowState) {
				if s.Selected {
					r.Fill(b, 4, r.Theme.Accent)
				} else if s.Hovered {
					r.Fill(b, 4, r.Theme.Secondary)
				}
				line := fluidui.Rect{X: b.X + 10, Y: b.Y, W: b.W - 20, H: b.H}
				r.Text(line, fmt.Sprintf("%06d  request handled in %d ms", index+1, 3+index%40), 13, 400, r.Theme.Foreground, false)
			},
			OnSelect: func(index int) { status.Widget.Text = fmt.Sprintf("Line %d of %d", index+1, count) },
		}).ID("log"),
		status)
}
```

## API

### NewVirtualList

```go
func NewVirtualList(o VirtualListOptions) Element
```

NewVirtualList hanya menggambar baris yang terlihat dari daftar panjang. Options.ID diganti dengan id. Gunakan Into untuk mengakses \*VirtualList miliknya.

### VirtualListOptions

```go
type VirtualListOptions struct {
	ID, Parent string
	// AccessibleLabel names each painted row without inspecting pixels.
	AccessibleLabel func(index int) string
	Bounds          Rect
	Flex            *FlexStyle
	RowHeight       float64 // defaults to 22 logical pixels, following text scale
	FixedRowHeight  bool    // keep row height independent of accessibility text scale
	Count           int
	// Paint draws row index into b. It must only paint: no UI mutation.
	Paint func(r *Renderer, index int, b Rect, s VirtualRowState)
	// Background paints the viewport behind the rows (optional).
	Background func(r *Renderer, b Rect)
	// OnSelect reports a row the user selected by pointer or keyboard,
	// OnActivate a row the user pressed Enter on or double-clicked, OnHover
	// the row under the pointer (-1 when it leaves the rows).
	OnSelect, OnActivate, OnHover func(index int)
	// OnPress sees a primary press on a row before selection, with the pointer
	// in window coordinates; return true to consume it (no selection, no
	// activation): a checkbox or a swatch inside the row.
	OnPress func(index int, x, y float64) bool
	// OnKey sees keys for the focused row before the list's own navigation;
	// return true to consume the key.
	OnKey func(index int, key Key, mods Modifiers) bool
	// FontFamily scopes the row painter's text (MonospaceFont for code).
	FontFamily FontFamily
}
```

VirtualListOptions mengonfigurasi daftar yang hanya menggambar baris yang terlihat. Baris diakses berdasarkan indeks; aplikasi menyimpan data dan penggambar menggambar satu baris pada satu waktu, sehingga daftar berisi seratus ribu baris tidak memerlukan biaya lebih besar daripada viewport-nya.

### VirtualRowState

```go
type VirtualRowState struct {
	Selected, Hovered, Focused bool
}
```

VirtualRowState berisi informasi tentang baris yang diberikan kepada penggambar baris.

### UI.AddVirtualList

```go
func (ui *UI) AddVirtualList(o VirtualListOptions) (*VirtualList, error)
```

### VirtualList

```go
type VirtualList struct {
	// contains filtered or unexported fields
}
```

VirtualList adalah daftar baris seragam dengan pilihan tunggal yang dapat dinavigasi menggunakan papan ketik dan digambar sesuai permintaan. Semua metode harus dijalankan pada goroutine UI.

#### Metode

```go
func (l *VirtualList) Count() int
```

```go
func (l *VirtualList) Focused() int
```

```go
func (l *VirtualList) Hovered() int
```

```go
func (l *VirtualList) Reveal(index int)
```

Reveal menggulir baris ke dalam viewport.

```go
func (l *VirtualList) Root() *Widget
```

```go
func (l *VirtualList) RowAt(x, y float64) int
```

RowAt adalah baris di bawah suatu titik dalam koordinat jendela, atau -1 jika tidak ada.

```go
func (l *VirtualList) RowBounds(index int) Rect
```

RowBounds adalah persegi panjang viewport untuk suatu baris (kosong jika baris berada di luar viewport).

```go
func (l *VirtualList) Select(index int)
```

Select memilih dan menampilkan baris (-1 menghapus pilihan) tanpa memanggil OnSelect.

```go
func (l *VirtualList) Selected() int
```

```go
func (l *VirtualList) SetCount(count int)
```

SetCount mengubah jumlah baris dan mempertahankan pilihan jika baris yang dipilih masih ada. Metode ini tidak memanggil callback.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVirtualList` dengan salah satu nama di atas.
