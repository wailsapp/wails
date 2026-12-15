---
title: "Typography"
description: "Typography is text with a role: heading, lead paragraph, body, quote, muted note. Each role has its size, weight and colour from the skin, so a page keeps one rhythm without choosing sizes by hand."
slug: "experimental/fluidui/reference/components/typography"
sourcePath: "experimental/fluidui/reference/components/typography.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/typography-dark.webp?theme=dark" alt="A large heading, a smaller section heading, a lead paragraph, body text, an indented quote and a muted note, from largest to smallest" width="814" height="430">
<img src="/assets/fluidui/reference/typography-light.webp?theme=light" alt="A large heading, a smaller section heading, a lead paragraph, body text, an indented quote and a muted note, from largest to smallest" width="814" height="430">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func typographyExample() fluidui.Element {
	return fluidui.NewFlex("typography-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewTypography("title", "Project FluidUI", fluidui.TypographyProps{Style: fluidui.Heading1}),
		fluidui.NewTypography("section", "Getting started", fluidui.TypographyProps{Style: fluidui.Heading3}),
		fluidui.NewTypography("lead", "Build a desktop app with one codebase and a native look.", fluidui.TypographyProps{Style: fluidui.Lead}),
		fluidui.NewTypography("body", "Typography picks the size, weight and colour for a role, so a page keeps one rhythm.", fluidui.TypographyProps{}),
		fluidui.NewTypography("quote", "Simplicity is the ultimate sophistication.", fluidui.TypographyProps{Style: fluidui.Blockquote}),
		fluidui.NewTypography("note", "Last edited two days ago", fluidui.TypographyProps{Style: fluidui.MutedText}))
}
```

## API

### NewTypography

```go
func NewTypography(id, text string, props TypographyProps) Element
```

NewTypography creates wrapped prose as a retained layout leaf. BindText shows a Ref, and Tone recolours it. Use an Input or Textarea when users need editing and selection.

### TypographyProps

```go
type TypographyProps struct{ Style TypographyStyle }
```

TypographyProps chooses the semantic text treatment. Text wraps at the allocated width and contributes its measured height to flex layout.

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

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTypography`, with any name above.
