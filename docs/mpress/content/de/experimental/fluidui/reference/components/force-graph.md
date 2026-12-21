---
title: "Kraftgerichteter Graph"
description: "Ein kraftgerichteter Graph stellt Beziehungen dar. Knoten stoßen sich ab und Kanten ziehen sich an, bis sich das Layout stabilisiert. Benutzer können durch Ziehen schwenken, durch Scrollen zoomen und einen Knoten auswählen; Gruppen erhalten eigene Farben."
slug: "experimental/fluidui/reference/components/force-graph"
sourcePath: "experimental/fluidui/reference/components/force-graph.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/force-graph-dark.webp?theme=dark" alt="Ein Graph aus sieben Go-Paketen als farbige, durch Linien verbundene Kreise; das Server-Paket ist ausgewählt und wird unterhalb des Graphen namentlich genannt" width="828" height="516">
<img src="/assets/fluidui/reference/force-graph-light.webp?theme=light" alt="Ein Graph aus sieben Go-Paketen als farbige, durch Linien verbundene Kreise; das Server-Paket ist ausgewählt und wird unterhalb des Graphen namentlich genannt" width="828" height="516">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func forceGraphExample() fluidui.Element {
	status := fluidui.NewText("Choose a package", fluidui.TextProps{})
	graph := fluidui.NewForceGraph("packages", fluidui.ForceGraphProps{
		Label: "Package dependencies",
		Nodes: []fluidui.ForceGraphNode{
			{ID: "app", Label: "app", Group: "main"},
			{ID: "server", Label: "server", Group: "services"},
			{ID: "store", Label: "store", Group: "services"},
			{ID: "auth", Label: "auth", Group: "services"},
			{ID: "log", Label: "log", Group: "libraries"},
			{ID: "config", Label: "config", Group: "libraries"},
			{ID: "sql", Label: "sql", Group: "libraries"},
		},
		Edges: []fluidui.ForceGraphEdge{
			{From: "app", To: "server"}, {From: "app", To: "config"},
			{From: "server", To: "store"}, {From: "server", To: "auth"}, {From: "server", To: "log"},
			{From: "store", To: "sql"}, {From: "auth", To: "store"}, {From: "auth", To: "log"},
		},
		Selected: "server",
		OnSelect: func(id string) { status.Widget.Text = "Selected " + id },
	})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		graph.Element.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(300), NoShrink: true}),
		status)
}
```

## API

### NewForceGraph

```go
func NewForceGraph(id string, props ForceGraphProps) *ForceGraph
```

NewForceGraph erstellt ein Graphenelement. Die Anfangsdaten werden validiert und angeordnet, wenn das Element hinzugefügt wird; bei ungültigen Daten gibt AddTree einen Fehler zurück.

### ForceGraphProps

```go
type ForceGraphProps struct {
	Nodes       []ForceGraphNode
	Edges       []ForceGraphEdge
	Selected    string
	Label       string
	Description string
	NodeRadius  float64
	EdgeWidth   float64
	Colors      []color.NRGBA
	HideLabels  bool
	MinZoom     float64
	MaxZoom     float64
	OnSelect    func(string)
	OnActivate  func(string)
}
```

ForceGraphProps konfiguriert einen Beziehungsgraphen. Label und Description dienen als barrierefreier Gruppenname beziehungsweise als barrierefreie Anleitung. Colors überschreibt optional die für Gruppen verwendete Diagrammfarbpalette des Themes. HideLabels blendet Knotenbeschriftungen aus, behält aber den barrierefreien Namen sowie die Beschriftungen beim Darüberfahren und Auswählen bei.

Zeiger: Ziehen Sie in einem leeren Bereich, um zu schwenken; scrollen Sie über dem Graphen, um um die Zeigerposition herum zu zoomen; klicken Sie auf einen Knoten, um ihn auszuwählen. Tastatur: Mit den Pfeiltasten verschieben Sie die Auswahl zum nächstgelegenen Knoten in der jeweiligen Richtung, mit Pos1/Ende springen Sie zu einem Ende, mit Eingabe/Leertaste aktivieren Sie den ausgewählten Knoten und mit Escape heben Sie die Auswahl auf oder setzen die Ansicht zurück.

### ForceGraphNode

```go
type ForceGraphNode struct {
	ID, Label, Group string
	Color            color.NRGBA
	Radius           float64
}
```

ForceGraphNode ist ein einzelner anwendungseigener Knoten. ID darf nicht leer sein und muss eindeutig sein. Für Label wird standardmäßig ID verwendet. Group wählt eine Farbe aus der Palette aus; Color überschreibt sie. Radius wird in unskalierten Layouteinheiten angegeben (0 verwendet ForceGraphProps.NodeRadius).

### ForceGraphEdge

```go
type ForceGraphEdge struct {
	ID, From, To, Label string
	Weight              float64
	Color               color.NRGBA
	Width               float64
}
```

ForceGraphEdge verbindet zwei Knoten-IDs. ID und Label sind optional. Weight skaliert die Federstärke (0 verwendet 1); Width überschreibt die Strichbreite der Kante.

### ForceGraph

```go
type ForceGraph struct {
	Element Element
	// contains filtered or unexported fields
}
```

ForceGraph hält eine Graphkomponente und ihre Controller-Methoden vor. Alle Methoden müssen in der UI-Goroutine ausgeführt werden. Element bindet den Graphen in ein normales Layout ein.

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewForceGraph` mit einem beliebigen der oben genannten Namen aus.
