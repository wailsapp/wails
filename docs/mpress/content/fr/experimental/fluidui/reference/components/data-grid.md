---
title: "Grille de données"
description: "Une grille de données affiche des lignes dans des colonnes que l’utilisateur peut trier, filtrer, redimensionner et réorganiser, page par page. Les cellules peuvent être modifiées et validées avant que leurs modifications soient conservées. Seules les lignes visibles à l’écran sont dessinées, ce qui permet à la grille d’en contenir des milliers."
slug: "experimental/fluidui/reference/components/data-grid"
sourcePath: "experimental/fluidui/reference/components/data-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/data-grid-dark.webp?theme=dark" alt="Une grille de données de fichiers avec les colonnes Nom, Type, Taille et Modification, un en-tête doté de poignées de tri et de redimensionnement, ainsi qu’un pied de page affichant le nombre de lignes, la taille de page et les commandes de pagination" width="828" height="541">
<img src="/assets/fluidui/reference/data-grid-light.webp?theme=light" alt="Une grille de données de fichiers avec les colonnes Nom, Type, Taille et Modification, un en-tête doté de poignées de tri et de redimensionnement, ainsi qu’un pied de page affichant le nombre de lignes, la taille de page et les commandes de pagination" width="828" height="541">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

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

NewDataGrid est une grille de lignes et de colonnes, triée, filtrée et paginée, dont les colonnes peuvent être redimensionnées et réorganisées et dont les cellules peuvent être modifiées. Options.ID est remplacé par id. Utilisez Into pour accéder à son \*DataGrid.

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

DataGridOptions configure une grille.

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

DataGridColumn représente une colonne d’une grille.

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

DataGridRow représente une ligne ; Cells suit l’ordre des colonnes.

### UI.AddDataGrid

```go
func (ui *UI) AddDataGrid(o DataGridOptions) (*DataGrid, error)
```

AddDataGrid ajoute une grille de données à l’interface utilisateur, comme le font NewDataGrid et AddTree.

### DataGrid

```go
type DataGrid struct {
	// contains filtered or unexported fields
}
```

DataGrid est un tableau dense dont les lignes sont dessinées à la demande : il peut être trié à l’aide de ses en-têtes, filtré par une requête et paginé. Toutes les méthodes doivent être appelées dans la goroutine de l’interface utilisateur.

#### Méthodes

```go
func (g *DataGrid) ColumnLayout() []DataGridColumnLayout
```

ColumnLayout renvoie l’ordre d’affichage et les largeurs actuels. La tranche renvoyée est indépendante et peut être conservée sans risque par l’hôte. Les ID sont les identifiants stables des colonnes.

```go
func (g *DataGrid) EditCell(rowID, column string) error
```

EditCell commence la modification d’une cellule. Si la ligne se trouve sur une autre page, celle-ci est affichée ; une colonne sans Editor ou une ligne inconnue est refusée.

```go
func (g *DataGrid) Editing() (rowID, columnID string, ok bool)
```

Editing indique la cellule en cours de modification ("" si aucune).

```go
func (g *DataGrid) ResetColumnLayout()
```

ResetColumnLayout rétablit l’ordre et les largeurs déclarés dans DataGridOptions.

```go
func (g *DataGrid) Root() *Widget
```

Root est le widget de la grille (en-têtes, lignes et pied de page).

```go
func (g *DataGrid) Select(id string)
```

Select sélectionne une ligne par son ID et affiche la page qui la contient.

```go
func (g *DataGrid) Selected() string
```

Selected est l’ID de la ligne sélectionnée ("" si aucune).

```go
func (g *DataGrid) SetColumnLayout(layout []DataGridColumnLayout)
```

SetColumnLayout rétablit un ordre et des largeurs définis par l’hôte. Les colonnes absentes conservent leur position relative et leur largeur d’origine ; les ID inconnus ou dupliqués sont ignorés. Transmettre une disposition vide rétablit les colonnes et les largeurs déclarées dans DataGridOptions. SetColumnLayout n’appelle pas OnColumnsChange.

```go
func (g *DataGrid) SetFilter(q string)
```

SetFilter conserve les lignes dont une cellule contient q, sans tenir compte de la casse.

```go
func (g *DataGrid) SetPage(p int)
```

SetPage affiche une page (indexée à partir de zéro), en ramenant l’index dans les limites des pages existantes.

```go
func (g *DataGrid) SetPageSize(n int)
```

SetPageSize définit le nombre de lignes affichées par page.

```go
func (g *DataGrid) SetRows(rows []DataGridRow)
```

SetRows remplace les lignes tout en conservant le filtre, le tri et la sélection par ID.

```go
func (g *DataGrid) SetSort(column string, descending bool)
```

SetSort trie les lignes selon une colonne ("" rétablit l’ordre fourni).

```go
func (g *DataGrid) State() DataGridState
```

State est un instantané de ce que la grille affiche.

```go
func (g *DataGrid) Visible() []DataGridRow
```

Visible contient les lignes de la page actuelle.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataGrid` avec l’un des noms ci-dessus.
