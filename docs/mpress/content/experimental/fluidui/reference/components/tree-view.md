---
title: "Tree view"
description: "A tree view shows a hierarchy such as a folder of files. Branches open and close with an arrow or the keyboard, and each row can carry an icon, a quiet detail and badges."
slug: "experimental/fluidui/reference/components/tree-view"
sourcePath: "experimental/fluidui/reference/components/tree-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tree-view-dark.webp?theme=dark" alt="A tree of a Go project with the cmd and internal folders open, file icons, a file size after each name, and the server file selected" width="808" height="389">
<img src="/assets/fluidui/reference/tree-view-light.webp?theme=light" alt="A tree of a Go project with the cmd and internal folders open, file icons, a file size after each name, and the server file selected" width="808" height="389">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func treeViewExample() fluidui.Element {
	status := fluidui.NewText("tree-status", "Choose a file", fluidui.TextProps{})
	return fluidui.NewFlex("tree-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewTreeView("project", fluidui.TreeViewOptions{
			Nodes: []fluidui.TreeNode{
				{ID: "cmd", Text: "cmd", Branch: true, Icon: lucide.Folder},
				{ID: "main", Parent: "cmd", Text: "main.go", Icon: lucide.File, Detail: "1.2 kB"},
				{ID: "internal", Text: "internal", Branch: true, Icon: lucide.Folder},
				{ID: "server", Parent: "internal", Text: "server.go", Icon: lucide.File, Detail: "4.8 kB"},
				{ID: "server-test", Parent: "internal", Text: "server_test.go", Icon: lucide.File, Detail: "2.1 kB"},
				{ID: "mod", Text: "go.mod", Icon: lucide.File, Detail: "312 B"},
				{ID: "readme", Text: "README.md", Icon: lucide.File, Detail: "1.8 kB"},
			},
			Expanded: []string{"cmd", "internal"},
			Selected: "server",
			Guides:   true,
			Flex:     &fluidui.FlexStyle{Height: fluidui.Px(220)},
			OnSelect: func(id string) { status.Widget.Text = "Selected " + id },
		}),
		status)
}
```

## API

### NewTreeView

```go
func NewTreeView(id string, options TreeViewOptions) Element
```

NewTreeView is an expandable tree. Options.ID is replaced by id. Use Into to reach its \*TreeView.

### TreeViewOptions

```go
type TreeViewOptions struct {
	ID, Parent     string
	Bounds         Rect
	Flex           *FlexStyle
	Nodes          []TreeNode
	Selected       string
	Expanded       []string
	RowHeight      float64 // Defaults to 30 logical pixels, following text scale.
	FixedRowHeight bool    // keep an intentional fixed row height
	Indent         float64 // Each level's indent. Defaults to 18.
	TextSize       float64 // Defaults to 14.
	Guides         bool    // Draws lines connecting parents to their children.
	// ManualPress leaves selecting a pressed row to the owner, who has Widget.OnPointer
	// on Root, RowAt and SetMarked for selections of several rows or dragging them. The
	// disclosure arrows and the keyboard work as before.
	ManualPress bool
	RowTooltip  func(id string) string // what hovering a row says
	OnSelect    func(string)
	OnActivate  func(string)
	OnExpand    func(TreeExpansion)
}
```

### TreeNode

```go
type TreeNode struct {
	ID, Parent, Text string
	Branch, Disabled bool
	Icon             lucide.Icon   // shown before the text
	Detail           string        // quieter text after it, cut first when a row is short
	Badges           []lucide.Icon // at the row's end, for what state a node is in
	Muted            bool          // drawn quietly, without being disabled
}
```

TreeNode uses stable IDs and parent IDs rather than pointers. Siblings retain input order. Branch permits an empty node to expand before children are loaded. Disabled nodes remain visible but cannot be selected or expanded by the user.

### TreeExpansion

```go
type TreeExpansion struct {
	ID       string
	Expanded bool
}
```

### UI.AddTreeView

```go
func (ui *UI) AddTreeView(options TreeViewOptions) (*TreeView, error)
```

### TreeView

```go
type TreeView struct {
	// contains filtered or unexported fields
}
```

TreeView is a single-select tree with one keyboard tab stop. It paints only viewport rows, independent of the number of nodes. All methods belong on the UI goroutine. Load children elsewhere and publish them with SetNodes.

#### Methods

```go
func (t *TreeView) Root() *Widget
```

```go
func (t *TreeView) RowAt(x, y float64) (string, bool)
```

RowAt finds the row under a point in the UI's coordinates.

```go
func (t *TreeView) RowBounds(id string) (Rect, bool)
```

RowBounds is where a row is, in the UI's coordinates, whether or not it is scrolled into view. It is false for a row inside a closed branch.

```go
func (t *TreeView) Select(id string) error
```

Select reveals a node and selects it without invoking OnSelect. Empty clears selection. Ancestors open silently; OnExpand only reports user actions.

```go
func (t *TreeView) SetDrop(drop TreeDrop)
```

SetDrop shows where a drag would land. The zero value shows nothing.

```go
func (t *TreeView) SetExpanded(id string, expanded bool) error
```

SetExpanded changes a branch without invoking OnExpand. Collapsing preserves selection while moving hidden keyboard focus to the closest visible ancestor.

```go
func (t *TreeView) SetMarked(ids []string)
```

SetMarked draws these rows as selected too, for a selection of several. The tree does not choose them: Selected remains the one the keyboard moves from.

```go
func (t *TreeView) SetNodes(input []TreeNode) error
```

SetNodes atomically replaces the forest, retaining selection and expansion by ID where possible. Invalid input leaves the current tree unchanged. It does not invoke action callbacks. The input is copied.

```go
func (t *TreeView) SetTree(input []TreeNode, expanded []string) error
```

SetTree replaces the nodes and which branches are open in one step, without invoking OnExpand. A branch not in expanded is closed.

```go
func (t *TreeView) State() TreeViewState
```


To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTreeView`, with any name above.
