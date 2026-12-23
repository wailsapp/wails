---
title: "Kisi data"
description: "Kisi data menampilkan baris dalam kolom yang dapat diurutkan, difilter, diubah ukurannya, dan diatur ulang oleh pengguna, satu halaman setiap kali. Sel dapat diedit dan diperiksa sebelum perubahan disimpan. Hanya baris yang terlihat di layar yang dirender, sehingga kisi ini dapat menampung ribuan baris."
slug: "experimental/fluidui/reference/components/data-grid"
sourcePath: "experimental/fluidui/reference/components/data-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/data-grid-dark.webp?theme=dark" alt="Kisi data berisi file dengan kolom Nama, Jenis, Ukuran, dan Diubah, header dengan kontrol pengurutan dan pengubahan ukuran, serta footer dengan jumlah baris, ukuran halaman, dan kontrol halaman" width="828" height="541">
<img src="/assets/fluidui/reference/data-grid-light.webp?theme=light" alt="Kisi data berisi file dengan kolom Nama, Jenis, Ukuran, dan Diubah, header dengan kontrol pengurutan dan pengubahan ukuran, serta footer dengan jumlah baris, ukuran halaman, dan kontrol halaman" width="828" height="541">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun struktur jendela menerima nilai tersebut.

```go
func dataGridExample() fluidui.Element {
	status := fluidui.NewText("Choose a row", fluidui.TextProps{})
	kinds := []string{"design", "script", "image", "audio", "video", "font"}
	var rows []fluidui.DataGridRow
	for i := range 240 {
		name, kind := fmt.Sprintf("asset-%03d", i), kinds[i%len(kinds)]
		size, day := float64(i*7+9)*1.3, i%28+1
		rows = append(rows, fluidui.DataGridRow{
			ID:    name,
			Cells: []string{name, kind, fmt.Sprintf("%.1f kB", size), fmt.Sprintf("Oct %d, 2026", day)},
			// What each column sorts by: sizes and dates by value, not by their text.
			SortKeys: []string{name, kind, fmt.Sprintf("%08.1f", size), fmt.Sprintf("%02d", day)},
		})
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewDataGrid(fluidui.DataGridOptions{
			Columns: []fluidui.DataGridColumn{
				{ID: "name", Title: "Name", Width: 200, MinWidth: 120},
				{ID: "kind", Title: "Kind", Width: 100},
				{ID: "size", Title: "Size", Width: 100, Right: true},
				{ID: "modified", Title: "Modified", Width: 130},
			},
			Rows:     rows,
			PageSize: 50,
			Flex:     &fluidui.FlexStyle{Height: fluidui.Px(320)},
			OnSelect: func(id string) { status.Widget.Text = "Selected " + id },
		}).ID("files"),
		status)
}
```

## API

### NewDataGrid

```go
func NewDataGrid(o DataGridOptions) Element
```

NewDataGrid adalah kisi berisi baris dan kolom yang dapat diurutkan, difilter, dan dibagi menjadi beberapa halaman. Kolomnya dapat diubah ukurannya dan diatur ulang, sedangkan selnya dapat diedit. Options.ID diganti dengan id. Gunakan Into untuk mengakses \*DataGrid miliknya.

### DataGridOptions

```go
type DataGridOptions struct {
	ID, Parent string
	Flex       *FlexStyle
	Columns    []DataGridColumn
	Rows       []DataGridRow
	// RowHeight (20) and FontSize (12) in logical pixels.
	RowHeight, FontSize float64
	FixedRowHeight      bool // preserve intentional fixed row and header heights
	// FontFamily defaults to the UI face. Code grids can choose MonospaceFont;
	// individual numeric columns can override it without affecting prose.
	FontFamily FontFamily
	// PageSize (25) is how many rows a page shows; PageSizes (10, 25, 50, 100)
	// are the choices the footer cycles through.
	PageSize  int
	PageSizes []int
	// Empty is shown when there are no rows ("No rows").
	Empty string
	// ColumnLayout restores a host-owned column order and widths. Missing
	// columns keep their original position and width; unknown IDs are ignored.
	ColumnLayout []DataGridColumnLayout
	// OnColumnsChange receives the display order and widths after a resize or
	// reorder. The slice is detached; the host owns its persistence.
	OnColumnsChange func([]DataGridColumnLayout)
	// Direction defaults to LeftToRight. RightToLeft mirrors the visual column
	// order and flips pointer and keyboard reorder directions while IDs, sort
	// and cell data stay in their logical order.
	Direction Direction

	OnSelect, OnActivate, OnHover func(id string)
	// OnCellCommit reports a validated edit. Rows stay application-owned: the
	// grid updates its own row copy and the application can persist the value,
	// for example by calling SetRows with its updated model.
	OnCellCommit func(rowID, columnID, value string)
}
```

DataGridOptions mengonfigurasi kisi.

### DataGridColumn

```go
type DataGridColumn struct {
	ID, Title string
	// Width seeds the column width (80 by default) and Grow shares the rest of
	// the width between the columns (1 by default). A user resize updates the
	// live width without changing the identity of the column.
	Width, Grow float64
	// MinWidth and MaxWidth bound pointer and keyboard resizing. MinWidth
	// defaults to 32 logical pixels; zero MaxWidth means the available width.
	// The grid still shrinks columns proportionally in a window too narrow for
	// all of their minimums.
	MinWidth, MaxWidth float64
	// Right aligns the cells to the trailing edge (numbers).
	Right bool
	// Muted de-emphasizes metadata such as a row number. Content columns use
	// the normal foreground, including the first column.
	Muted bool
	// FontFamily overrides the grid's typeface for this column's cells.
	FontFamily FontFamily
	// Editor opts the column into in-place editing. Enter or F2 starts an edit
	// on the current cell and a double-click starts one under the pointer.
	Editor DataGridCellEditor
	// Validate checks a committed value. A non-nil error keeps the editor open,
	// marks it invalid, and shows the error until the next commit attempt or
	// until the edit is cancelled. Nil accepts every value.
	Validate func(value string) error
}
```

DataGridColumn adalah satu kolom dalam kisi.

### DataGridRow

```go
type DataGridRow struct {
	ID    string
	Cells []string
	// SortKeys, when given, are what a column sorts by in place of its cell's
	// text (a byte count shown as "12.3 kB" sorts by 12300).
	SortKeys []string
	// Link marks the row as something that can be revealed elsewhere.
	Link bool
}
```

DataGridRow adalah satu baris; Cells disusun sesuai urutan kolom.

### UI.AddDataGrid

```go
func (ui *UI) AddDataGrid(o DataGridOptions) (*DataGrid, error)
```

AddDataGrid menambahkan kisi data ke UI, seperti yang dilakukan NewDataGrid dan AddTree.

### DataGrid

```go
type DataGrid struct {
	// contains filtered or unexported fields
}
```

DataGrid adalah tabel padat yang dapat diurutkan melalui header, difilter berdasarkan kueri, dan dibagi menjadi beberapa halaman, dengan baris yang dirender sesuai kebutuhan. Semua metode harus dijalankan pada goroutine UI.

#### Metode

```go
func (g *DataGrid) ColumnLayout() []DataGridColumnLayout
```

ColumnLayout mengembalikan urutan tampilan dan lebar saat ini. Slice yang dikembalikan terpisah dan aman untuk disimpan secara persisten oleh host. ID adalah ID kolom yang stabil.

```go
func (g *DataGrid) EditCell(rowID, column string) error
```

EditCell mulai mengedit sel. Baris akan ditampilkan jika berada di halaman lain; kolom tanpa Editor atau baris yang tidak dikenal akan ditolak.

```go
func (g *DataGrid) Editing() (rowID, columnID string, ok bool)
```

Editing melaporkan sel yang sedang diedit ("" jika tidak ada).

```go
func (g *DataGrid) ResetColumnLayout()
```

ResetColumnLayout memulihkan urutan dan lebar yang dideklarasikan dalam DataGridOptions.

```go
func (g *DataGrid) Root() *Widget
```

Root adalah widget kisi (header, baris, dan footer).

```go
func (g *DataGrid) Select(id string)
```

Select memilih baris berdasarkan ID dan menampilkan halaman yang memuatnya.

```go
func (g *DataGrid) Selected() string
```

Selected adalah ID baris yang dipilih ("" jika tidak ada).

```go
func (g *DataGrid) SetColumnLayout(layout []DataGridColumnLayout)
```

SetColumnLayout memulihkan urutan dan lebar yang dimiliki host. Kolom yang tidak tercantum mempertahankan posisi relatif dan lebar aslinya; ID yang tidak dikenal atau duplikat diabaikan. Meneruskan tata letak kosong akan memulihkan kolom dan lebar yang dideklarasikan dalam DataGridOptions. SetColumnLayout tidak memanggil OnColumnsChange.

```go
func (g *DataGrid) SetFilter(q string)
```

SetFilter mempertahankan baris yang memiliki sel berisi q (tanpa membedakan huruf besar dan kecil).

```go
func (g *DataGrid) SetPage(p int)
```

SetPage menampilkan halaman dengan indeks berbasis nol, yang dibatasi agar tetap berada dalam rentang halaman yang tersedia.

```go
func (g *DataGrid) SetPageSize(n int)
```

SetPageSize menetapkan jumlah baris yang ditampilkan pada setiap halaman.

```go
func (g *DataGrid) SetRows(rows []DataGridRow)
```

SetRows mengganti baris dengan tetap mempertahankan filter, pengurutan, dan pilihan berdasarkan ID.

```go
func (g *DataGrid) SetSort(column string, descending bool)
```

SetSort mengurutkan baris berdasarkan kolom ("" memulihkan urutan yang diberikan).

```go
func (g *DataGrid) State() DataGridState
```

State adalah cuplikan keadaan yang ditampilkan kisi.

```go
func (g *DataGrid) Visible() []DataGridRow
```

Visible adalah baris pada halaman saat ini.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataGrid` dengan salah satu nama di atas.
