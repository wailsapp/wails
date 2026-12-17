---
title: "Text view"
description: "A text view shows read-only text in a monospaced face, optionally with line numbers and syntax colours. The user can scroll and select text, and your code keeps the copy."
slug: "experimental/fluidui/reference/components/text-view"
sourcePath: "experimental/fluidui/reference/components/text-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/text-view-dark.webp?theme=dark" alt="A Go source file with line numbers and syntax-coloured keywords, strings and function calls" width="814" height="425">
<img src="/assets/fluidui/reference/text-view-light.webp?theme=light" alt="A Go source file with line numbers and syntax-coloured keywords, strings and function calls" width="814" height="425">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func textViewExample() fluidui.Element {
	return fluidui.NewTextView("server", fluidui.TextViewOptions{
		Text: `package main

import (
	"log"
	"net/http"
)

func main() {
	http.Handle("/", http.FileServer(http.Dir("public")))
	log.Fatal(http.ListenAndServe(":8080", nil))
}
`,
		Language:    syntax.Go,
		LineNumbers: true,
		Flex:        &fluidui.FlexStyle{Height: fluidui.Px(270)},
	})
}
```

## API

### NewTextView

```go
func NewTextView(id string, options TextViewOptions) Element
```

NewTextView is a read-only, scrolling text document. Options.ID is replaced by id. Use Into to reach its \*TextView.

### TextViewOptions

```go
type TextViewOptions struct {
	ID, Parent, Text string
	Bounds           Rect
	Flex             *FlexStyle
	LineNumbers      bool
	Language         syntax.Language
}
```

TextViewOptions configures a read-only, unwrapped monospace document. Copying is application-owned; Text returns the exact original text including newlines.

### UI.AddTextView

```go
func (ui *UI) AddTextView(options TextViewOptions) (*TextView, error)
```

### TextView

```go
type TextView struct {
	// contains filtered or unexported fields
}
```

TextView paints only visible lines and uses the normal native scrollbars. It is a document preview, not an editor; there is no selection or mutation UI.

#### Methods

```go
func (v *TextView) Root() *Widget
```

```go
func (v *TextView) SetLanguage(language syntax.Language) error
```

```go
func (v *TextView) SetText(text string) error
```

SetText replaces the document and returns scrolling to the top left.

```go
func (v *TextView) Text() string
```


To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTextView`, with any name above.
