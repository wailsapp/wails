---
title: "Pfadleiste"
description: "Eine Pfadleiste zeigt den Pfad zu einer Datei oder einem anderen tief verschachtelten Ort an, ähnlich wie in einem Dateimanager. Ist der Pfad länger als der verfügbare Platz, bleibt sein Ende sichtbar, und jeder Schritt kann ausgewählt werden."
slug: "experimental/fluidui/reference/components/path-bar"
sourcePath: "experimental/fluidui/reference/components/path-bar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/path-bar-dark.webp?theme=dark" alt="Eine Folge aus fünf Schritten – Home, Projects, website, assets und images –, getrennt durch Winkelpfeile, wobei der letzte Schritt hervorgehoben ist; darunter steht die Aufforderung, auf einen Ordner zu klicken" width="505" height="122">
<img src="/assets/fluidui/reference/path-bar-light.webp?theme=light" alt="Eine Folge aus fünf Schritten – Home, Projects, website, assets und images –, getrennt durch Winkelpfeile, wobei der letzte Schritt hervorgehoben ist; darunter steht die Aufforderung, auf einen Ordner zu klicken" width="505" height="122">
</figure>

## Beispiel

Dies ist der Code, mit dem die obige Abbildung erstellt wurde. Er gibt ein `Element` zurück, das überall eingefügt werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func pathBarExample() fluidui.Element {
	status := fluidui.NewText("Click a folder", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPathBar(&fluidui.PathBar{
			Items: []fluidui.PathStep{
				{ID: "home", Text: "Home"},
				{ID: "projects", Text: "Projects"},
				{ID: "website", Text: "website"},
				{ID: "assets", Text: "assets"},
				{ID: "images", Text: "images"},
			},
			Active:   "images",
			OnSelect: func(id string) { status.Widget.Text = "Open " + id },
		}),
		status)
}
```

## API

### NewPathBar

```go
func NewPathBar(b *PathBar) Element
```

NewPathBar stellt eine einzige Tabulatorposition bereit. Mit Links/Rechts und Pos1/Ende wird der Tastaturcursor bewegt; Eingabe/Leertaste aktiviert ihn über OnSelect. Jeder Schritt stellt außerdem nativen Fokus und Aktivierungsaktionen für die Barrierefreiheit bereit.

### PathBar

```go
type PathBar struct {
	Items    []PathStep
	Active   string
	OnSelect func(id string)
	// contains filtered or unexported fields
}
```

PathBar ist der Zustand einer Pfadanzeige: Die Anwendung ändert Items und Active direkt und invalidiert anschließend den Host. Ist die Pfadanzeige länger als ihre Breite, bleibt ihr Ende sichtbar. Der Tastaturfokus macht den fokussierten Schritt sichtbar.

### PathStep

```go
type PathStep struct{ ID, Text string }
```

PathStep ist ein einzelner Schritt einer Brotkrümelnavigation. IDs kennzeichnen logische Schritte und sollten innerhalb der Pfadanzeige eindeutig sein.

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPathBar` mit einem beliebigen der oben genannten Namen aus.
