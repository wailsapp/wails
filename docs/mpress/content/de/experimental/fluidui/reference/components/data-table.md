---
title: "Datentabelle"
description: "Eine Datentabelle zeigt die Zeilen seitenweise an. Benutzer können eine Spalte sortieren, die gesamte Tabelle durchsuchen, Zeilen auswählen und zwischen Seiten wechseln; die Auswahl bleibt dabei erhalten. Sie eignet sich für einige Hundert Zeilen; verwenden Sie für größere Datenmengen ein Datenraster."
slug: "experimental/fluidui/reference/components/data-table"
sourcePath: "experimental/fluidui/reference/components/data-table.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/data-table-dark.webp?theme=dark" alt="Eine Datentabelle mit Rechnungen, einem Suchfeld, einer Schaltfläche „Spalten“, sortierbaren Spaltenüberschriften, einem Kontrollkästchen in jeder Zeile und einer Fußzeile mit der Seitennavigation und der Anzahl ausgewählter Zeilen" width="829" height="545">
<img src="/assets/fluidui/reference/data-table-light.webp?theme=light" alt="Eine Datentabelle mit Rechnungen, einem Suchfeld, einer Schaltfläche „Spalten“, sortierbaren Spaltenüberschriften, einem Kontrollkästchen in jeder Zeile und einer Fußzeile mit der Seitennavigation und der Anzahl ausgewählter Zeilen" width="829" height="545">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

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

NewDataTable ist eine Tabelle mit Filterung, Sortierung, Auswahl und Seitennavigation. Options.ID wird durch id ersetzt. Verwenden Sie Into, um auf die zugehörige \*DataTable zuzugreifen.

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

DataTableColumn identifiziert eine Spalte unabhängig von ihrer Beschriftung oder Position. Width ist ihre minimale logische Breite; sichtbare Spalten teilen sich den zusätzlichen Platz. Compare überschreibt die lexikografische Sortierung, beispielsweise zum Sortieren formatierter Zahlen. Wenn eine Spalte Filterable ist, berücksichtigt die globale Suche nur solche Spalten; andernfalls durchsucht sie alle Spalten. Mit SetColumnFilter können Sie jede Spalte einzeln filtern.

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

DataTableState ist eine unabhängige Momentaufnahme. Page ist nullbasiert. Die Auswahl bleibt beim Filtern und beim Seitenwechsel erhalten, da sie stabilen Zeilen-IDs zugeordnet ist.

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

DataTable verwaltet einen persistenten Baum aus nativen Eingabefeldern, Schaltflächen, Kontrollkästchen und Zellen. Beim Sortieren und Filtern werden Seitenplätze wiederverwendet, anstatt Widgets neu zu erstellen.

#### Methoden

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

VisibleRows gibt Kopien der Zeilen in der aktuellen gefilterten und sortierten Seitenreihenfolge zurück.

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataTable` mit einem beliebigen der oben genannten Namen aus.
