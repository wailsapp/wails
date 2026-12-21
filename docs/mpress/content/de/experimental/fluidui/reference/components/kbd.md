---
title: "Tastenkappe"
description: "Kbd zeichnet eine Tastenkappe, sodass Hilfetexte und Menüs ein Tastenkürzel als die Tasten darstellen können, die eine Person drückt. Verwenden Sie für jede Taste ein eigenes Kbd."
slug: "experimental/fluidui/reference/components/kbd"
sourcePath: "experimental/fluidui/reference/components/kbd.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/kbd-dark.webp?theme=dark" alt="Zwei Textzeilen, jeweils gefolgt von Tastenkappen: Speichern mit Strg und S sowie Befehlspalette mit den Tasten Befehl, Umschalt und P" width="308" height="118">
<img src="/assets/fluidui/reference/kbd-light.webp?theme=light" alt="Zwei Textzeilen, jeweils gefolgt von Tastenkappen: Speichern mit Strg und S sowie Befehlspalette mit den Tasten Befehl, Umschalt und P" width="308" height="118">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func kbdExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Save", fluidui.TextProps{}),
			fluidui.NewKbd("Ctrl"), fluidui.NewKbd("S")).ID("save"),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Command palette", fluidui.TextProps{}),
			fluidui.NewKbd("⌘").ID("cmd"), fluidui.NewKbd("⇧"), fluidui.NewKbd("P")))
}
```

## API

### NewKbd

```go
func NewKbd(text string) Element
```

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewKbd` mit einem beliebigen der oben genannten Namen aus.
