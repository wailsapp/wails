---
title: "大綱檢視"
description: "大綱檢視會顯示一棵大型樹狀結構，其節點由您按需提供，例如文件中的元素。收合的節點顯示摘要，展開的節點則顯示其結束行。"
slug: "experimental/fluidui/reference/components/outline-view"
sourcePath: "experimental/fluidui/reference/components/outline-view.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/outline-view-dark.webp?theme=dark" alt="HTML 文件的大綱，其中 html、body 和 main 均已展開；每個元素皆繪製成標籤，下方一行文字則指出目前選取的元素" width="417" height="237">
<img src="/assets/fluidui/reference/outline-view-light.webp?theme=light" alt="HTML 文件的大綱，其中 html、body 和 main 均已展開；每個元素皆繪製成標籤，下方一行文字則指出目前選取的元素" width="417" height="237">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，您可以將其放在任何接受此項目的視窗樹狀結構位置。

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
	status := fluidui.NewText("Choose an element", fluidui.TextProps{})
	// An outline asks its source for children only when a node is opened.
	source := outlineSource{children: map[string][]string{
		"":     {"html"},
		"html": {"head", "body"},
		"head": {"title", "style"},
		"body": {"header", "main", "footer"},
		"main": {"h1", "p"},
	}}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewOutlineView(fluidui.OutlineViewOptions{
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
func NewOutlineView(o OutlineViewOptions) Element
```

NewOutlineView 是由文件節點組成的樹狀結構；當各資料列進入可見範圍時，才會從其 Source 讀取，因此不論節點數量多少都能維持快速回應。Options.ID 會由 id 取代。使用 Into 取得其\*OutlineView。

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

OutlineSource 會依據穩定 ID，按需提供大綱的節點。只有在節點展開時才會要求其子節點，因此大型樹狀結構的成本取決於已展開的部分。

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

OutlineRow 是大綱為單一節點繪製的內容。

### UI.AddOutlineView

```go
func (ui *UI) AddOutlineView(o OutlineViewOptions) (*OutlineView, error)
```

AddOutlineView 會像 NewOutlineView 和 AddTree 一樣，將大綱檢視新增至 UI。

### OutlineView

```go
type OutlineView struct {
	// contains filtered or unexported fields
}
```

OutlineView 是虛擬化的樹狀結構，其資料列由帶有色彩的等寬文字範圍組成，並包含結束資料列和收合摘要，就像標記檢查器顯示文件一樣。所有方法都必須在 UI goroutine 上執行。

#### 方法

```go
func (t *OutlineView) ExpandAll(id string, depth int)
```

ExpandAll 會展開一個節點及其後代，向下展開 depth 個層級（0：僅展開該節點），且不叫用 OnExpand。

```go
func (t *OutlineView) Expanded() []string
```

Expanded 會列出已展開的節點，順序不定。

```go
func (t *OutlineView) Hovered() string
```

```go
func (t *OutlineView) IsExpanded(id string) bool
```

```go
func (t *OutlineView) Refresh()
```

Refresh 會重新讀取來源，並依 ID 保留展開狀態和選取項目。

```go
func (t *OutlineView) Reveal(id string)
```

Reveal 會展開節點的祖先，並捲動其資料列使其進入可見範圍，而不變更選取項目。

```go
func (t *OutlineView) Root() *Widget
```

```go
func (t *OutlineView) RowBounds(id string) Rect
```

RowBounds 是節點資料列在檢視區中的矩形範圍。

```go
func (t *OutlineView) RowID(index int) string
```

RowID 是資料列索引所對應節點的 ID（結束資料列會傳回答案所屬節點的 ID）。

```go
func (t *OutlineView) Select(id string)
```

Select 會顯示節點（展開其祖先）並將其選取，且不叫用 OnSelect；"" 會清除選取項目。

```go
func (t *OutlineView) Selected() string
```

Selected 是所選節點的 ID（若未選取則為 ""）；Hovered 則是指標下方節點的 ID。

```go
func (t *OutlineView) SetExpanded(id string, expanded bool)
```

SetExpanded 會展開或收合節點，且不叫用 OnExpand。

```go
func (t *OutlineView) SetHighlights(ids []string)
```

SetHighlights 會以帶有色調的資料列標示節點（搜尋相符項目）。

```go
func (t *OutlineView) SetSource(src OutlineSource)
```

SetSource 會取代節點來源並重建資料列；若新來源仍包含原有 ID，便會保留其展開狀態和選取項目。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewOutlineView`，並使用上述任一名稱。
