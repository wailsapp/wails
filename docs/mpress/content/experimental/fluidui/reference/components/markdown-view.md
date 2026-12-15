---
title: "Markdown view"
description: "A Markdown view shows formatted text: headings, lists, tables, code blocks, links and images. It wraps to its width, scrolls, lets the user select text, and hands link clicks to your code instead of opening them."
slug: "experimental/fluidui/reference/components/markdown-view"
sourcePath: "experimental/fluidui/reference/components/markdown-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/markdown-view-dark.webp?theme=dark" alt="A Markdown document with a Getting started heading, a link, a two-column table of commands, a Go code block, and a line below for the last link" width="723" height="469">
<img src="/assets/fluidui/reference/markdown-view-light.webp?theme=light" alt="A Markdown document with a Getting started heading, a link, a two-column table of commands, a Go code block, and a line below for the last link" width="723" height="469">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func markdownViewExample() fluidui.Element {
	status := fluidui.NewText("markdown-status", "Links report where they point", fluidui.TextProps{})
	return fluidui.NewFlex("markdown-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewMarkdownView("readme", fluidui.MarkdownViewOptions{
			Text: "# Getting started\n\nInstall the CLI, then read the [guide](https://wails.io/docs).\n\n" +
				"| Command | What it does |\n| --- | --- |\n| `wails3 init` | Create a project |\n| `wails3 dev` | Run with live reload |\n\n" +
				"```go\napp := application.New(application.Options{Name: \"notes\"})\n```\n",
			Flex:   &fluidui.FlexStyle{Height: fluidui.Px(290)},
			OnLink: func(url string) { status.Widget.Text = "Link: " + url },
		}),
		status)
}
```

## API

### NewMarkdownView

```go
func NewMarkdownView(id string, options MarkdownViewOptions) Element
```

NewMarkdownView is a Markdown document inside a normal scroll area, or, with Options.AutoHeight, a column as tall as the document. Options.ID is replaced by id. Use Into to reach its \*MarkdownView.

### MarkdownViewOptions

```go
type MarkdownViewOptions struct {
	ID, Parent string
	Text       string
	Bounds     Rect
	Flex       *FlexStyle
	// AutoHeight lays the document out at its natural height for the width it
	// is given, with no scroll area of its own, so that it sits in a
	// MessageScroller or a FlexColumn like a paragraph: a chat reply, say. It
	// measures again when its width or its text changes. Whatever holds it does
	// the scrolling, and a Height or MaxHeight in Flex is ignored. Selection,
	// links, tables and code blocks work as usual.
	AutoHeight bool
	// Images configures inline image sources and their display limits.
	Images MarkdownImageOptions
	// Padding is the space around the document. Nil keeps 16 on every side.
	// A transcript sets it smaller so a reply lines up with the rows around it.
	Padding *Edges
	// OnLink receives a sanitized destination after a click, Enter or Space.
	// The viewer never launches a browser itself. Links with active content
	// schemes (javascript:, data:, vbscript:, file:) are not activated.
	OnLink func(url string)
}
```

MarkdownViewOptions configures a read-only Markdown document. The viewer scrolls vertically, wraps text to its viewport and paints through the same GPU text and geometry primitives as the rest of the component library.

### UI.AddMarkdownView

```go
func (ui *UI) AddMarkdownView(options MarkdownViewOptions) (*MarkdownView, error)
```

AddMarkdownView mounts a native Markdown document inside a normal scroll area. Text is laid out with the UI's measurer, or a deterministic fallback when a headless caller has not supplied one.

### MarkdownView

```go
type MarkdownView struct {
	// contains filtered or unexported fields
}
```

MarkdownView is a retained native document. SetText reparses the source and returns the viewport to the top, like TextView.

#### Methods

```go
func (v *MarkdownView) CopyMarkdownSelection() error
```

CopyMarkdownSelection writes the original Markdown for the touched blocks to the host clipboard when source mapping is available.

```go
func (v *MarkdownView) CopySelection() error
```

CopySelection writes the selected plain text to the host clipboard. An empty selection leaves the clipboard unchanged. The viewer never writes HTML.

```go
func (v *MarkdownView) Images() []MarkdownImage
```

Images returns the images in the current layout. Call Layout after WaitForImages to observe completed loads and their final bounds.

```go
func (v *MarkdownView) Root() *Widget
```

```go
func (v *MarkdownView) SelectAll()
```

SelectAll selects the complete plain text of the document.

```go
func (v *MarkdownView) SelectedMarkdown() (string, bool)
```

SelectedMarkdown returns the original normalized Markdown covering the selected visual lines. Partial selections expand to the whole source block that backs each touched line, so the result is always valid Markdown. The boolean is false when any touched line lacks a source range.

```go
func (v *MarkdownView) SelectedText() string
```

SelectedText returns the selected text in document order. Soft-wrapped visual lines are joined; hard breaks and block boundaries remain newlines.

```go
func (v *MarkdownView) Selection() (anchor, caret int)
```

Selection returns the anchor and active caret as rune offsets into the flattened plain text of the document.

```go
func (v *MarkdownView) SetSelection(anchor, caret int)
```

SetSelection places the anchor and active caret. Offsets are clamped to the current plain text. Selection requires an already measured document; call it after layout or from an event callback.

```go
func (v *MarkdownView) SetText(text string) error
```

SetText replaces the source and returns the viewer to the top. An AutoHeight view takes the new document's height at the next layout.

```go
func (v *MarkdownView) Text() string
```

```go
func (v *MarkdownView) WaitForImages(ctx context.Context) error
```

WaitForImages blocks until every pending image load finishes or ctx ends. Call it from an application goroutine; image decoding never runs on the UI goroutine, so the view can keep painting its placeholders meanwhile.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMarkdownView`, with any name above.
