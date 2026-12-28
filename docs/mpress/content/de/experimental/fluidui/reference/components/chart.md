---
title: "Diagramm"
description: "Ein Diagramm stellt Zahlen als Linien-, Flächen-, Balken-, Kreis-, Ring- oder Radialdiagramm oder als Treemap dar. Es verfügt über Achsen, eine Legende und Tooltips. Benutzer können einen Wert mit dem Zeiger oder der Tastatur auswählen."
slug: "experimental/fluidui/reference/components/chart"
sourcePath: "experimental/fluidui/reference/components/chart.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/chart-dark.webp?theme=dark" alt="Ein Balkendiagramm der monatlichen Besuche über sechs Monate mit einem blauen Web-Balken und einem zweiten Mobil-Balken für jeden Monat, einer Legende und einer Linie darunter" width="800" height="459">
<img src="/assets/fluidui/reference/chart-light.webp?theme=light" alt="Ein Balkendiagramm der monatlichen Besuche über sechs Monate mit einem blauen Web-Balken und einem zweiten Mobil-Balken für jeden Monat, einer Legende und einer Linie darunter" width="800" height="459">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einfügen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func chartExample() fluidui.Element {
	status := fluidui.NewText("Choose a point or bar", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewChart(fluidui.ChartProps{
			Options: fluidui.ChartOptions{
				Type:   fluidui.ChartBar,
				Title:  "Visits per month",
				Labels: []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"},
				Series: []fluidui.ChartSeries{
					{Key: "web", Label: "Web", Values: []float64{186, 305, 237, 173, 209, 314}},
					{Key: "mobile", Label: "Mobile", Values: []float64{80, 200, 120, 190, 130, 140}},
				},
			},
			OnChange: func(s fluidui.ChartSelection) {
				status.Widget.Text = fmt.Sprintf("%s, %s: %.0f", s.Label, s.SeriesKey, s.Value)
			},
		}).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(280), NoShrink: true}),
		status)
}
```

## API

### NewChart

```go
func NewChart(props ChartProps) Element
```

NewChart hält eine Kopie des Datensatzes und rendert native Diagrammgeometrie auf der GPU.

### ChartProps

```go
type ChartProps struct {
	Options  ChartOptions
	OnChange func(ChartSelection)
	OnClear  func()
}
```

### ChartOptions

```go
type ChartOptions struct {
	Type   ChartType
	Labels []string
	Series []ChartSeries
	// Nodes is the hierarchy rendered by ChartTreemap. A branch is sized by the
	// sum of its positive children, or by its own Value when that is larger.
	// Nonpositive leaves are omitted; negative values are rejected. Colors
	// optionally supplies the top-level palette.
	Nodes                             []ChartNode
	Title, Description                string
	HideAxes, HideLegend, HideTooltip bool
	Min, Max                          *float64
	Colors                            []color.NRGBA
	ValueFormat                       func(float64) string
	Selection                         *ChartSelection

}
```

ChartOptions beschreibt kategoriale Daten. Linien-, Flächen- und gruppierte Balkendiagramme unterstützen mehrere Datenreihen. Kreis-, Ring- und Radialdiagramme unterstützen eine nichtnegative Datenreihe; Colors kann optional für jede Kategorie eine Farbe angeben. Ein Radialdiagramm stellt jeden Wert als konzentrischen Fortschrittsbogen relativ zu Max (oder zum größten Wert) dar. Treemap-Diagramme verwenden Nodes anstelle von Labels und Series und ordnen hierarchische Werte als verschachtelte Rechtecke an.

Kartesische Wertebereiche schließen null ein, sofern Min/Max die Grenzen nicht überschreiben. Achsen, Legenden und Tooltips sind standardmäßig sichtbar. Die Auswahl wird durch Klicken oder Tastaturnavigation aktualisiert; das Zeigen auf ein Element ist nur vorübergehend. Change enthält ChartSelection oder nil, wenn Escape die Auswahl aufhebt. Optionen und Daten dürfen während Draw nicht verändert werden.

### ChartSeries

```go
type ChartSeries struct {
	Key, Label       string
	Values           []float64
	Color, DarkColor color.NRGBA
}
```

ChartSeries ordnet jedem Eintrag in ChartOptions.Labels einen Wert zu. Wenn keine Farbe angegeben ist, wird die Palette des Themes verwendet; DarkColor überschreibt Color optional im Dunkelmodus.

### ChartType

```go
type ChartType string
```

ChartType wählt eine native Diagrammgeometrie aus. Der Nullwert steht für ein Liniendiagramm.

```go
const (
	ChartLine    ChartType = "line"
	ChartArea    ChartType = "area"
	ChartBar     ChartType = "bar"
	ChartPie     ChartType = "pie"
	ChartDonut   ChartType = "donut"
	ChartRadial  ChartType = "radial"
	ChartTreemap ChartType = "treemap"
)
```

### ChartNode

```go
type ChartNode struct {
	Key, Label       string
	Value            float64
	Color, DarkColor color.NRGBA
	Children         []ChartNode
}
```

ChartNode ist ein Rechteck in einer ChartTreemap-Hierarchie. Key darf nicht leer sein und muss im gesamten Baum eindeutig sein; Label verwendet standardmäßig Key. Bei einem Blatt mit einem nichtpositiven Value werden der Wert und das zugehörige Rechteck weggelassen. Die Größe eines Zweigs ergibt sich aus der Summe seiner Kindelemente oder aus seinem eigenen Value, wenn dieser größer ist; die Differenz bleibt als unbeschriftete Fläche frei. Color und DarkColor färben den Knoten und seine Nachkommen ein, sofern ein Nachkomme keine eigene Farbe angibt.

### ChartSelection

```go
type ChartSelection struct {
	Index, Series    int
	Label, SeriesKey string
	Value            float64
	Key, Path        string
}
```

ChartSelection bezeichnet einen tatsächlichen Wert und keine Bildschirmkoordinate. Die Indizes sind maßgeblich; Beschriftungen und Value werden anhand des Datensatzes aktualisiert. Treemap-Auswahlen enthalten außerdem den Key des Knotens und seinen Path von der Wurzel bis zum Knoten.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewChart` mit einem beliebigen der oben genannten Namen aus.
