---
title: "Gliederungsansicht"
description: "Eine Gliederungsansicht zeigt eine große Baumstruktur, deren Knoten Sie bei Bedarf bereitstellen, beispielsweise die Elemente eines Dokuments. Geschlossene Knoten zeigen eine Zusammenfassung, geöffnete Knoten ihre Abschlusszeile."
slug: "experimental/fluidui/reference/components/outline-view"
sourcePath: "experimental/fluidui/reference/components/outline-view.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/outline-view-dark.webp?theme=dark" alt="Gliederung eines HTML-Dokuments mit geöffneten html-, body- und main-Elementen, wobei jedes Element als Tag dargestellt wird und eine Zeile darunter angibt, welches Element ausgewählt ist" width="417" height="237">
<img src="/assets/fluidui/reference/outline-view-light.webp?theme=light" alt="Gliederung eines HTML-Dokuments mit geöffneten html-, body- und main-Elementen, wobei jedes Element als Tag dargestellt wird und eine Zeile darunter angibt, welches Element ausgewählt ist" width="417" height="237">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt eine `Element` zurück, die Sie überall dort einsetzen können, wo die Baumstruktur eines Fensters eine solche akzeptiert.

```go
// outlineSource serves the nodes of a small document to an OutlineView.
type outlineSource struct{ children map[string][]string }

func (s outlineSource) Children(id string) []string { return s.children[id] }

func (s outlineSource) Parent(id string) string {
	for parent, kids := range s.children {
		for _, kid := range kids {
			if kid == id {
				return parent
			}
		}
	}
	return ""
}

func (s outlineSource) Row(id string) fluidui.OutlineRow {
	return fluidui.OutlineRow{Text: "<" + id + ">", Close: "</" + id + ">", Summary: "…", Expandable: len(s.children[id]) > 0}
}

func outlineViewExample() fluidui.Element {
	status := fluidui.NewText("Choose an element", fluidui.TextProps{})
	// An outline asks its source for children only when a node is opened.
	source := outlineSource{children: map[string][]string{
		"":     {"html"},
		"html": {"head", "body"},
		"head": {"title", "style"},
		"body": {"header", "main", "footer"},
		"main": {"h1", "p"},
	}}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewOutlineView(fluidui.OutlineViewOptions{
			Source:   source,
			Expanded: []string{"html", "body"},
			Flex:     &fluidui.FlexStyle{Width: fluidui.Px(260), Height: fluidui.Px(104)},
			OnSelect: func(id string) { status.Widget.Text = "Selected <" + id + ">" },
		}),
		status)
}
```

## API

### NewOutlineView

```go
func NewOutlineView(o OutlineViewOptions) Element
```

NewOutlineView ist eine Baumstruktur der Knoten eines Dokuments, die aus ihrer Source gelesen werden, sobald die Zeilen sichtbar werden. Dadurch bleibt sie unabhängig von der Anzahl der Knoten schnell. Options.ID wird durch id ersetzt. Verwenden Sie Into, um auf die zugehörige \*OutlineView zuzugreifen.

### OutlineViewOptions

```go
type OutlineViewOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Source     OutlineSource
	// RowHeight (20), Indent (14) and FontSize (12) in logical pixels.
	RowHeight, Indent, FontSize float64
	Expanded                    []string
	OnSelect, OnActivate        func(id string)
	OnHover                     func(id string) // "" when the pointer leaves the rows
	OnExpand                    func(id string, expanded bool)
}
```

### OutlineSource

```go
type OutlineSource interface {
	Children(id string) []string // the children of id; of the roots for ""
	Parent(id string) string     // "" for a root
	Row(id string) OutlineRow
}
```

OutlineSource stellt die Knoten einer Gliederung bei Bedarf anhand stabiler IDs bereit. Die untergeordneten Knoten werden beim Aufklappen eines Knotens angefordert, sodass bei einer großen Baumstruktur nur die geöffneten Bereiche Ressourcen beanspruchen.

### OutlineRow

```go
type OutlineRow struct {
	Text  string
	Spans []TextSpan
	// Close is the row painted after the children while the node is expanded
	// (a closing tag); "" for none. Summary is painted after Text, muted,
	// while the node is collapsed ("…</div>").
	Close      string
	CloseSpans []TextSpan
	Summary    string
	Expandable bool
}
```

OutlineRow definiert, was eine Gliederung für einen einzelnen Knoten zeichnet.

### UI.AddOutlineView

```go
func (ui *UI) AddOutlineView(o OutlineViewOptions) (*OutlineView, error)
```

AddOutlineView fügt der Benutzeroberfläche eine Gliederungsansicht hinzu, wie es auch NewOutlineView und AddTree tun.

### OutlineView

```go
type OutlineView struct {
	// contains filtered or unexported fields
}
```

OutlineView ist eine virtualisierte Baumstruktur, deren Zeilen aus farbigen Abschnitten nichtproportionaler Schrift bestehen. Sie enthält Abschlusszeilen und Zusammenfassungen eingeklappter Knoten und stellt ein Dokument wie ein Markup-Inspektor dar. Alle Methoden müssen in der UI-goroutine ausgeführt werden.

#### Methoden

```go
func (t *OutlineView) ExpandAll(id string, depth int)
```

ExpandAll öffnet einen Knoten und seine Nachfahren bis zur angegebenen Anzahl von Tiefenebenen (0: nur den Knoten), ohne OnExpand aufzurufen.

```go
func (t *OutlineView) Expanded() []string
```

Expanded listet die geöffneten Knoten in keiner bestimmten Reihenfolge auf.

```go
func (t *OutlineView) Hovered() string
```

```go
func (t *OutlineView) IsExpanded(id string) bool
```

```go
func (t *OutlineView) Refresh()
```

Refresh liest die Source erneut ein und behält den Aufklappzustand sowie die Auswahl anhand der ID bei.

```go
func (t *OutlineView) Reveal(id string)
```

Reveal öffnet die Vorfahren eines Knotens und scrollt dessen Zeile in den sichtbaren Bereich, ohne die Auswahl zu ändern.

```go
func (t *OutlineView) Root() *Widget
```

```go
func (t *OutlineView) RowBounds(id string) Rect
```

RowBounds ist das Ansichtsbereichsrechteck der Zeile eines Knotens.

```go
func (t *OutlineView) RowID(index int) string
```

RowID gibt den Knoten am angegebenen Zeilenindex zurück; eine Abschlusszeile gibt ihren Knoten zurück.

```go
func (t *OutlineView) Select(id string)
```

Select macht einen Knoten sichtbar, indem es seine Vorfahren öffnet, und wählt ihn aus, ohne OnSelect aufzurufen; "" hebt die Auswahl auf.

```go
func (t *OutlineView) Selected() string
```

Selected ist die ID des ausgewählten Knotens ("", wenn keiner ausgewählt ist); Hovered ist die ID des Knotens unter dem Zeiger.

```go
func (t *OutlineView) SetExpanded(id string, expanded bool)
```

SetExpanded öffnet oder schließt einen Knoten, ohne OnExpand aufzurufen.

```go
func (t *OutlineView) SetHighlights(ids []string)
```

SetHighlights hebt Knoten (Suchtreffer) durch eine getönte Zeile hervor.

```go
func (t *OutlineView) SetSource(src OutlineSource)
```

SetSource ersetzt die Knotenquelle und erstellt die Zeilen neu. Der Aufklappzustand und die Auswahl der IDs, die auch in der neuen Source vorhanden sind, bleiben erhalten.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewOutlineView` mit einem beliebigen der oben genannten Namen aus.
