---
title: "Tabel"
description: "Tabel menyusun sekumpulan kecil baris, paling banyak 1,000, dalam kolom yang sejajar. Tinggi tabel bertambah agar sesuai dengan jumlah barisnya dan dapat digulir ke samping ketika kolom lebih lebar daripada ruang yang tersedia. Gunakan tabel data ketika pengguna perlu mengurutkan, mencari, atau membagi data ke dalam beberapa halaman, atau ketika jumlah baris lebih banyak."
slug: "experimental/fluidui/reference/components/table"
sourcePath: "experimental/fluidui/reference/components/table.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/table-dark.webp?theme=dark" alt="Tabel berisi empat faktur dengan kolom Faktur, Pelanggan, Status, dan Jumlah, dengan nilai jumlah rata kanan" width="805" height="283">
<img src="/assets/fluidui/reference/table-light.webp?theme=light" alt="Tabel berisi empat faktur dengan kolom Faktur, Pelanggan, Status, dan Jumlah, dengan nilai jumlah rata kanan" width="805" height="283">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun struktur hierarki jendela menerima objek tersebut.

```go
func tableExample() fluidui.Element {
	return fluidui.NewTable(fluidui.TableOptions{
		Columns: []fluidui.TableColumn{
			{Label: "Invoice", Width: 110},
			{Label: "Customer", Width: 190},
			{Label: "Status", Width: 100},
			{Label: "Amount", Width: 100, Right: true},
		},
		Rows: [][]string{
			{"INV-1041", "Northwind Traders", "Paid", "$1,250.00"},
			{"INV-1042", "Contoso Ltd", "Pending", "$480.00"},
			{"INV-1043", "Fabrikam", "Paid", "$3,900.00"},
			{"INV-1044", "Adventure Works", "Overdue", "$215.50"},
		},
	})
}
```

## API

### NewTable

```go
func NewTable(options TableOptions) Element
```

NewTable adalah tabel teks biasa. Options.ID diganti dengan id. Gunakan Into untuk mengakses \*Table miliknya.

### TableOptions

```go
type TableOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Columns    []TableColumn
	Rows       [][]string
}
```

TableOptions adalah padanan Renderer.Table yang mempertahankan status. Tabel membesar secara alami dan dapat digulir secara horizontal ketika lebar minimum kolomnya melebihi area pandang. Tabel biasa mendukung hingga 1000 baris; DataTable membagi kumpulan data yang lebih besar menjadi beberapa halaman.

### TableColumn

```go
type TableColumn struct {
	Label string
	Width float64
	Right bool
}
```

Lebar TableColumn dinyatakan dalam piksel logis. Table dapat digambar di dalam widget CustomKind milik area gulir agar dapat digulir secara horizontal dan vertikal.

### UI.AddTable

```go
func (ui *UI) AddTable(options TableOptions) (*Table, error)
```

### Table

```go
type Table struct {
	// contains filtered or unexported fields
}
```

#### Metode

```go
func (t *Table) Root() *Widget
```

```go
func (t *Table) SetRows(rows [][]string) error
```


Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTable` dengan salah satu nama di atas.
