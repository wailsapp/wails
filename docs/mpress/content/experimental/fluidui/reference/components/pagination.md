---
title: "Pagination"
description: "Pagination lets the user move through a long list one page at a time, with numbered pages. Pages are numbered from one."
slug: "experimental/fluidui/reference/components/pagination"
sourcePath: "experimental/fluidui/reference/components/pagination.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pagination-dark.webp?theme=dark" alt="A row of page numbers 1 to 12 with page 4 outlined as the current page, above a line reading Page 4 of 12" width="704" height="147">
<img src="/assets/fluidui/reference/pagination-light.webp?theme=light" alt="A row of page numbers 1 to 12 with page 4 outlined as the current page, above a line reading Page 4 of 12" width="704" height="147">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func paginationExample() fluidui.Element {
	status := fluidui.NewText("pagination-status", "Page 4 of 12", fluidui.TextProps{})
	return fluidui.NewFlex("pagination-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewPagination("pages", fluidui.PaginationProps{
			Pages: 12,
			Page:  4,
			OnChange: func(page int) {
				status.Widget.Text = fmt.Sprintf("Page %d of 12", page)
			},
		}),
		status)
}
```

## API

### NewPagination

```go
func NewPagination(id string, props PaginationProps) Element
```

### PaginationProps

```go
type PaginationProps struct {
	Pages, Page int
	OnChange    func(int)
}
```

PaginationProps uses one-based page numbers; zero Page selects page one.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPagination`, with any name above.
