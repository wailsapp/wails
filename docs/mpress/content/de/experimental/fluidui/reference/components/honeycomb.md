---
title: "Wabenraster"
description: "Ein Wabenraster zeigt einen Wert pro Kachel als Raster aus Sechsecken, die von niedrigen bis zu hohen Werten eingefärbt sind, sowie eine Legende und einen Tooltip, der beim Zeigen auf eine Kachel deren Namen angibt. Benutzer können eine Kachel mit dem Zeiger oder den Pfeiltasten auswählen und sie mit der Eingabe- oder Leertaste aktivieren. Gib Colors oder eine ColorMap an; andernfalls werden die Diagrammfarben des Themes verwendet."
slug: "experimental/fluidui/reference/components/honeycomb"
sourcePath: "experimental/fluidui/reference/components/honeycomb.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/honeycomb-dark.webp?theme=dark" alt="Ein Raster mit Titel aus sechseckigen Kacheln, eine pro Stadt, die jeweils ihre Bestellanzahl anzeigen und abhängig von dieser Zahl von hellem bis zu kräftigem Violett eingefärbt sind; darunter befindet sich eine Legende von 18 bis 95" width="737" height="471">
<img src="/assets/fluidui/reference/honeycomb-light.webp?theme=light" alt="Ein Raster mit Titel aus sechseckigen Kacheln, eine pro Stadt, die jeweils ihre Bestellanzahl anzeigen und abhängig von dieser Zahl von hellem bis zu kräftigem Violett eingefärbt sind; darunter befindet sich eine Legende von 18 bis 95" width="737" height="471">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das du überall dort einfügen kannst, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func honeycombExample() fluidui.Element {
	orders := []fluidui.HoneycombTile{
		{Key: "lis", Label: "Lisbon", Value: 42}, {Key: "mad", Label: "Madrid", Value: 77},
		{Key: "par", Label: "Paris", Value: 95}, {Key: "ams", Label: "Amsterdam", Value: 61},
		{Key: "ber", Label: "Berlin", Value: 88}, {Key: "cph", Label: "Copenhagen", Value: 23},
		{Key: "rom", Label: "Rome", Value: 54}, {Key: "vie", Label: "Vienna", Value: 36},
		{Key: "prg", Label: "Prague", Value: 18}, {Key: "war", Label: "Warsaw", Value: 47},
		{Key: "sto", Label: "Stockholm", Value: 29}, {Key: "dub", Label: "Dublin", Value: 66},
	}
	return fluidui.NewHoneycomb(fluidui.HoneycombProps{
		Options: fluidui.HoneycombOptions{
			Title: "Orders by city",
			Tiles: orders,
			// Low to high: a sequential scale reads as more or less, where the
			// theme's chart colours, made for telling series apart, do not.
			Colors: []color.NRGBA{{R: 0x9d, G: 0x93, B: 0xe8, A: 0xff}, {R: 0x3b, G: 0x2a, B: 0xa8, A: 0xff}},
		},
	}).WithWidth(fluidui.Px(520)).WithHeight(fluidui.Px(340))
}
```

## API

### NewHoneycomb

```go
func NewHoneycomb(props HoneycombProps) Element
```

NewHoneycomb stellt Werte als Diagramm aus sechseckigen Kacheln dar, die von niedrigen bis zu hohen Werten eingefärbt sind. Es enthält eine Legende, einen Tooltip beim Zeigen mit dem Zeiger und eine Auswahl, die sich per Tastatur verschieben lässt. Es verwaltet eine Kopie der Kacheln.

### HoneycombProps

```go
type HoneycombProps struct {
	Options     HoneycombOptions
	Label       string
	Description string
	OnChange    func(HoneycombSelection)
	OnClear     func()
	OnActivate  func(HoneycombSelection)
}
```

HoneycombProps konfiguriert NewHoneycomb. Label und Description benennen das Diagramm für Hilfstechnologien; Label verwendet standardmäßig den Titel. OnChange empfängt eine neue Auswahl, OnClear eine aufgehobene Auswahl und OnActivate die Betätigung der Eingabe- oder Leertaste auf der ausgewählten Kachel.

### HoneycombOptions

```go
type HoneycombOptions struct {
	Tiles                               []HoneycombTile
	Title, Description                  string
	HideLegend, HideTooltip, HideValues bool
	Min, Max                            *float64
	Colors                              []color.NRGBA
	ColorMap                            func(value, min, max float64) color.NRGBA
	ValueFormat                         func(float64) string
	Selection                           *HoneycombSelection
	// contains filtered or unexported fields
}
```

HoneycombOptions beschreibt ein datengesteuertes Diagramm aus sechseckigen Kacheln. Werte werden mit ColorMap auf Farben abgebildet, wenn diese festgelegt ist, andernfalls mit Colors und sonst mit der Diagrammfarbpalette des Themes. Colors wird als Farbverlauf von niedrigen zu hohen Werten mit linearer Interpolation behandelt. Min/Max können diesen Wertebereich optional überschreiben. Die Standardpalette des Themes wird im dunklen Modus umgekehrt, damit größere Werte hell bleiben.

Beim Bewegen des Mauszeigers über eine Kachel werden deren Details angezeigt; ein Klick oder die Tastaturnavigation aktualisiert Selection und löst ein Change-Ereignis aus. Die Eingabetaste bzw. die Leertaste löst Commit aus. Bei leerem Tiles wird ausdrücklich ein leerer Zustand dargestellt. Options und die Daten dürfen während Draw nicht verändert werden.

### HoneycombTile

```go
type HoneycombTile struct {
	Key, Label       string
	Value            float64
	Color, DarkColor color.NRGBA
}
```

HoneycombTile ist ein einzelner Wert in einer Anordnung aus sechseckigen Kacheln. Key muss eindeutig und darf nicht leer sein; Label verwendet standardmäßig Key. Color und DarkColor können die Abbildung des Werts auf eine Farbe für diese Kachel optional überschreiben. Ein Alphawert von null bedeutet „die Abbildung verwenden“.

### HoneycombSelection

```go
type HoneycombSelection struct {
	Index      int
	Key, Label string
	Value      float64
}
```

HoneycombSelection identifiziert eine Kachel anhand ihres Index im Datensatz. Key, Label und Value werden aus dem Datensatz aktualisiert und enthalten daher nie veraltete Anwendungswerte.

### UI.HoneycombSelection

```go
func (ui *UI) HoneycombSelection(id string) (HoneycombSelection, bool)
```

HoneycombSelection gibt die ausgewählte Kachel des Wabenrasters mit der angegebenen id zurück, nicht die Kachel unter dem Zeiger. Ist keine ausgewählt, gibt die Funktion false zurück.

### UI.SetHoneycombSelection

```go
func (ui *UI) SetHoneycombSelection(id string, index int) error
```

SetHoneycombSelection wählt die Kachel am angegebenen index im Wabenraster mit der angegebenen id aus und löst Change aus, wenn sich die Auswahl dadurch ändert. Übergib -1, um die Auswahl aufzuheben.

Um diese API in einem Terminal zu lesen, führe `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoneycomb` mit einem beliebigen der oben genannten Namen aus.
