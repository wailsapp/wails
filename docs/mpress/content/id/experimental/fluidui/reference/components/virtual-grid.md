---
title: "Grid virtual"
description: "Grid virtual menampilkan banyak kartu berukuran sama dalam sebanyak mungkin kolom yang dapat dimuat, lalu menata ulang kartu tersebut saat ukuran jendela berubah. Seperti daftar virtual, grid ini hanya menggambar kartu yang terlihat di layar, sehingga koleksi berisi ribuan kartu tetap responsif."
slug: "experimental/fluidui/reference/components/virtual-grid"
sourcePath: "experimental/fluidui/reference/components/virtual-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/virtual-grid-dark.webp?theme=dark" alt="Grid kartu foto, masing-masing dengan pratinjau berwarna dan nama file, satu kartu dipilih, serta baris di bawahnya yang menyatakan kartu mana yang dipilih" width="827" height="516">
<img src="/assets/fluidui/reference/virtual-grid-light.webp?theme=light" alt="Grid kartu foto, masing-masing dengan pratinjau berwarna dan nama file, satu kartu dipilih, serta baris di bawahnya yang menyatakan kartu mana yang dipilih" width="827" height="516">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima objek tersebut.

```go
func virtualGridExample() fluidui.Element {
	status := fluidui.NewText("Choose a photo", fluidui.TextProps{})
	var photos []fluidui.GridItem
	for i := range 5000 {
		photos = append(photos, fluidui.GridItem{ID: fmt.Sprintf("IMG_%04d", i+1)})
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewVirtualGrid(fluidui.VirtualGridOptions{
			Items:        photos,
			MinItemWidth: 120,
			ItemHeight:   90,
			Gap:          10,
			Label:        "Photos",
			Flex:         &fluidui.FlexStyle{Height: fluidui.Px(300)},
			// Paint draws one card. The grid fits as many columns as the width allows.
			Paint: func(r *fluidui.Renderer, item fluidui.GridItem, index int, b fluidui.Rect, s fluidui.GridItemState) {
				fill := r.Theme.Card
				if s.Selected {
					fill = r.Theme.Accent
				}
				r.Fill(b, 8, fill)
				r.Border(b, 8, 1, r.Theme.Border)
				swatch := fluidui.Rect{X: b.X + 8, Y: b.Y + 8, W: b.W - 16, H: b.H - 38}
				r.Fill(swatch, 4, r.Theme.Chart[index%len(r.Theme.Chart)])
				r.Text(fluidui.Rect{X: b.X + 8, Y: b.Y + b.H - 26, W: b.W - 16, H: 20}, item.ID, 12, 500, r.Theme.Foreground, false)
			},
			OnSelect: func(id string) { status.Widget.Text = "Selected " + id },
		}),
		status)
}
```

## API

### NewVirtualGrid

```go
func NewVirtualGrid(o VirtualGridOptions) Element
```

NewVirtualGrid adalah grid responsif yang hanya menggambar kartu yang terlihat. Options.ID diganti dengan id. Gunakan Into untuk mengakses \*VirtualGrid miliknya.

### VirtualGridOptions

```go
type VirtualGridOptions struct {
	ID, Parent string
	// AccessibleLabel names each painted item; IDs are the fallback.
	AccessibleLabel func(item GridItem, index int) string
	Bounds          Rect
	Flex            *FlexStyle
	// MinItemWidth (180), ItemHeight (140) and Gap (12) are logical pixels.
	// The column count is the most columns of at least MinItemWidth that fit,
	// with the row width shared equally between them.
	MinItemWidth, ItemHeight, Gap float64
	// FixedItemSize keeps intentional image/pixel-card dimensions unchanged.
	FixedItemSize bool
	Items         []GridItem
	// Paint draws one card into b. It must only paint: no UI mutation.
	Paint func(r *Renderer, item GridItem, index int, b Rect, s GridItemState)
	// Background paints the viewport behind the cards (optional).
	Background func(r *Renderer, b Rect)
	// Empty is painted centred when there are no items ("No items").
	Empty string
	// OnSelect reports a card the user selected by pointer or keyboard,
	// OnActivate a card the user pressed Enter on or double-clicked, OnHover
	// the card under the pointer ("" when it leaves the cards).
	OnSelect, OnActivate, OnHover func(id string)
	// OnPress sees a primary press on a card before selection, with the
	// pointer relative to that card; return true to consume it (no selection,
	// no activation): a checkbox or a button inside the card.
	OnPress func(id string, x, y float64) bool
	// OnKey sees keys for the focused card before the grid's own navigation;
	// return true to consume the key.
	OnKey func(id string, key Key, mods Modifiers) bool
	// FontFamily scopes the card painter's text (MonospaceFont for code).
	FontFamily FontFamily
	// Label names the grid for accessibility adapters.
	Label string
}
```

VirtualGridOptions mengonfigurasi grid responsif yang hanya menggambar baris di dalam viewport-nya. Semua kartu berukuran sama, disusun ke dalam kolom sesuai perubahan ukuran viewport, dan diakses berdasarkan ID item yang stabil. Aplikasi menyimpan data dan menggambar satu kartu pada satu waktu, sehingga koleksi berisi seratus ribu kartu tidak memerlukan sumber daya lebih besar daripada viewport-nya.

### GridItem

```go
type GridItem struct {
	ID   string
	Data any
}
```

GridItem adalah satu kartu dalam VirtualGrid. ID harus unik dan tidak boleh kosong: ID merupakan identitas stabil item dalam setiap pembaruan, sehingga mengganti atau mengurutkan ulang koleksi tetap mempertahankan pilihan dan fokus pada kartu yang sama. Data tidak ditafsirkan oleh grid; callback Paint milik aplikasi dapat menggunakannya untuk merender kartu.

### GridItemState

```go
type GridItemState struct {
	Selected, Hovered, Focused bool
}
```

GridItemState adalah informasi tentang kartu yang diberikan kepada penggambar kartu.

### UI.AddVirtualGrid

```go
func (ui *UI) AddVirtualGrid(o VirtualGridOptions) (*VirtualGrid, error)
```

AddVirtualGrid menambahkan grid kartu responsif yang tervirtualisasi.

### VirtualGrid

```go
type VirtualGrid struct {
	// contains filtered or unexported fields
}
```

VirtualGrid adalah grid kartu seragam dengan pilihan tunggal yang dapat dinavigasi menggunakan papan ketik dan digambar sesuai kebutuhan. Kolom ditata ulang mengikuti viewport. Semua metode harus dijalankan pada goroutine UI.

Papan ketik: tombol panah berpindah di dalam grid (Kiri/Kanan sebanyak satu kartu, Atas/Bawah sebanyak satu baris), Home/End berpindah ke kartu pertama dan terakhir, Page Up/Down berpindah sejauh satu viewport baris, Enter mengaktifkan, dan Spasi memilih.

#### Metode

```go
func (g *VirtualGrid) Columns() int
```

```go
func (g *VirtualGrid) Count() int
```

```go
func (g *VirtualGrid) Focused() string
```

```go
func (g *VirtualGrid) Hovered() string
```

```go
func (g *VirtualGrid) IDAt(x, y float64) string
```

IDAt adalah kartu di bawah suatu titik dalam koordinat jendela ("" jika tidak ada).

```go
func (g *VirtualGrid) ItemBounds(id string) Rect
```

ItemBounds adalah persegi panjang viewport untuk sebuah kartu (kosong jika kartu berada di luar viewport).

```go
func (g *VirtualGrid) Reveal(id string)
```

Reveal menggulirkan kartu hingga masuk ke dalam viewport.

```go
func (g *VirtualGrid) Root() *Widget
```

```go
func (g *VirtualGrid) Select(id string)
```

Select memilih kartu berdasarkan ID dan menampilkannya di viewport; "" menghapus pilihan. Metode ini tidak memanggil OnSelect.

```go
func (g *VirtualGrid) Selected() string
```

```go
func (g *VirtualGrid) SetItems(items []GridItem) error
```

SetItems mengganti koleksi serta mempertahankan pilihan, fokus, dan status arahkan penunjuk jika ID masing-masing masih ada. Metode ini tidak memanggil callback. ID yang tidak valid atau duplikat membuat grid tetap tidak berubah dan mengembalikan galat.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVirtualGrid` dengan salah satu nama di atas.
