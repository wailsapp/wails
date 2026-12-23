---
title: "アウトラインビュー"
description: "アウトラインビューは、ドキュメントの要素など、必要に応じてノードを提供する大規模なツリーを表示します。閉じたノードには概要が表示され、開いたノードには終了行が表示されます。"
slug: "experimental/fluidui/reference/components/outline-view"
sourcePath: "experimental/fluidui/reference/components/outline-view.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/outline-view-dark.webp?theme=dark" alt="html、body、main が開かれ、各要素がタグとして描画され、その下の行に選択中の要素が示された HTML ドキュメントのアウトライン" width="417" height="237">
<img src="/assets/fluidui/reference/outline-view-light.webp?theme=light" alt="html、body、main が開かれ、各要素がタグとして描画され、その下の行に選択中の要素が示された HTML ドキュメントのアウトライン" width="417" height="237">
</figure>

## 例

これは上の図を描画したコードです。`Element`を返すため、ウィンドウのツリーがそれを受け取る任意の場所に配置できます。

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

NewOutlineView はドキュメントのノードからなるツリーです。行が表示領域に入るたびに Source から読み込むため、ノード数にかかわらず高速に動作します。Options.ID は id に置き換えられます。対応する \*OutlineView にアクセスするには Into を使用します。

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

OutlineSource は、安定した ID を使ってアウトラインのノードを必要に応じて提供します。子ノードはノードが展開されたときに要求されるため、大規模なツリーでもコストがかかるのは開いている部分だけです。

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

OutlineRow は、アウトラインが 1 つのノードに対して描画する内容です。

### UI.AddOutlineView

```go
func (ui *UI) AddOutlineView(o OutlineViewOptions) (*OutlineView, error)
```

AddOutlineView は、NewOutlineView や AddTree と同様に、アウトラインビューを UI に追加します。

### OutlineView

```go
type OutlineView struct {
	// contains filtered or unexported fields
}
```

OutlineView は仮想化されたツリーです。マークアップインスペクターがドキュメントを表示するのと同様に、各行は色付きの等幅テキストのスパンで構成され、終了行と折りたたみ時の概要を備えます。すべてのメソッドは UI goroutine 上で呼び出す必要があります。

#### メソッド

```go
func (t *OutlineView) ExpandAll(id string, depth int)
```

ExpandAll は OnExpand を呼び出さずに、ノードとその子孫を depth レベルの深さまで開きます（0：そのノードのみ）。

```go
func (t *OutlineView) Expanded() []string
```

Expanded は、開いているノードを順序不定で列挙します。

```go
func (t *OutlineView) Hovered() string
```

```go
func (t *OutlineView) IsExpanded(id string) bool
```

```go
func (t *OutlineView) Refresh()
```

Refresh は、展開状態と ID による選択を維持したまま、ソースを再読み込みします。

```go
func (t *OutlineView) Reveal(id string)
```

Reveal は、選択状態を変更せずにノードの祖先を開き、その行が表示される位置までスクロールします。

```go
func (t *OutlineView) Root() *Widget
```

```go
func (t *OutlineView) RowBounds(id string) Rect
```

RowBounds は、ノードの行が占めるビューポート内の矩形です。

```go
func (t *OutlineView) RowID(index int) string
```

RowID は、行インデックスに対応するノードです（終了行の場合は、そのノードを返します）。

```go
func (t *OutlineView) Select(id string)
```

Select は、ノードの祖先を開いて表示し、OnSelect を呼び出さずにそのノードを選択します。"" を指定すると選択を解除します。

```go
func (t *OutlineView) Selected() string
```

Selected は選択中のノードの ID です（選択されていない場合は ""）。Hovered はポインターの下にあるノードです。

```go
func (t *OutlineView) SetExpanded(id string, expanded bool)
```

SetExpanded は、OnExpand を呼び出さずにノードを開閉します。

```go
func (t *OutlineView) SetHighlights(ids []string)
```

SetHighlights は、ノード（検索に一致したもの）の行に色を付けて強調表示します。

```go
func (t *OutlineView) SetSource(src OutlineSource)
```

SetSource はノードソースを置き換えて行を再構築します。新しいソースにも存在する ID の展開状態と選択状態は維持されます。

ターミナルでこの API を参照するには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewOutlineView` を実行します。
