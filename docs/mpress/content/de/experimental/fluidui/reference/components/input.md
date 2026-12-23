---
title: "Eingabefeld"
description: "Ein Eingabefeld ist ein einzeiliges Textfeld. Es meldet jede Änderung, kann einen Platzhalter anzeigen und als ungültig markiert werden."
slug: "experimental/fluidui/reference/components/input"
sourcePath: "experimental/fluidui/reference/components/input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-dark.webp?theme=dark" alt="Ein mit „Ihr Name“ beschriftetes Texteingabefeld mit dem Platzhalter „Ada Lovelace“, darunter eine Begrüßungszeile sowie ein mit „E-Mail“ beschriftetes Eingabefeld, das ada@example enthält und als ungültig rot umrandet ist" width="503" height="268">
<img src="/assets/fluidui/reference/input-light.webp?theme=light" alt="Ein mit „Ihr Name“ beschriftetes Texteingabefeld mit dem Platzhalter „Ada Lovelace“, darunter eine Begrüßungszeile sowie ein mit „E-Mail“ beschriftetes Eingabefeld, das ada@example enthält und als ungültig rot umrandet ist" width="503" height="268">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das du überall dort einsetzen kannst, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func inputExample() fluidui.Element {
	greeting := fluidui.NewText("Hello, stranger!", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(320)},
		fluidui.NewLabel("Your name").For("name"),
		fluidui.NewInput(fluidui.InputProps{
			Placeholder: "Ada Lovelace",
			OnChange: func(name string) {
				if name == "" {
					name = "stranger"
				}
				greeting.Widget.Text = "Hello, " + name + "!"
			},
		}).ID("name"),
		greeting,
		fluidui.NewLabel("Email").For("email"),
		// Invalid marks the value as wrong with a red outline.
		fluidui.NewInput(fluidui.InputProps{Value: "ada@example", Invalid: true}).ID("email"))
}
```

## API

### NewInput

```go
func NewInput(props InputProps) Element
```

### InputProps

```go
type InputProps struct {
	Value, Placeholder string
	Disabled, Invalid  bool
	// Resizable adds a drag grip so users can change a Textarea's height.
	// Textareas are fixed-size by default; Inputs ignore it.
	Resizable bool
	// LineNumbers adds a gutter to a Textarea. Wrapped continuations share the
	// source line's number; Inputs ignore this option.
	LineNumbers        bool
	OnChange, OnCommit func(string)
}
```

Um diese API in einem Terminal zu lesen, führe `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInput` mit einem beliebigen der oben genannten Namen aus.
