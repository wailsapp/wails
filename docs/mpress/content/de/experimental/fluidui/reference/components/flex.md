---
title: "Flex"
description: "Ein Flex-Container ordnet seine Kindelemente mit einem Abstand dazwischen in einer Zeile oder Spalte an und verteilt den freien Platz. Er ist der Grundbaustein der meisten Layouts und führt Umbruch, Ausrichtung und Verteilung wie CSS Flexbox aus."
slug: "experimental/fluidui/reference/components/flex"
sourcePath: "experimental/fluidui/reference/components/flex.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/flex-dark.webp?theme=dark" alt="Eine Release-Karte: eine Zeile mit dem Titel Release 2.4 sowie den Schaltflächen Teilen und Veröffentlichen rechts, eine umgebrochene Zeile mit Tags, eine Trennlinie und eine Fußzeile mit einem Datum links und einer Größe rechts" width="829" height="219">
<img src="/assets/fluidui/reference/flex-light.webp?theme=light" alt="Eine Release-Karte: eine Zeile mit dem Titel Release 2.4 sowie den Schaltflächen Teilen und Veröffentlichen rechts, eine umgebrochene Zeile mit Tags, eine Trennlinie und eine Fußzeile mit einem Datum links und einer Größe rechts" width="829" height="219">
</figure>

## Beispiel

Dies ist der Code, der die Abbildung oben erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einfügen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func flexExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		// A row: the title takes the free space and the buttons keep their size.
		fluidui.NewFlex(fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 8},
			fluidui.NewText("Release 2.4", fluidui.TextProps{Size: 18, Weight: 600}).WithFlex(fluidui.FlexStyle{Grow: 1}),
			fluidui.NewButton("Share", fluidui.ButtonProps{Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: lucide.Share2}}),
			fluidui.NewButton("Publish", fluidui.ButtonProps{})),
		// Wrap lets the tags continue on the next line when they run out of room.
		fluidui.NewFlex(fluidui.FlexStyle{Wrap: fluidui.Wrap, Gap: 6},
			fluidui.NewBadge("performance", fluidui.Secondary),
			fluidui.NewBadge("accessibility", fluidui.Secondary),
			fluidui.NewBadge("windows", fluidui.Outline),
			fluidui.NewBadge("macos", fluidui.Outline),
			fluidui.NewBadge("linux", fluidui.Outline),
			fluidui.NewBadge("breaking change", fluidui.Destructive)),
		fluidui.NewSeparator(),
		// Justify spreads the free space between the items.
		fluidui.NewFlex(fluidui.FlexStyle{Justify: fluidui.SpaceBetween, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Released 12 November", fluidui.TextProps{Size: 12}),
			fluidui.NewText("18.4 MB", fluidui.TextProps{Size: 12})))
}
```

## API

### NewFlex

```go
func NewFlex(style FlexStyle, children ...Element) Element
```

NewFlex ordnet seine Kindelemente mit der vorhandenen Flex-Layout-Engine an.

### FlexStyle

```go
type FlexStyle struct {
	Direction                           FlexDirection
	Wrap                                FlexWrap
	Justify                             FlexJustify
	AlignItems, AlignContent, AlignSelf FlexAlign
	Gap, RowGap, ColumnGap              float64
	Padding, Margin                     Edges
	AutoMargin                          AutoMargins
	Grow, Shrink                        float64
	NoShrink                            bool
	// AspectRatio is the preferred border-box width/height ratio. Zero is auto
	// (ImageKind uses its bitmap's natural ratio);
	// a positive finite ratio supplies an automatic dimension from the other
	// dimension. Two definite dimensions and cross-axis stretching take precedence.
	AspectRatio                              float64
	Basis, Width, Height                     Length
	MinWidth, MinHeight, MaxWidth, MaxHeight Length
	Order                                    int
	Position                                 FlexPosition
	Left, Right, Top, Bottom                 Length
}
```

FlexStyle stellt sowohl Container- als auch Elementeigenschaften bereit. FlexKind ordnet seine Kindelemente an; andere Widget-Typen verwenden nur die Elementeigenschaften. Width und Height sind Längen des Rahmenrechtecks. Automatische Mindestabmessungen sind null. Der Nullwert von Shrink bedeutet 1; NoShrink deaktiviert das Schrumpfen ausdrücklich. Das Layout verwendet weder eine externe Engine noch Rust, Cgo oder eine zusätzliche native Bibliothek.

### Edges

```go
type Edges struct{ Top, Right, Bottom, Left float64 }
```

### Length

```go
type Length struct {
	Value float64
	Unit  LengthUnit
}
```

Der Nullwert von Length ist auto. Percent verwendet Werte wie Percent(50), nicht .5.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewFlex` mit einem beliebigen der oben genannten Namen aus.
