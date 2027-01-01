---
title: "Tableau"
description: "Un tableau présente un petit ensemble de lignes, au maximum 1,000, dans des colonnes alignées. Il s’agrandit pour s’adapter à ses lignes et défile horizontalement lorsque les colonnes sont plus larges que l’espace disponible. Utilisez un tableau de données lorsque l’utilisateur doit trier, rechercher ou parcourir les données par pages, ou lorsque le nombre de lignes est plus élevé."
slug: "experimental/fluidui/reference/components/table"
sourcePath: "experimental/fluidui/reference/components/table.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/table-dark.webp?theme=dark" alt="Tableau de quatre factures comportant les colonnes Facture, Client, Statut et Montant, avec les montants alignés à droite" width="805" height="283">
<img src="/assets/fluidui/reference/table-light.webp?theme=light" alt="Tableau de quatre factures comportant les colonnes Facture, Client, Statut et Montant, avec les montants alignés à droite" width="805" height="283">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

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

NewTable est un tableau de texte simple. Options.ID est remplacé par id. Utilisez Into pour accéder à son \*Table.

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

TableOptions est l’équivalent persistant de Renderer.Table. Le tableau s’agrandit naturellement et défile horizontalement lorsque la largeur minimale de ses colonnes dépasse celle de la zone d’affichage. Les tableaux simples prennent en charge jusqu’à 1000 lignes ; DataTable pagine les jeux de données plus volumineux.

### TableColumn

```go
type TableColumn struct {
	Label string
	Width float64
	Right bool
}
```

Les largeurs de TableColumn sont indiquées en pixels logiques. Table peut être dessiné dans le widget CustomKind d’une zone de défilement afin de permettre le défilement horizontal et vertical.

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

#### Méthodes

```go
func (t *Table) Root() *Widget
```

```go
func (t *Table) SetRows(rows [][]string) error
```


Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTable` avec l’un des noms ci-dessus.
