---
title: "Kisi piksel"
description: "Kisi piksel adalah kisi sel berwarna yang dapat diperbesar dan diperkecil untuk seni piksel, editor sprite, dan tabel nilai berukuran kecil. Sel tetap tajam pada setiap tingkat zoom, dan aplikasi dapat mengizinkan atau menolak pengeditan."
slug: "experimental/fluidui/reference/components/pixel-grid"
sourcePath: "experimental/fluidui/reference/components/pixel-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pixel-grid-dark.webp?theme=dark" alt="Kisi sel dengan sel merah yang membentuk hati, disertai baris di bawahnya yang menunjukkan baris dan kolom yang berada di bawah penunjuk" width="828" height="415">
<img src="/assets/fluidui/reference/pixel-grid-light.webp?theme=light" alt="Kisi sel dengan sel merah yang membentuk hati, disertai baris di bawahnya yang menunjukkan baris dan kolom yang berada di bawah penunjuk" width="828" height="415">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
func pixelGridExample() fluidui.Element {
	status := fluidui.NewText("Hover or choose a cell", fluidui.TextProps{})
	// A heart, one character a cell.
	art := []string{
		"..##..##..",
		".########.",
		".########.",
		".########.",
		"..######..",
		"...####...",
		"....##....",
	}
	cells := make([]fluidui.PixelGridCell, 0, len(art)*len(art[0]))
	for _, row := range art {
		for _, c := range row {
			cell := fluidui.PixelGridCell{}
			if c == '#' {
				cell.Color = fluidui.RGB(0xe11d48)
			}
			cells = append(cells, cell)
		}
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPixelGrid(fluidui.PixelGridOptions{
			Rows: len(art), Cols: len(art[0]),
			CellSize: 28,
			Cells:    cells,
			Label:    "Heart sprite",
			Flex:     &fluidui.FlexStyle{Height: fluidui.Px(230)},
			OnInspect: func(p fluidui.PixelGridPoint, _ fluidui.PixelGridCell, ok bool) {
				if ok {
					status.Widget.Text = fmt.Sprintf("Row %d, column %d", p.Row+1, p.Col+1)
				}
			},
		}),
		status)
}
```

## API

### NewPixelGrid

```go
func NewPixelGrid(o PixelGridOptions) Element
```

NewPixelGrid adalah kisi sel yang dapat diwarnai. Rows dan Cols harus bernilai positif. Options.ID diganti dengan id. Gunakan Into untuk mengakses \*PixelGrid miliknya.

### PixelGridOptions

```go
type PixelGridOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle

	Rows, Cols int
	// CellSize (16) is the cell pitch in logical pixels at zoom 1.
	CellSize float64
	// Gap is the boundary width in logical pixels (1). Set HideGrid to omit
	// boundaries entirely. Gaps wider than one third of a cell are clamped.
	Gap      float64
	HideGrid bool

	// Zoom defaults to 1 and is constrained to MinZoom (0.5) and MaxZoom (8).
	Zoom               float64
	MinZoom, MaxZoom   float64
	Cells              []PixelGridCell
	Cursor             *PixelGridPoint
	Selection          *PixelGridRegion
	Ink                color.NRGBA
	Label, Description string

	// OnSelect reports a user-driven cursor or selection change. OnActivate
	// reports Enter or a double-click on a cell. OnInspect reports the cell
	// under the pointer; ok is false when the pointer leaves the grid.
	OnSelect   func(PixelGridSelection)
	OnActivate func(PixelGridSelection)
	OnInspect  func(PixelGridPoint, PixelGridCell, bool)
	// OnEdit is called before a text, delete or paint edit is applied. Return
	// the cell to store and true to accept, or false to reject the edit. A nil
	// callback makes the grid read-only.
	OnEdit func(PixelGridEdit) (PixelGridCell, bool)
	// OnZoom reports an accepted zoom change (keyboard, SetZoom or ZoomBy).
	OnZoom func(float64)
}
```

PixelGridOptions mengonfigurasi kisi sel dua dimensi yang dapat diperbesar dan diperkecil.

Kisi digambar mulai dari kiri atas ketika kontennya melebihi widget dan dipusatkan ketika kontennya muat. Posisi dan ukuran sel diselaraskan ke kisi piksel perangkat milik perender, sehingga batas tetap tajam pada setiap tingkat zoom dan kerapatan layar tanpa membentuk celah fraksional yang menumpuk. Cells menggunakan urutan baris utama dan panjangnya boleh kurang dari Rows\*Cols; sel yang tersisa akan kosong.

### PixelGridCell

```go
type PixelGridCell struct {
	Color color.NRGBA
	Text  string
}
```

PixelGridCell adalah satu sel yang dapat dialamatkan dalam PixelGrid. Color adalah warna isian sel; nilai alfa nol membuat latar belakang kisi tetap terlihat. Text digambar di tengah dan juga dilaporkan untuk inspeksi, sehingga kisi yang sama dapat menampilkan seni piksel dan nilai data berukuran kecil.

### PixelGridPoint

```go
type PixelGridPoint struct{ Row, Col int }
```

PixelGridPoint mengalamatkan sel menggunakan indeks baris dan kolom berbasis nol.

### PixelGridSelection

```go
type PixelGridSelection struct {
	Cursor PixelGridPoint
	Region PixelGridRegion
}
```

PixelGridSelection adalah kursor dan pilihan yang dilaporkan ke callback. Kursor selalu berada di dalam wilayah tersebut.

### UI.AddPixelGrid

```go
func (ui *UI) AddPixelGrid(o PixelGridOptions) (*PixelGrid, error)
```

AddPixelGrid menambahkan kisi sel piksel ke UI. PixelGridOptions.Rows dan Cols harus bernilai positif; opsi yang tidak valid tidak mengubah UI.

### PixelGrid

```go
type PixelGrid struct {
	// contains filtered or unexported fields
}
```

PixelGrid adalah kisi sel bertahan yang dikendalikan aplikasi. PixelGrid memiliki buffer sel dan pilihannya sendiri, menggambar menggunakan tema, serta meneruskan pengeditan melalui OnEdit agar aplikasi menentukan perubahan yang diterapkan. Semua metode harus dijalankan pada goroutine pembaruan aplikasi.

Keyboard: tombol panah memindahkan kursor, Shift+panah memperluas pilihan, Home/End memindahkan kursor ke tepi baris (Ctrl/Cmd+Home/End memindahkannya ke sudut kisi), Page Up/Down memindahkannya sejauh satu area pandang, dan Escape menciutkan pilihan. Enter mengaktifkan, Space mewarnai pilihan dengan tinta saat ini, Delete/Backspace menghapus isinya, dan Ctrl/Cmd+A memilih semuanya. Numpad +/− mengubah zoom dan Numpad 0 mengatur ulang zoom ke 1. Teks yang diketik diteruskan sebagai pengeditan PixelGridText.

#### Metode

```go
func (g *PixelGrid) Cell(row, col int) (PixelGridCell, bool)
```

Cell mengembalikan salinan satu sel.

```go
func (g *PixelGrid) CellAt(x, y float64) (PixelGridPoint, PixelGridCell, bool)
```

CellAt memetakan titik pada jendela ke sel dan nilai selnya.

```go
func (g *PixelGrid) CellBounds(p PixelGridPoint) Rect
```

CellBounds mengembalikan persegi panjang sel pada jendela. Untuk titik di luar kisi, metode ini mengembalikan persegi panjang nol.

```go
func (g *PixelGrid) Cells() []PixelGridCell
```

Cells mengembalikan salinan buffer sel dalam urutan baris utama.

```go
func (g *PixelGrid) Cols() int
```

```go
func (g *PixelGrid) Cursor() PixelGridPoint
```

Cursor mengembalikan sel kursor saat ini.

```go
func (g *PixelGrid) Ink() color.NRGBA
```

Ink mengembalikan warna gambar yang dikonfigurasi. Nilai alfa nol berarti warna utama tema.

```go
func (g *PixelGrid) PointAt(x, y float64) (PixelGridPoint, bool)
```

PointAt memetakan titik pada jendela ke sel. Titik di margin sekitar kisi yang dipusatkan atau di luar widget tidak mengidentifikasi sel.

```go
func (g *PixelGrid) Root() *Widget
```

Root mengembalikan widget bertahan milik kisi.

```go
func (g *PixelGrid) Rows() int
```

Rows dan Cols mengembalikan dimensi kisi.

```go
func (g *PixelGrid) SelectAll()
```

SelectAll memilih setiap sel. Metode ini tidak memanggil OnSelect.

```go
func (g *PixelGrid) Selection() PixelGridRegion
```

Selection mengembalikan wilayah pilihan inklusif saat ini.

```go
func (g *PixelGrid) SetCell(row, col int, cell PixelGridCell) error
```

SetCell mengganti satu sel. Metode ini tidak memanggil OnEdit.

```go
func (g *PixelGrid) SetCells(cells []PixelGridCell) error
```

SetCells mengganti buffer dalam urutan baris utama. Slice yang lebih pendek mengosongkan sel yang tersisa; jumlah sel yang melebihi Rows\*Cols merupakan kesalahan. Metode ini tidak memanggil OnEdit.

```go
func (g *PixelGrid) SetCursor(p PixelGridPoint) error
```

SetCursor memindahkan kursor dan menciutkan pilihan. Metode ini tidak memanggil OnSelect.

```go
func (g *PixelGrid) SetInk(c color.NRGBA)
```

SetInk mengubah warna yang digunakan oleh Space dan pengeditan gambar dari aplikasi. Nilai alfa nol memilih warna utama tema.

```go
func (g *PixelGrid) SetSelection(region PixelGridRegion) error
```

SetSelection menerapkan wilayah inklusif dan menempatkan kursor pada sel kanan bawahnya. Metode ini tidak memanggil OnSelect.

```go
func (g *PixelGrid) SetZoom(zoom float64) error
```

SetZoom mengubah faktor zoom. Metode ini mengembalikan kesalahan jika nilainya berada di luar MinZoom/MaxZoom dan melaporkan perubahan yang diterima melalui OnZoom.

```go
func (g *PixelGrid) Zoom() float64
```

Zoom mengembalikan faktor zoom yang diminta. Pitch diselaraskan ke kisi piksel perangkat milik perender, sehingga ukuran sel yang digambar dapat berbeda kurang dari satu piksel.

```go
func (g *PixelGrid) ZoomBy(factor float64) error
```

ZoomBy mengalikan zoom saat ini dengan factor, membatasinya ke rentang yang dikonfigurasi, dan melaporkan nilai yang diterima melalui OnZoom.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPixelGrid` dengan salah satu nama di atas.
