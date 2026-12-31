---
title: "Tableau de données"
description: "Un tableau de données affiche les lignes page par page. L’utilisateur peut trier une colonne, effectuer une recherche dans l’ensemble du tableau, cocher des lignes et passer d’une page à l’autre, sans perdre la sélection. Il convient à quelques centaines de lignes ; au-delà, utilisez une grille de données."
slug: "experimental/fluidui/reference/components/data-table"
sourcePath: "experimental/fluidui/reference/components/data-table.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/data-table-dark.webp?theme=dark" alt="Un tableau de données de factures avec un champ de recherche, un bouton Colonnes, des en-têtes de colonne permettant le tri, une case à cocher sur chaque ligne et un pied de tableau contenant les commandes de pagination et le nombre d’éléments sélectionnés" width="829" height="545">
<img src="/assets/fluidui/reference/data-table-light.webp?theme=light" alt="Un tableau de données de factures avec un champ de recherche, un bouton Colonnes, des en-têtes de colonne permettant le tri, une case à cocher sur chaque ligne et un pied de tableau contenant les commandes de pagination et le nombre d’éléments sélectionnés" width="829" height="545">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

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

NewDataTable est un tableau doté de fonctions de filtrage, de tri, de sélection et de pagination. id remplace Options.ID. Utilisez Into pour accéder à son \*DataTable.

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

DataTableColumn identifie une colonne indépendamment de son libellé ou de sa position. Width correspond à sa largeur logique minimale ; les colonnes visibles se partagent l’espace supplémentaire. Compare remplace l’ordre lexicographique, par exemple pour trier des nombres mis en forme. Si au moins une colonne est Filterable, la recherche globale porte uniquement sur ces colonnes ; sinon, elle porte sur toutes les colonnes. SetColumnFilter permet de filtrer individuellement n’importe quelle colonne.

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

DataTableState est un instantané indépendant. Page est indexé à partir de zéro, et la sélection persiste malgré le filtrage et la pagination, car elle est associée à des identifiants de ligne stables.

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

DataTable possède une arborescence conservée de champs de saisie natifs, de boutons, de cases à cocher et de cellules. Le tri et le filtrage réutilisent les emplacements de la page au lieu de recréer les widgets.

#### Méthodes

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

VisibleRows renvoie des copies des lignes dans l’ordre actuel de la page après filtrage et tri.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataTable` avec l’un des noms ci-dessus.
