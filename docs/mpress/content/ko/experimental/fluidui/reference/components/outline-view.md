---
title: "아웃라인 뷰"
description: "아웃라인 뷰는 문서의 요소처럼 필요할 때 제공하는 노드로 구성된 큰 트리를 표시합니다. 닫힌 노드에는 요약이 표시되고 열린 노드에는 닫는 줄이 표시됩니다."
slug: "experimental/fluidui/reference/components/outline-view"
sourcePath: "experimental/fluidui/reference/components/outline-view.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/outline-view-dark.webp?theme=dark" alt="html, body, main이 열린 HTML 문서의 아웃라인. 각 요소는 태그로 표시되며, 아래 줄에는 선택된 요소가 표시됨" width="417" height="237">
<img src="/assets/fluidui/reference/outline-view-light.webp?theme=light" alt="html, body, main이 열린 HTML 문서의 아웃라인. 각 요소는 태그로 표시되며, 아래 줄에는 선택된 요소가 표시됨" width="417" height="237">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창의 트리를 받는 곳이라면 어디든 넣을 수 있습니다.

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

NewOutlineView는 문서 노드의 트리이며, 행이 화면에 나타날 때 Source에서 해당 노드를 읽으므로 노드 수와 관계없이 빠르게 작동합니다. Options.ID는 id로 대체됩니다. Into를 사용해 해당 \*OutlineView에 접근하십시오.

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

OutlineSource는 안정적인 ID를 기준으로 아웃라인의 노드를 필요할 때 제공합니다. 노드를 펼칠 때 자식 노드를 요청하므로 큰 트리에서도 열린 부분만큼만 비용이 듭니다.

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

OutlineRow는 아웃라인이 노드 하나를 표시하는 방식입니다.

### UI.AddOutlineView

```go
func (ui *UI) AddOutlineView(o OutlineViewOptions) (*OutlineView, error)
```

AddOutlineView는 NewOutlineView 및 AddTree와 마찬가지로 UI에 아웃라인 뷰를 추가합니다.

### OutlineView

```go
type OutlineView struct {
	// contains filtered or unexported fields
}
```

OutlineView는 행이 색상이 지정된 고정폭 텍스트 범위로 구성된 가상화 트리이며, 마크업 검사기가 문서를 표시하는 것처럼 닫는 행과 접힌 요약을 표시합니다. 모든 메서드는 UI 고루틴에서 호출해야 합니다.

#### 메서드

```go
func (t *OutlineView) ExpandAll(id string, depth int)
```

ExpandAll은 OnExpand를 호출하지 않고 노드와 그 자손을 depth 단계 깊이까지 엽니다(0: 해당 노드만).

```go
func (t *OutlineView) Expanded() []string
```

Expanded는 열린 노드를 특정 순서 없이 나열합니다.

```go
func (t *OutlineView) Hovered() string
```

```go
func (t *OutlineView) IsExpanded(id string) bool
```

```go
func (t *OutlineView) Refresh()
```

Refresh는 펼침 상태와 선택 항목을 ID별로 유지하면서 소스를 다시 읽습니다.

```go
func (t *OutlineView) Reveal(id string)
```

Reveal은 선택 상태를 그대로 둔 채 노드의 조상을 열고 해당 행이 보이도록 스크롤합니다.

```go
func (t *OutlineView) Root() *Widget
```

```go
func (t *OutlineView) RowBounds(id string) Rect
```

RowBounds는 노드 행의 뷰포트 사각형입니다.

```go
func (t *OutlineView) RowID(index int) string
```

RowID는 행 인덱스에 해당하는 노드입니다(닫는 행은 해당 노드를 반환합니다).

```go
func (t *OutlineView) Select(id string)
```

Select는 OnSelect를 호출하지 않고 노드를 표시되게 하며(조상 노드를 열어) 선택합니다. ""는 선택을 해제합니다.

```go
func (t *OutlineView) Selected() string
```

Selected는 선택된 노드의 ID이며, 선택된 노드가 없으면 ""입니다. Hovered는 포인터 아래에 있는 노드의 ID입니다.

```go
func (t *OutlineView) SetExpanded(id string, expanded bool)
```

SetExpanded는 OnExpand를 호출하지 않고 노드를 열거나 닫습니다.

```go
func (t *OutlineView) SetHighlights(ids []string)
```

SetHighlights는 노드(검색 결과)를 색조가 적용된 행으로 표시합니다.

```go
func (t *OutlineView) SetSource(src OutlineSource)
```

SetSource는 노드 소스를 교체하고 행을 다시 빌드합니다. 새 소스에도 존재하는 ID의 펼침 상태와 선택 상태는 유지됩니다.

터미널에서 이 API를 확인하려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewOutlineView`을 실행하십시오.
