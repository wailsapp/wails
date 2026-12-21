---
title: "Text"
description: "Text zeigt eine Folge von Wörtern in der Fließtextschrift des Skins an. Der Text wird auf die vorgegebene Breite umgebrochen oder bleibt bei aktivierter Kürzung einzeilig und endet mit Auslassungspunkten."
slug: "experimental/fluidui/reference/components/text"
sourcePath: "experimental/fluidui/reference/components/text.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/text-dark.webp?theme=dark" alt="Drei Textzeilen: ein einfacher Satz, eine größere fett gedruckte Zeile und eine lange, mit Auslassungspunkten gekürzte Zeile" width="698" height="161">
<img src="/assets/fluidui/reference/text-light.webp?theme=light" alt="Drei Textzeilen: ein einfacher Satz, eine größere fett gedruckte Zeile und eine lange, mit Auslassungspunkten gekürzte Zeile" width="698" height="161">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einfügen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func textExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewText("Text wraps at the width it is given, and a single line is only as wide as itself.", fluidui.TextProps{}),
		fluidui.NewText("Heavier and larger", fluidui.TextProps{Size: 20, Weight: 700}),
		// Truncate keeps one line and ends it with an ellipsis where the width runs out.
		fluidui.NewText("Quarterly planning notes, revised after the review with the whole design and platform teams", fluidui.TextProps{Truncate: true}).
			WithWidth(fluidui.Px(320)))
}
```

## API

### NewText

```go
func NewText(text string, props TextProps) Element
```

### TextProps

```go
type TextProps struct {
	// Size zero uses the skin's text size.
	Size   float64
	Weight int
	// Truncate keeps the text to one line, shortened with an ellipsis to fit its width.
	Truncate bool
	// Align places each line across the width: start, centre or end.
	Align TextAlign
}
```

TextProps legt den Stil eines Text fest. Ein Text wird auf die vom Layout vorgegebene Breite umgebrochen; seine Höhe entspricht der Höhe der dabei entstehenden Zeilen. Text, der in die Breite passt, bleibt einzeilig und ist so breit wie sein Inhalt.

### TextAlign

```go
type TextAlign uint8
```

TextAlign richtet jede Zeile eines Text über dessen Breite aus. Der Nullwert entspricht der Anfangskante, die bei von rechts nach links geschriebenem Text rechts liegt.

```go
const (
	TextAlignStart TextAlign = iota
	TextAlignCenter
	TextAlignEnd
)
```

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewText` mit einem beliebigen der oben genannten Namen aus.
