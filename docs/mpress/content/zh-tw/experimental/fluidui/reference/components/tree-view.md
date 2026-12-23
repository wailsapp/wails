---
title: "樹狀檢視"
description: "樹狀檢視會顯示階層結構，例如包含檔案的資料夾。分支可透過箭頭或鍵盤展開及收合，每一列都可包含圖示、低調的詳細資訊與徽章。"
slug: "experimental/fluidui/reference/components/tree-view"
sourcePath: "experimental/fluidui/reference/components/tree-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tree-view-dark.webp?theme=dark" alt="Go 專案的樹狀結構，其中 cmd 與 internal 資料夾已展開，包含檔案圖示、各名稱後方的檔案大小，且已選取伺服器檔案" width="808" height="389">
<img src="/assets/fluidui/reference/tree-view-light.webp?theme=light" alt="Go 專案的樹狀結構，其中 cmd 與 internal 資料夾已展開，包含檔案圖示、各名稱後方的檔案大小，且已選取伺服器檔案" width="808" height="389">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，可放在視窗樹狀結構中任何接受此型別的位置。

```go
func treeViewExample() fluidui.Element {
	status := fluidui.NewText("Choose a file", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewTreeView(fluidui.TreeViewOptions{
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
func NewTreeView(options TreeViewOptions) Element
```

NewTreeView 是可展開的樹狀結構。Options.ID 會由 id 取代。使用 Into 取得其\*TreeView。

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

TreeNode 使用穩定的 ID 與父項目 ID，而非指標。同層節點會保留輸入順序。Branch 允許空節點在載入子節點前展開。停用的節點仍然可見，但使用者無法選取或展開。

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

TreeView 是具有單一鍵盤 Tab 停駐點的單選樹狀結構。無論節點數量多少，它都只繪製檢視區中的列。所有方法都必須在 UI goroutine 上執行。請在其他地方載入子節點，再使用 SetNodes 發布。

#### 方法

```go
func (t *TreeView) Root() *Widget
```

```go
func (t *TreeView) RowAt(x, y float64) (string, bool)
```

RowAt 會找出 UI 座標中某一點下方的列。

```go
func (t *TreeView) RowBounds(id string) (Rect, bool)
```

RowBounds 會以 UI 座標指出列的位置，無論該列是否已捲動至檢視範圍內。若列位於已收合的分支中，則會傳回 false。

```go
func (t *TreeView) Select(id string) error
```

Select 會顯示並選取節點，但不會叫用 OnSelect。傳入空值會清除選取。祖先節點會直接展開而不發出通知；OnExpand 只會回報使用者動作。

```go
func (t *TreeView) SetDrop(drop TreeDrop)
```

SetDrop 會顯示拖曳項目的落點。零值不會顯示任何內容。

```go
func (t *TreeView) SetExpanded(id string, expanded bool) error
```

SetExpanded 會變更分支狀態，但不會叫用 OnExpand。收合時會保留選取項目，並將已隱藏的鍵盤焦點移至最接近的可見祖先節點。

```go
func (t *TreeView) SetMarked(ids []string)
```

SetMarked 也會將這些列繪製為已選取，以呈現多重選取。樹狀結構本身不會選擇這些列：Selected 仍是鍵盤移動的起點。

```go
func (t *TreeView) SetNodes(input []TreeNode) error
```

SetNodes 會以不可分割的方式取代整座樹林，並盡可能依 ID 保留選取與展開狀態。輸入無效時，目前的樹狀結構不會改變。它不會叫用動作回呼。輸入內容會被複製。

```go
func (t *TreeView) SetTree(input []TreeNode, expanded []string) error
```

SetTree 會在一個步驟中取代節點及已展開的分支，且不會叫用 OnExpand。不在 expanded 中的分支會收合。

```go
func (t *TreeView) State() TreeViewState
```


若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTreeView`，並使用上方任一名稱。
