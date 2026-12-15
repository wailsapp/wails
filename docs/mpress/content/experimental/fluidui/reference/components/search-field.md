---
title: "Search field"
description: "A search field is a text input with a magnifier and a clear button, made for finding things in a document. It reports the query and has previous and next actions for stepping through matches."
slug: "experimental/fluidui/reference/components/search-field"
sourcePath: "experimental/fluidui/reference/components/search-field.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/search-field-dark.webp?theme=dark" alt="A search field with a magnifier icon, the placeholder Find a file and previous and next chevrons at its right, above a status line reading 5 files" width="511" height="137">
<img src="/assets/fluidui/reference/search-field-light.webp?theme=light" alt="A search field with a magnifier icon, the placeholder Find a file and previous and next chevrons at its right, above a status line reading 5 files" width="511" height="137">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func searchFieldExample() fluidui.Element {
	files := []string{"README.md", "main.go", "main_test.go", "go.mod", "ui.go"}
	status := fluidui.NewText("search-status", "5 files", fluidui.TextProps{})
	var matches []string
	step := 0
	return fluidui.NewFlex("search-field-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(340)},
		fluidui.NewSearchField("search", fluidui.SearchFieldProps{
			Placeholder: "Find a file",
			OnChange: func(query string) {
				matches, step = nil, 0
				for _, f := range files {
					if query != "" && strings.Contains(f, strings.ToLower(query)) {
						matches = append(matches, f)
					}
				}
				status.Widget.Text = fmt.Sprintf("%d matches", len(matches))
			},
			OnNext: func() {
				if len(matches) > 0 {
					step = (step + 1) % len(matches)
					status.Widget.Text = "Showing " + matches[step]
				}
			},
			OnPrevious: func() {
				if len(matches) > 0 {
					step = (step + len(matches) - 1) % len(matches)
					status.Widget.Text = "Showing " + matches[step]
				}
			},
		}),
		status)
}
```

## API

### NewSearchField

```go
func NewSearchField(id string, p SearchFieldProps) Element
```

NewSearchField returns the SearchField as an element. Use Into to reach its \*SearchField.

### SearchFieldProps

```go
type SearchFieldProps struct {
	Placeholder        string
	OnChange           func(query string)
	OnNext, OnPrevious func()
}
```

SearchFieldProps configure a search field: a query input with a status caption and previous/next actions. Enter moves to the next match, Shift+Enter to the previous one, Escape clears the query.

### SearchField

```go
type SearchField struct {
	// contains filtered or unexported fields
}
```

SearchField is a composed element; use Element to mount it and the methods to read and update it afterwards.

#### Methods

```go
func (s *SearchField) InputID() string
```

```go
func (s *SearchField) Query() string
```

```go
func (s *SearchField) SetQuery(q string)
```

```go
func (s *SearchField) SetStatus(text string)
```

SetStatus shows a match count such as "3 of 12".

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSearchField`, with any name above.
