---
title: "Typografie"
description: "Typografie ist Text mit einer bestimmten Rolle: Überschrift, Einleitungsabsatz, Fließtext, Zitat oder zurückhaltender Hinweis. Jede Rolle bezieht Größe, Strichstärke und Farbe aus dem Skin. So behält eine Seite einen einheitlichen Rhythmus, ohne dass Größen manuell gewählt werden müssen."
slug: "experimental/fluidui/reference/components/typography"
sourcePath: "experimental/fluidui/reference/components/typography.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/typography-dark.webp?theme=dark" alt="Eine große Überschrift, eine kleinere Abschnittsüberschrift, ein Einleitungsabsatz, Fließtext, ein eingerücktes Zitat und ein zurückhaltender Hinweis, vom größten bis zum kleinsten Element" width="814" height="430">
<img src="/assets/fluidui/reference/typography-light.webp?theme=light" alt="Eine große Überschrift, eine kleinere Abschnittsüberschrift, ein Einleitungsabsatz, Fließtext, ein eingerücktes Zitat und ein zurückhaltender Hinweis, vom größten bis zum kleinsten Element" width="814" height="430">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func typographyExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewTypography("Project FluidUI", fluidui.TypographyProps{Style: fluidui.Heading1}),
		fluidui.NewTypography("Getting started", fluidui.TypographyProps{Style: fluidui.Heading3}),
		fluidui.NewTypography("Build a desktop app with one codebase and a native look.", fluidui.TypographyProps{Style: fluidui.Lead}),
		fluidui.NewTypography("Typography picks the size, weight and colour for a role, so a page keeps one rhythm.", fluidui.TypographyProps{}),
		fluidui.NewTypography("Simplicity is the ultimate sophistication.", fluidui.TypographyProps{Style: fluidui.Blockquote}),
		fluidui.NewTypography("Last edited two days ago", fluidui.TypographyProps{Style: fluidui.MutedText}))
}
```

## API

### NewTypography

```go
func NewTypography(text string, props TypographyProps) Element
```

NewTypography erstellt umbrochenen Fließtext als beibehaltenes Layout-Blattelement. BindText zeigt einen Ref an und Tone ändert dessen Farbe. Verwenden Sie ein Input oder eine Textarea, wenn Benutzer den Text bearbeiten und auswählen können müssen.

### TypographyProps

```go
type TypographyProps struct{ Style TypographyStyle }
```

TypographyProps legt die semantische Textdarstellung fest. Der Text wird entsprechend der zugewiesenen Breite umbrochen und trägt mit seiner gemessenen Höhe zum Flex-Layout bei.

### TypographyStyle

```go
type TypographyStyle string
```

```go
const (
	Paragraph  TypographyStyle = ""
	Heading1   TypographyStyle = "h1"
	Heading2   TypographyStyle = "h2"
	Heading3   TypographyStyle = "h3"
	Heading4   TypographyStyle = "h4"
	Lead       TypographyStyle = "lead"
	SmallText  TypographyStyle = "small"
	MutedText  TypographyStyle = "muted"
	Blockquote TypographyStyle = "blockquote"
	InlineCode TypographyStyle = "code"
	CodeBlock  TypographyStyle = "pre"
)
```

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTypography` mit einem beliebigen der oben genannten Namen aus.
