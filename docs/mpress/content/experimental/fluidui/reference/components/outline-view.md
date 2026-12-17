---
title: "Outline view"
description: "An outline view shows a large tree whose nodes you supply on demand, such as the elements of a document. Closed nodes show a summary and open ones show their closing line."
slug: "experimental/fluidui/reference/components/outline-view"
sourcePath: "experimental/fluidui/reference/components/outline-view.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/outline-view-dark.webp?theme=dark" alt="An outline of an HTML document with html, body and main open, each element drawn as a tag, and a line below saying which element is selected" width="417" height="237">
<img src="/assets/fluidui/reference/outline-view-light.webp?theme=light" alt="An outline of an HTML document with html, body and main open, each element drawn as a tag, and a line below saying which element is selected" width="417" height="237">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
// outlineSource serves the nodes of a small document to an OutlineView.
type outlineSource struct{ children map[string][]string }

func (s outlineSource) Children(id string) []string { return s.children[id] }

func (s outlineSource) Parent(id string) string {
	for parent, kids := range s.children {
		for _, kid := range kids {
			if kid == id {
				return parent
			}
		}
	}
	return ""
}

func (s outlineSource) Row(id string) fluidui.OutlineRow {
	return fluidui.OutlineRow{Text: "<" + id + ">", Close: "</" + id + ">", Summary: "…", Expandable: len(s.children[id]) > 0}
}

func outlineViewExample() fluidui.Element {
	status := fluidui.NewText("outline-status", "Choose an element", fluidui.TextProps{})
	// An outline asks its source for children only when a node is opened.
	source := outlineSource{children: map[string][]string{
		"":     {"html"},
		"html": {"head", "body"},
		"head": {"title", "style"},
		"body": {"header", "main", "footer"},
		"main": {"h1", "p"},
	}}
	return fluidui.NewFlex("outline-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewOutlineView("document", fluidui.OutlineViewOptions{
			Source:   source,
			Expanded: []string{"html", "body"},
			Flex:     &fluidui.FlexStyle{Width: fluidui.Px(260), Height: fluidui.Px(104)},
			OnSelect: func(id string) { status.Widget.Text = "Selected <" + id + ">" },
		}),
		status)
}
```

## API

### NewOutlineView

```go
func NewOutlineView(id string, o OutlineViewOptions) Element
```

NewOutlineView is a tree of a document's nodes, read from its Source as rows come into view, so it stays quick with any number of them. Options.ID is replaced by id. Use Into to reach its \*OutlineView.

### OutlineViewOptions

```go
type OutlineViewOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Source     OutlineSource
	// RowHeight (20), Indent (14) and FontSize (12) in logical pixels.
	RowHeight, Indent, FontSize float64
	Expanded                    []string
	OnSelect, OnActivate        func(id string)
	OnHover                     func(id string) // "" when the pointer leaves the rows
	OnExpand                    func(id string, expanded bool)
}
```

### OutlineSource

```go
type OutlineSource interface {
	Children(id string) []string // the children of id; of the roots for ""
	Parent(id string) string     // "" for a root
	Row(id string) OutlineRow
}
```

OutlineSource supplies an outline's nodes on demand, by stable ID. Children are asked for when a node is expanded, so a large tree costs what is open.

### OutlineRow

```go
type OutlineRow struct {
	Text  string
	Spans []TextSpan
	// Close is the row painted after the children while the node is expanded
	// (a closing tag); "" for none. Summary is painted after Text, muted,
	// while the node is collapsed ("…</div>").
	Close      string
	CloseSpans []TextSpan
	Summary    string
	Expandable bool
}
```

OutlineRow is what an outline paints for one node.

### UI.AddOutlineView

```go
func (ui *UI) AddOutlineView(o OutlineViewOptions) (*OutlineView, error)
```

AddOutlineView adds an outline view to the UI, as NewOutlineView and AddTree do.

### OutlineView

```go
type OutlineView struct {
	// contains filtered or unexported fields
}
```

OutlineView is a virtualised tree whose rows are coloured spans of monospace text, with closing rows and collapsed summaries, as a markup inspector shows a document. All methods belong on the UI goroutine.

#### Methods

```go
func (t *OutlineView) ExpandAll(id string, depth int)
```

ExpandAll opens a node and its descendants down to depth levels (0: only the node), without invoking OnExpand.

```go
func (t *OutlineView) Expanded() []string
```

Expanded lists the open nodes, in no particular order.

```go
func (t *OutlineView) Hovered() string
```

```go
func (t *OutlineView) IsExpanded(id string) bool
```

```go
func (t *OutlineView) Refresh()
```

Refresh re-reads the source, keeping the expansion and the selection by ID.

```go
func (t *OutlineView) Reveal(id string)
```

Reveal opens a node's ancestors and scrolls its row into view, leaving the selection alone.

```go
func (t *OutlineView) Root() *Widget
```

```go
func (t *OutlineView) RowBounds(id string) Rect
```

RowBounds is the viewport rectangle of a node's row.

```go
func (t *OutlineView) RowID(index int) string
```

RowID is the node of row index (a closing row answers its node).

```go
func (t *OutlineView) Select(id string)
```

Select reveals a node (opening its ancestors) and selects it without invoking OnSelect; "" clears the selection.

```go
func (t *OutlineView) Selected() string
```

Selected is the ID of the selected node ("" for none); Hovered the one under the pointer.

```go
func (t *OutlineView) SetExpanded(id string, expanded bool)
```

SetExpanded opens or closes a node without invoking OnExpand.

```go
func (t *OutlineView) SetHighlights(ids []string)
```

SetHighlights marks nodes (search matches) with a tinted row.

```go
func (t *OutlineView) SetSource(src OutlineSource)
```

SetSource replaces the node source and rebuilds the rows; the expansion and the selection of IDs the new source still has are kept.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewOutlineView`, with any name above.
