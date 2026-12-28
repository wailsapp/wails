---
title: "Boxmodell"
description: "Ein Boxmodelldiagramm stellt Außenabstand, Rahmen, Innenabstand und Inhaltsgröße eines Elements wie die Entwicklerwerkzeuge eines Browsers als verschachtelte Boxen dar."
slug: "experimental/fluidui/reference/components/box-model"
sourcePath: "experimental/fluidui/reference/components/box-model.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/box-model-dark.webp?theme=dark" alt="Verschachtelte Boxen mit den Beschriftungen Außenabstand, Rahmen und Innenabstand um eine Inhaltsbox mit den Abmessungen 320 × 96" width="817" height="352">
<img src="/assets/fluidui/reference/box-model-light.webp?theme=light" alt="Verschachtelte Boxen mit den Beschriftungen Außenabstand, Rahmen und Innenabstand um eine Inhaltsbox mit den Abmessungen 320 × 96" width="817" height="352">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung gezeichnet. Er gibt ein `Element` zurück, das Sie überall einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func boxModelExample() fluidui.Element {
	return fluidui.NewBoxModel(&fluidui.BoxModelValues{
		Present: true,
		Margin:  [4]float64{16, 24, 16, 24},
		Border:  [4]float64{1, 1, 1, 1},
		Padding: [4]float64{12, 16, 12, 16},
		Width:   320,
		Height:  96,
	}).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(220), NoShrink: true})
}
```

## API

### NewBoxModel

```go
func NewBoxModel(values *BoxModelValues) Element
```

NewBoxModel zeichnet die verschachtelten Boxen für Außenabstand, Rahmen, Innenabstand und Inhalt aus den \*-Werten, die die Anwendung direkt aktualisiert (und anschließend den Host invalidiert). Wenn Hover festgelegt ist, meldet OnHover beim Bewegen des Mauszeigers über einen Ring diesen als „margin“, „border“, „padding“, „content“ oder „“.

### BoxModelValues

```go
type BoxModelValues struct {
	Margin, Border, Padding [4]float64
	Width, Height           float64
	Present                 bool
	// Position names the element's position when it is not static, for the
	// diagram's caption.
	Position string
}
```

BoxModelValues enthält die Werte, die ein Boxmodelldiagramm darstellt: die verwendeten Kanten oben, rechts, unten und links sowie die Inhaltsgröße. Bei einem Element ohne Box ist Present auf false gesetzt.

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBoxModel` mit einem beliebigen der oben genannten Namen aus.
