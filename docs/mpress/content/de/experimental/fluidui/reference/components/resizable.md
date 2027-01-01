---
title: "Größenveränderlich"
description: "Größenveränderliche Bereiche werden nebeneinander oder untereinander angeordnet und durch verschiebbare Trennlinien getrennt. Für Bereiche lassen sich Größenbeschränkungen festlegen, und sie können eingeklappt werden. Die Trennlinie lässt sich auch per Tastatur bedienen."
slug: "experimental/fluidui/reference/components/resizable"
sourcePath: "experimental/fluidui/reference/components/resizable.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/resizable-dark.webp?theme=dark" alt="Zwei Karten nebeneinander, links „Ordner“ und rechts „Nachricht“, dazwischen eine Trennlinie mit Griff" width="828" height="308">
<img src="/assets/fluidui/reference/resizable-light.webp?theme=light" alt="Zwei Karten nebeneinander, links „Ordner“ und rechts „Nachricht“, dazwischen eine Trennlinie mit Griff" width="828" height="308">
</figure>

## Beispiel

Dies ist der Code, mit dem die obige Abbildung erstellt wurde. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo die Baumstruktur eines Fensters ein solches Element akzeptiert.

```go
func resizableExample() fluidui.Element {
	return fluidui.NewResizable(fluidui.ResizableProps{
		Options: fluidui.ResizableOptions{
			WithHandle: true,
			// Sizes are percentages, keyed by the panel's ID.
			Panels: map[string]fluidui.ResizablePanelOptions{
				"folders": {Size: 35, MinSize: 20, MaxSize: 60},
			},
		},
	},
		fluidui.NewCard(fluidui.CardProps{Title: "Folders", Description: "Drag the divider."},
			fluidui.NewText("Inbox, Sent, Drafts", fluidui.TextProps{})),
		fluidui.NewCard(fluidui.CardProps{Title: "Message", Description: "Or focus it and use the arrow keys."},
			fluidui.NewText("Hello, the new build is ready for review.", fluidui.TextProps{})).ID("message")).
		WithFlex(fluidui.FlexStyle{Height: fluidui.Px(180)})
}
```

## API

### NewResizable

```go
func NewResizable(props ResizableProps, panels ...Element) Element
```

### ResizableProps

```go
type ResizableProps struct {
	Options            ResizableOptions
	OnChange, OnCommit func([]ResizablePanelSize)
}
```

### ResizableOptions

```go
type ResizableOptions struct {
	Vertical, WithHandle bool
	KeyboardStep         float64
	Panels               map[string]ResizablePanelOptions
	// contains filtered or unexported fields
}
```

ResizableOptions ordnet die direkten untergeordneten Elemente der Gruppe als zugeschnittene Bereiche an. Panels ist nach der ID des untergeordneten Elements indiziert. Nicht angegebene untergeordnete Elemente erhalten automatisch gleiche Größen ohne Einschränkungen. Beim Ändern der Gruppen- oder Fenstergröße bleiben die Größen prozentual erhalten. Trennlinien unterstützen das Ziehen mit dem Zeiger, die Pfeiltasten (KeyboardStep %, Standardwert 5), Pos1/Ende sowie die Eingabetaste zum Einklappen oder Wiederherstellen des vorangehenden Bereichs. Escape bricht einen aktiven Ziehvorgang ab.

### ResizablePanelOptions

```go
type ResizablePanelOptions struct {
	Size, MinSize, MaxSize float64
	Collapsible, Collapsed bool
	CollapsedSize          float64
}
```

ResizablePanelOptions beschreibt die prozentualen Anteile am verfügbaren Platz der Gruppe nach Abzug ihrer ein Pixel breiten Trennlinien. Size=0 steht für automatische Größenbestimmung; MaxSize=0 bedeutet 100. Ein eingeklappter Bereich verwendet CollapsedSize; andernfalls bleibt seine Größe zwischen MinSize und MaxSize.

### ResizablePanelSize

```go
type ResizablePanelSize struct {
	ID        string
	Size      float64
	Collapsed bool
}
```

ResizablePanelSize ist ein Eintrag des kopierten \[]ResizablePanelSize, das von Change- und Commit-Ereignissen übertragen wird. Change folgt auf ein neues Layout; Commit beendet eine Größenänderung per Zeiger oder Tastatur. CancelPointer/Escape stellt das ursprüngliche Layout des Ziehvorgangs wieder her.

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewResizable` mit einem beliebigen der oben genannten Namen aus.
