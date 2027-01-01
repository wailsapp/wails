---
title: "Tabel data"
description: "Tabel data menampilkan baris satu halaman pada satu waktu. Pengguna dapat mengurutkan kolom, mencari di seluruh tabel, mencentang baris, dan berpindah halaman, sementara pilihan tetap dipertahankan selama semua tindakan tersebut. Tabel ini cocok untuk beberapa ratus baris; gunakan grid data untuk jumlah yang lebih banyak."
slug: "experimental/fluidui/reference/components/data-table"
sourcePath: "experimental/fluidui/reference/components/data-table.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/data-table-dark.webp?theme=dark" alt="Tabel data faktur dengan kotak pencarian, tombol Kolom, tajuk kolom yang dapat diurutkan, kotak centang pada setiap baris, serta footer dengan kontrol halaman dan jumlah pilihan" width="829" height="545">
<img src="/assets/fluidui/reference/data-table-light.webp?theme=light" alt="Tabel data faktur dengan kotak pencarian, tombol Kolom, tajuk kolom yang dapat diurutkan, kotak centang pada setiap baris, serta footer dengan kontrol halaman dan jumlah pilihan" width="829" height="545">
</figure>

## Contoh

Berikut adalah kode yang menghasilkan gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada hierarki jendela yang menerima nilai tersebut.

```go
func dataTableExample() fluidui.Element {
	status := fluidui.NewText("Search, sort or select rows", fluidui.TextProps{})
	customers := []string{"Northwind Traders", "Contoso Ltd", "Fabrikam", "Adventure Works", "Tailspin Toys"}
	states := []string{"Paid", "Pending", "Overdue"}
	var rows []fluidui.DataTableRow
	for i := range 48 {
		rows = append(rows, fluidui.DataTableRow{
			ID: fmt.Sprintf("inv-%d", 1000+i),
			Cells: map[string]string{
				"invoice":  fmt.Sprintf("INV-%d", 1000+i),
				"customer": customers[i%len(customers)],
				"status":   states[i%len(states)],
				"amount":   strconv.Itoa(120 + i*37),
			},
		})
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewDataTable(fluidui.DataTableOptions{
			Columns: []fluidui.DataTableColumn{
				{ID: "invoice", Label: "Invoice", Width: 120, Sortable: true},
				{ID: "customer", Label: "Customer", Width: 180, Sortable: true, Filterable: true},
				{ID: "status", Label: "Status", Width: 100, Sortable: true, Filterable: true},
				{ID: "amount", Label: "Amount ($)", Width: 100, Right: true, Sortable: true,
					// Sort the numbers by value, not by their text.
					Compare: func(a, b string) int {
						x, _ := strconv.Atoi(a)
						y, _ := strconv.Atoi(b)
						return x - y
					}},
			},
			Rows:              rows,
			PageSize:          5,
			Selectable:        true,
			FilterPlaceholder: "Search customers or status",
			OnChange: func(s fluidui.DataTableState) {
				status.Widget.Text = fmt.Sprintf("%d of %d rows, %d selected", s.FilteredRows, s.TotalRows, len(s.SelectedIDs))
			},
		}),
		status)
}
```

## API

### NewDataTable

```go
func NewDataTable(options DataTableOptions) Element
```

NewDataTable adalah tabel dengan pemfilteran, pengurutan, pemilihan, dan paginasi. Options.ID diganti dengan id. Gunakan Into untuk mengakses \*DataTable miliknya.

### DataTableOptions

```go
type DataTableOptions struct {
	ID, Parent        string
	Bounds            Rect
	Flex              *FlexStyle
	Columns           []DataTableColumn
	Rows              []DataTableRow
	PageSize          int // Defaults to 10; supported range is 1..1000.
	Selectable        bool
	FilterPlaceholder string
	OnChange          func(DataTableState)
}
```

### DataTableColumn

```go
type DataTableColumn struct {
	ID, Label                   string
	Width                       float64
	Right, Sortable, Filterable bool
	Compare                     func(a, b string) int
}
```

DataTableColumn mengidentifikasi kolom secara independen dari label atau posisinya. Width adalah lebar logis minimumnya; kolom yang terlihat berbagi ruang tambahan. Compare menggantikan pengurutan leksikal, misalnya untuk mengurutkan angka yang telah diformat. Jika ada kolom yang Filterable, pencarian global hanya menggunakan kolom-kolom tersebut; jika tidak, pencarian mencakup semua kolom. SetColumnFilter dapat memfilter setiap kolom secara terpisah.

### DataTableRow

```go
type DataTableRow struct {
	ID    string
	Cells map[string]string
}
```

### DataTableState

```go
type DataTableState struct {
	Filter                                             string
	ColumnFilters                                      map[string]string
	Sort                                               DataTableSort
	Page, PageSize, TotalRows, FilteredRows, PageCount int
	SelectedIDs, HiddenColumns                         []string
}
```

DataTableState adalah snapshot terpisah. Page menggunakan indeks berbasis nol, dan pilihan tetap dipertahankan saat pemfilteran dan paginasi karena pilihan tersebut terkait dengan ID baris yang stabil.

### UI.AddDataTable

```go
func (ui *UI) AddDataTable(options DataTableOptions) (*DataTable, error)
```

### DataTable

```go
type DataTable struct {
	// contains filtered or unexported fields
}
```

DataTable memiliki hierarki persisten yang berisi input native, tombol, kotak centang, dan sel. Pengurutan dan pemfilteran menggunakan kembali slot halaman alih-alih membuat ulang widget.

#### Metode

```go
func (t *DataTable) Root() *Widget
```

```go
func (t *DataTable) SelectPage(selected bool)
```

```go
func (t *DataTable) SetColumnFilter(id, query string) error
```

```go
func (t *DataTable) SetColumnVisible(id string, visible bool) error
```

```go
func (t *DataTable) SetFilter(query string)
```

```go
func (t *DataTable) SetPage(page int) error
```

```go
func (t *DataTable) SetPageSize(size int) error
```

```go
func (t *DataTable) SetRowSelected(id string, selected bool) error
```

```go
func (t *DataTable) SetRows(rows []DataTableRow) error
```

```go
func (t *DataTable) SetSort(order DataTableSort) error
```

```go
func (t *DataTable) State() DataTableState
```

```go
func (t *DataTable) VisibleRows() []DataTableRow
```

VisibleRows mengembalikan salinan baris sesuai urutan halaman saat ini setelah pemfilteran dan pengurutan.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataTable` dengan salah satu nama di atas.
