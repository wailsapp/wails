---
title: "Table"
description: "A table lays out a small set of rows, at most 1,000, in aligned columns. It grows to fit its rows and scrolls sideways when the columns are wider than the space. Use a data table when the user needs to sort, search or page, or when there are more rows."
slug: "experimental/fluidui/reference/components/table"
sourcePath: "experimental/fluidui/reference/components/table.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/table-dark.webp?theme=dark" alt="A table of four invoices with Invoice, Customer, Status and Amount columns, the amounts right-aligned" width="805" height="283">
<img src="/assets/fluidui/reference/table-light.webp?theme=light" alt="A table of four invoices with Invoice, Customer, Status and Amount columns, the amounts right-aligned" width="805" height="283">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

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

NewTable is a plain table of text. Options.ID is replaced by id. Use Into to reach its \*Table.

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

TableOptions is the retained counterpart of Renderer.Table. The table grows naturally and scrolls horizontally when its column minima exceed the viewport. Plain tables support up to 1000 rows; DataTable paginates larger datasets.

### TableColumn

```go
type TableColumn struct {
	Label string
	Width float64
	Right bool
}
```

TableColumn widths are supplied in logical pixels. Table can be drawn inside a scroll area's CustomKind widget for horizontal and vertical scrolling.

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

#### Methods

```go
func (t *Table) Root() *Widget
```

```go
func (t *Table) SetRows(rows [][]string) error
```


To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTable`, with any name above.
