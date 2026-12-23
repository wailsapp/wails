---
title: "Tabelle"
description: "Eine Tabelle stellt eine kleine Anzahl von höchstens 1,000 Zeilen in ausgerichteten Spalten dar. Ihre Höhe passt sich den Zeilen an; sind die Spalten breiter als der verfügbare Platz, lässt sie sich horizontal scrollen. Verwenden Sie eine Datentabelle, wenn Benutzer sortieren, suchen oder seitenweise navigieren müssen oder wenn mehr Zeilen vorhanden sind."
slug: "experimental/fluidui/reference/components/table"
sourcePath: "experimental/fluidui/reference/components/table.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/table-dark.webp?theme=dark" alt="Eine Tabelle mit vier Rechnungen und den Spalten Rechnung, Kunde, Status und Betrag, wobei die Beträge rechtsbündig ausgerichtet sind" width="805" height="283">
<img src="/assets/fluidui/reference/table-light.webp?theme=light" alt="Eine Tabelle mit vier Rechnungen und den Spalten Rechnung, Kunde, Status und Betrag, wobei die Beträge rechtsbündig ausgerichtet sind" width="805" height="283">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo die Baumstruktur eines Fensters ein solches Element akzeptiert.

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

NewTable ist eine einfache Texttabelle. Options.ID wird durch id ersetzt. Verwenden Sie Into, um auf die zugehörige \*Table zuzugreifen.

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

TableOptions ist das zustandsbehaftete Gegenstück zu Renderer.Table. Die Tabelle wächst auf natürliche Weise und lässt sich horizontal scrollen, wenn die Mindestbreiten ihrer Spalten den Viewport überschreiten. Einfache Tabellen unterstützen bis zu 1000 Zeilen; DataTable teilt größere Datensätze auf Seiten auf.

### TableColumn

```go
type TableColumn struct {
	Label string
	Width float64
	Right bool
}
```

Die Breiten von TableColumn werden in logischen Pixeln angegeben. Für horizontales und vertikales Scrollen kann Table innerhalb des CustomKind-Widgets eines Scrollbereichs gezeichnet werden.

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

#### Methoden

```go
func (t *Table) Root() *Widget
```

```go
func (t *Table) SetRows(rows [][]string) error
```


Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTable` mit einem der oben genannten Namen aus.
