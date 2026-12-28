---
title: "Datentabelle"
description: "Eine Datentabelle zeigt Zeilen spaltenweise und seitenweise an. Benutzer können sie sortieren und filtern sowie ihre Größe und Reihenfolge ändern. Zellen können bearbeitet und geprüft werden, bevor ihre Werte übernommen werden. Da nur die Zeilen auf dem Bildschirm gezeichnet werden, kann die Tabelle Tausende von Zeilen aufnehmen."
slug: "experimental/fluidui/reference/components/data-grid"
sourcePath: "experimental/fluidui/reference/components/data-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/data-grid-dark.webp?theme=dark" alt="Eine Datentabelle mit Dateien und den Spalten Name, Typ, Größe und Geändert, einer Kopfzeile mit Steuerelementen zum Sortieren und Ändern der Größe sowie einer Fußzeile mit Zeilenanzahl, Seitengröße und Steuerelementen zur Seitennavigation" width="828" height="541">
<img src="/assets/fluidui/reference/data-grid-light.webp?theme=light" alt="Eine Datentabelle mit Dateien und den Spalten Name, Typ, Größe und Geändert, einer Kopfzeile mit Steuerelementen zum Sortieren und Ändern der Größe sowie einer Fußzeile mit Zeilenanzahl, Seitengröße und Steuerelementen zur Seitennavigation" width="828" height="541">
</figure>

## Beispiel

Mit diesem Code wurde die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einfügen können, wo der Baum eines Fensters ein solches Element akzeptiert.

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

NewDataGrid ist eine sortierte, gefilterte und seitenweise dargestellte Tabelle aus Zeilen und Spalten. Ihre Spalten können in der Größe und Reihenfolge geändert und ihre Zellen bearbeitet werden. Options.ID wird durch id ersetzt. Verwenden Sie Into, um auf das zugehörige \*DataGrid zuzugreifen.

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

DataGridOptions konfiguriert eine Datentabelle.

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

DataGridColumn ist eine Spalte einer Datentabelle.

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

DataGridRow ist eine Zeile; Cells sind in derselben Reihenfolge wie die Spalten angeordnet.

### UI.AddDataGrid

```go
func (ui *UI) AddDataGrid(o DataGridOptions) (*DataGrid, error)
```

AddDataGrid fügt der Benutzeroberfläche wie NewDataGrid und AddTree eine Datentabelle hinzu.

### DataGrid

```go
type DataGrid struct {
	// contains filtered or unexported fields
}
```

DataGrid ist eine kompakte Tabelle mit bei Bedarf gezeichneten Zeilen. Sie lässt sich über ihre Kopfzeilen sortieren, durch eine Abfrage filtern und seitenweise darstellen. Alle Methoden müssen in der UI-goroutine ausgeführt werden.

#### Methoden

```go
func (g *DataGrid) ColumnLayout() []DataGridColumnLayout
```

ColumnLayout gibt die aktuelle Anzeigereihenfolge und die Breiten zurück. Das Slice ist eine unabhängige Kopie und kann vom Host sicher dauerhaft gespeichert werden. Die IDs sind die stabilen Spalten-IDs.

```go
func (g *DataGrid) EditCell(rowID, column string) error
```

EditCell beginnt mit der Bearbeitung einer Zelle. Befindet sich die Zeile auf einer anderen Seite, wird sie eingeblendet; eine Spalte ohne Editor oder eine unbekannte Zeile wird abgelehnt.

```go
func (g *DataGrid) Editing() (rowID, columnID string, ok bool)
```

Editing meldet die gerade bearbeitete Zelle ("", wenn keine bearbeitet wird).

```go
func (g *DataGrid) ResetColumnLayout()
```

ResetColumnLayout stellt die in DataGridOptions deklarierte Reihenfolge und die dort deklarierten Breiten wieder her.

```go
func (g *DataGrid) Root() *Widget
```

Root ist das Widget der Datentabelle (Kopfzeilen, Zeilen und Fußzeile).

```go
func (g *DataGrid) Select(id string)
```

Select wählt eine Zeile anhand ihrer ID aus und zeigt die Seite an, die diese Zeile enthält.

```go
func (g *DataGrid) Selected() string
```

Selected ist die ID der ausgewählten Zeile ("", wenn keine ausgewählt ist).

```go
func (g *DataGrid) SetColumnLayout(layout []DataGridColumnLayout)
```

SetColumnLayout stellt eine vom Host vorgegebene Reihenfolge und die zugehörigen Breiten wieder her. Fehlende Spalten behalten ihre ursprüngliche relative Position und Breite; unbekannte oder doppelte IDs werden ignoriert. Die Übergabe eines leeren Layouts stellt die in DataGridOptions deklarierten Spalten und Breiten wieder her. SetColumnLayout ruft OnColumnsChange nicht auf.

```go
func (g *DataGrid) SetFilter(q string)
```

SetFilter behält die Zeilen bei, in denen eine Zelle q enthält, wobei die Groß-/Kleinschreibung ignoriert wird.

```go
func (g *DataGrid) SetPage(p int)
```

SetPage zeigt eine Seite mit nullbasierter Nummer an, die auf den vorhandenen Seitenbereich begrenzt wird.

```go
func (g *DataGrid) SetPageSize(n int)
```

SetPageSize legt fest, wie viele Zeilen auf einer Seite angezeigt werden.

```go
func (g *DataGrid) SetRows(rows []DataGridRow)
```

SetRows ersetzt die Zeilen und behält dabei den Filter, die Sortierung und die anhand der ID bestimmte Auswahl bei.

```go
func (g *DataGrid) SetSort(column string, descending bool)
```

SetSort sortiert die Zeilen nach einer Spalte ("" stellt die vorgegebene Reihenfolge wieder her).

```go
func (g *DataGrid) State() DataGridState
```

State ist eine Momentaufnahme des angezeigten Zustands der Datentabelle.

```go
func (g *DataGrid) Visible() []DataGridRow
```

Visible enthält die Zeilen der aktuellen Seite.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataGrid` mit einem beliebigen der oben aufgeführten Namen aus.
