---
title: "Text"
description: "Text shows a run of words in the skin's body font. It wraps at the width it is given, or stays on one line and ends in an ellipsis when told to truncate."
slug: "experimental/fluidui/reference/components/text"
sourcePath: "experimental/fluidui/reference/components/text.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/text-dark.webp?theme=dark" alt="Three lines of text: a plain sentence, a larger bold line, and a long line cut short with an ellipsis" width="698" height="161">
<img src="/assets/fluidui/reference/text-light.webp?theme=light" alt="Three lines of text: a plain sentence, a larger bold line, and a long line cut short with an ellipsis" width="698" height="161">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func textExample() fluidui.Element {
	return fluidui.NewFlex("text-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewText("plain", "Text wraps at the width it is given, and a single line is only as wide as itself.", fluidui.TextProps{}),
		fluidui.NewText("heavy", "Heavier and larger", fluidui.TextProps{Size: 20, Weight: 700}),
		// Truncate keeps one line and ends it with an ellipsis where the width runs out.
		fluidui.NewText("long", "Quarterly planning notes, revised after the review with the whole design and platform teams", fluidui.TextProps{Truncate: true}).
			WithWidth(fluidui.Px(320)))
}
```

## API

### NewText

```go
func NewText(id, text string, props TextProps) Element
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

TextProps styles a Text. A Text wraps at the width layout gives it, and its height is that of the lines it wraps to; text that fits is one line, as wide as itself.

### TextAlign

```go
type TextAlign uint8
```

TextAlign places each line of a Text across its width. The zero value is the start edge, which is the right in right-to-left text.

```go
const (
	TextAlignStart TextAlign = iota
	TextAlignCenter
	TextAlignEnd
)
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewText`, with any name above.
