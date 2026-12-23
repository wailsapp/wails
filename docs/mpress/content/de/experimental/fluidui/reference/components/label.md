---
title: "Beschriftung"
description: "Eine Beschriftung ist der sichtbare Name eines Steuerelements. Wird sie mit For verknüpft, fokussiert ein Klick auf die Beschriftung das Steuerelement und weist ihm seinen barrierefreien Namen zu."
slug: "experimental/fluidui/reference/components/label"
sourcePath: "experimental/fluidui/reference/components/label.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/label-dark.webp?theme=dark" alt="Die Beschriftung E-Mail-Adresse über einem leeren Texteingabefeld mit dem Platzhalter name@example.com" width="475" height="134">
<img src="/assets/fluidui/reference/label-light.webp?theme=light" alt="Die Beschriftung E-Mail-Adresse über einem leeren Texteingabefeld mit dem Platzhalter name@example.com" width="475" height="134">
</figure>

## Beispiel

Dies ist der Code, mit dem die obige Abbildung erstellt wurde. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func labelExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(300)},
		// For links the label to its control: clicking the label focuses it.
		fluidui.NewLabel("Email address").For("email"),
		fluidui.NewInput(fluidui.InputProps{Placeholder: "name@example.com"}).ID("email"))
}
```

## API

### NewLabel

```go
func NewLabel(text string) Element
```

### Element.For

```go
func (e Element) For(controlID string) Element
```

For sorgt dafür, dass ein Label als Beschriftung des Steuerelements mit der angegebenen ID fungiert: Durch Betätigen der Beschriftung wird das Steuerelement fokussiert und bei einer Checkbox, einem Switch, einem Radio oder einem Toggle wie bei einem Klick auf das Steuerelement selbst aktiviert.

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewLabel` mit einem der obigen Namen aus.
