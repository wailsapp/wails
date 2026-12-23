---
title: "Trennlinie"
description: "Eine Trennlinie ist eine dünne Linie, die Inhalte innerhalb einer Spalte oder zwischen benachbarten Elementen in einer Zeile voneinander trennt. Legen Sie ihre Höhe auf ein Pixel fest, damit sie horizontal verläuft, oder ihre Breite auf ein Pixel und eine Höhe, damit sie zwischen Elementen steht."
slug: "experimental/fluidui/reference/components/separator"
sourcePath: "experimental/fluidui/reference/components/separator.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/separator-dark.webp?theme=dark" alt="Eine Überschrift mit Unterzeile, eine horizontale Linie und darunter die drei Links „Dokumentation“, „Quellcode“ und „Blog“, die durch kurze vertikale Linien getrennt sind" width="503" height="189">
<img src="/assets/fluidui/reference/separator-light.webp?theme=light" alt="Eine Überschrift mit Unterzeile, eine horizontale Linie und darunter die drei Links „Dokumentation“, „Quellcode“ und „Blog“, die durch kurze vertikale Linien getrennt sind" width="503" height="189">
</figure>

## Beispiel

Dies ist der Code, mit dem die Abbildung oben erstellt wurde. Er gibt ein `Element` zurück, das Sie überall dort einfügen können, wo die Baumstruktur eines Fensters ein solches Element akzeptiert.

```go
func separatorExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(320)},
		fluidui.NewTypography("Wails", fluidui.TypographyProps{Style: fluidui.Heading4}).ID("name"),
		fluidui.NewText("Desktop apps in Go.", fluidui.TextProps{}),
		fluidui.NewSeparator().WithHeight(fluidui.Px(1)),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter, Height: fluidui.Px(20)},
			fluidui.NewText("Docs", fluidui.TextProps{}),
			fluidui.NewSeparator().WithWidth(fluidui.Px(1)).WithHeight(fluidui.Px(16)),
			fluidui.NewText("Source", fluidui.TextProps{}),
			fluidui.NewSeparator().WithWidth(fluidui.Px(1)).WithHeight(fluidui.Px(16)),
			fluidui.NewText("Blog", fluidui.TextProps{})))
}
```

## API

### NewSeparator

```go
func NewSeparator() Element
```

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSeparator` mit einem beliebigen der oben genannten Namen aus.
