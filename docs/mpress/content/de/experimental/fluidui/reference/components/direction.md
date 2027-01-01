---
title: "Schreibrichtung"
description: "Ein Richtungscontainer legt die Leserichtung für seinen gesamten Inhalt fest. Bei einer Schreibrichtung von rechts nach links werden Zeilen, Innenabstände, Ausrichtung und Text gespiegelt, sodass eine arabische oder hebräische Benutzeroberfläche von rechts verläuft."
slug: "experimental/fluidui/reference/components/direction"
sourcePath: "experimental/fluidui/reference/components/direction.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/direction-dark.webp?theme=dark" alt="Ein Formular mit Schreibrichtung von rechts nach links: rechts eine arabische Beschriftung für den Benutzernamen, ein Textfeld mit arabischem Platzhaltertext sowie zwei arabisch beschriftete Schaltflächen für Speichern und Abbrechen, beginnend am rechten Rand" width="807" height="200">
<img src="/assets/fluidui/reference/direction-light.webp?theme=light" alt="Ein Formular mit Schreibrichtung von rechts nach links: rechts eine arabische Beschriftung für den Benutzernamen, ein Textfeld mit arabischem Platzhaltertext sowie zwei arabisch beschriftete Schaltflächen für Speichern und Abbrechen, beginnend am rechten Rand" width="807" height="200">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das überall eingesetzt werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func directionExample() fluidui.Element {
	return fluidui.NewDirection(fluidui.RightToLeft,
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(8)},
			fluidui.NewText("اسم المستخدم", fluidui.TextProps{}),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "اكتب اسمك"}),
			// A row runs from the right, and "start" is the right edge.
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("حفظ", fluidui.ButtonProps{}),
				fluidui.NewButton("إلغاء", fluidui.ButtonProps{Variant: fluidui.Outline}))))
}
```

## API

### NewDirection

```go
func NewDirection(direction Direction, children ...Element) Element
```

NewDirection legt den vererbten visuellen Fluss und die logische Ausrichtung fest. Widgets und Stile im Besitz des Aufrufers bleiben unverändert; die effektiven Stile werden während des Layouts abgeleitet. Verschachtelte Richtungscontainer überschreiben die Richtung ihres übergeordneten Containers.

### Direction

```go
type Direction string
```

Direction stellt Komponenten, die dies unterstützen, einen vererbten visuellen Fluss bereit. Ein leerer Wert übernimmt die geerbte Richtung; ein Wurzelelement ohne Überschreibung verwendet LeftToRight. Direction legt außerdem die Textrichtung fest und spiegelt logische Flex-Innenabstände, Innenabstände, Außenabstände, den Zeilenfluss und die Ausrichtung. Verschachtelte Richtungscontainer überschreiben die Richtung ihrer übergeordneten Container.

```go
const (
	LeftToRight Direction = "ltr"
	RightToLeft Direction = "rtl"
)
```

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDirection` mit einem beliebigen der oben aufgeführten Namen aus.
