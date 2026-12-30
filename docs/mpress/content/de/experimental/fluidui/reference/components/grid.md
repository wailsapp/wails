---
title: "Raster"
description: "Ein Raster ordnet seine untergeordneten Elemente in ausgerichteten Zeilen und Spalten an. Die Rasterspuren können eine feste, anteilige oder vom Inhalt bestimmte Größe haben. Ein untergeordnetes Element kann in einer bestimmten Zelle beginnen und sich über mehrere Spalten oder Zeilen erstrecken."
slug: "experimental/fluidui/reference/components/grid"
sourcePath: "experimental/fluidui/reference/components/grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/grid-dark.webp?theme=dark" alt="Drei gleich große Karten in einer Zeile: Besucher, Bestellungen und Umsatz, jeweils mit einer großen Zahl, sowie darunter eine vierte Karte namens Zusammenfassung mit einer Textzeile, die sich über die gesamte Breite erstreckt" width="828" height="387">
<img src="/assets/fluidui/reference/grid-light.webp?theme=light" alt="Drei gleich große Karten in einer Zeile: Besucher, Bestellungen und Umsatz, jeweils mit einer großen Zahl, sowie darunter eine vierte Karte namens Zusammenfassung mit einer Textzeile, die sich über die gesamte Breite erstreckt" width="828" height="387">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func gridExample() fluidui.Element {
	card := func(id, title, value string) fluidui.Element {
		return fluidui.NewCard(fluidui.CardProps{Title: title}, fluidui.NewText(value, fluidui.TextProps{Size: 22, Weight: 600}).ID(id+"-value")).ID(id)
	}
	return fluidui.NewGrid(fluidui.GridStyle{
		// Three equal columns.
		Columns: []fluidui.GridTrack{fluidui.FractionTrack(1), fluidui.FractionTrack(1), fluidui.FractionTrack(1)},
	},
		card("visitors", "Visitors", "12,480"),
		card("orders", "Orders", "342"),
		card("revenue", "Revenue", "$9,120"),
		// This card starts in column one and runs to the end of the row.
		fluidui.NewCard(fluidui.CardProps{Title: "Summary"},
			fluidui.NewText("Traffic is up 8% on last week.", fluidui.TextProps{})).
			InGrid(fluidui.GridCell{Column: 1, ColumnSpan: -1})).
		WithFlex(fluidui.FlexStyle{Gap: 12})
}
```

## API

### NewGrid

```go
func NewGrid(style GridStyle, children ...Element) Element
```

### GridStyle

```go
type GridStyle struct {
	Columns, Rows       []GridTrack
	AutoColumn, AutoRow GridTrack
	JustifyItems        FlexAlign
	Dense               bool
}
```

GridStyle legt explizite Rasterspuren sowie die durch automatische Platzierung erzeugten Rasterspuren fest. Bei einem leeren Columns wird zunächst eine Spalte verwendet. Nicht angegebene Zeilen werden an ihren Inhalt angepasst. JustifyItems richtet untergeordnete Elemente horizontal aus, Flex.AlignItems vertikal. Dense füllt frühere Lücken; standardmäßig bleibt die Leserichtung von vorn nach hinten erhalten.

### GridTrack

```go
type GridTrack struct {
	Kind       GridTrackKind
	Value, Min float64
}
```

GridTrack beschreibt eine feste, vom Inhalt bestimmte oder anteilige Rasterspur. Min ist eine Untergrenze in logischen Pixeln. Beim Nullwert wird die Größe an den Inhalt angepasst.

### FixedTrack

```go
func FixedTrack(pixels float64) GridTrack
```

### FractionTrack

```go
func FractionTrack(weight float64) GridTrack
```

### ContentTrack

```go
func ContentTrack() GridTrack
```

### MinTrack

```go
func MinTrack(minimum float64, track GridTrack) GridTrack
```

### GridCell

```go
type GridCell struct {
	Column, Row, ColumnSpan, RowSpan int
	JustifySelf                      FlexAlign
}
```

GridCell verwendet einsbasierte Startpositionen; null bedeutet automatische Platzierung. Eine Spannweite von null entspricht einer Rasterspur, und -1 erstreckt sich bis zum Ende der expliziten Achse.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewGrid` mit einem beliebigen der oben genannten Namen aus.
