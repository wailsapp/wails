---
title: "インスペクターリスト"
description: "インスペクターリストは、ブラウザーの開発者ツールのような形式で、名前付きの値を表示します。各行には、無効にするためのチェックボックス、カラースウォッチ、取り消し線付きの値、右側のソースを表示できます。"
slug: "experimental/fluidui/reference/components/inspector-list"
sourcePath: "experimental/fluidui/reference/components/inspector-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/inspector-list-dark.webp?theme=dark" alt="button.primary の CSS 宣言の一覧。各行にチェックボックス、名前、値、ソース行があり、1 つの色には青いスウォッチが表示され、1 つの宣言には取り消し線が引かれている" width="794" height="211">
<img src="/assets/fluidui/reference/inspector-list-light.webp?theme=light" alt="button.primary の CSS 宣言の一覧。各行にチェックボックス、名前、値、ソース行があり、1 つの色には青いスウォッチが表示され、1 つの宣言には取り消し線が引かれている" width="794" height="211">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは `Element` を返します。ウィンドウのツリーがこれを受け取る任意の場所に配置できます。

```go
func inspectorListExample() fluidui.Element {
	ink := fluidui.RGB(0x2563eb)
	return fluidui.NewInspectorList(fluidui.InspectorListOptions{
		NameWidth: 120,
		Flex:      &fluidui.FlexStyle{Height: fluidui.Px(140)},
		Rows: []fluidui.InspectorRow{
			{ID: "selector", Kind: fluidui.InspectorValue, Plain: true, Name: "button.primary {"},
			{ID: "display", Name: "display", Value: "flex", Checkable: true, Checked: true, Trailing: "app.css:12"},
			{ID: "padding", Name: "padding", Value: "8px 16px", Checkable: true, Checked: true, Trailing: "app.css:13"},
			{ID: "color", Name: "color", Value: "#2563eb", Swatch: &ink, Checkable: true, Checked: true, Trailing: "app.css:14"},
			{ID: "border", Name: "border", Value: "1px solid", Checkable: true, Strike: true, Trailing: "app.css:15"},
			{ID: "end", Plain: true, Name: "}"},
		},
	})
}
```

## API

### NewInspectorList

```go
func NewInspectorList(o InspectorListOptions) Element
```

NewInspectorList は、選択されている対象のプロパティをインスペクターが表示するように、名前と値を表示するリストです。各行は無効化、展開、色付け、または操作が可能です。Options.ID は id に置き換えられます。Into を使用すると、その \*InspectorList にアクセスできます。

### InspectorListOptions

```go
type InspectorListOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Rows       []InspectorRow
	// RowHeight (20) and FontSize (12) in logical pixels.
	RowHeight, FontSize float64
	// FontFamily defaults to monospace for inspector compatibility.
	FontFamily FontFamily
	// NameWidth aligns values in a column when nonzero.
	NameWidth                     float64
	OnSelect, OnActivate, OnHover func(id string)
	// OnToggle reports a press on a row's checkbox, with the state it asks for;
	// OnSwatch a press on its colour swatch, with the swatch's rectangle.
	OnToggle func(id string, checked bool)
	OnSwatch func(id string, swatch Rect)
	// OnExpand reports a press on an expandable row's disclosure triangle.
	OnExpand func(id string)
	// OnAction reports a press on a row's Action button.
	OnAction func(id string)
	// OnKey sees keys for the selected row before the list's own navigation;
	// return true to consume one (Left and Right to close and open a row).
	OnKey func(id string, key Key, mods Modifiers) bool
}
```

### InspectorRow

```go
type InspectorRow struct {
	ID         string
	Kind       InspectorRowKind
	Name       string
	Value      string
	ValueSpans []TextSpan
	// Trailing is painted right-aligned and muted (a source, a count).
	Trailing string
	// Strike crosses the declaration out; Muted dims it; Important marks it.
	Strike, Muted, Important bool
	// Swatch paints a colour square before the value.
	Swatch *color.NRGBA
	// Checkable rows show a checkbox in the gutter on hover and selection, and
	// always when unchecked: a declaration that can be switched off.
	Checkable, Checked bool
	// Plain draws Name without the colon after it: a row that is not a property.
	Plain bool
	// FontFamily overrides the list's face for this row.
	FontFamily FontFamily
	// Color, when set, colours the row's text instead of the property colours.
	Color  *color.NRGBA
	Indent int
	// Action is a small button at the right end of the row (OnAction receives its press).
	Action string
	// Syntax colours Value as a JavaScript value would be: strings, numbers,
	// keywords, element tags and property names each in their own colour.
	Syntax bool
	// MutedName draws Name in the muted ink (an array index, a prototype).
	MutedName bool
	// Expandable rows show a disclosure triangle (Expanded: open).
	Expandable, Expanded bool
}
```

InspectorRow は、プロパティリストの 1 行です。

### InspectorRowKind

```go
type InspectorRowKind uint8
```

InspectorRowKind は、プロパティリストの行の種類を表します。

```go
const (
	InspectorValue  InspectorRowKind = iota // Name: Value
	InspectorHeader                         // a section title, with an optional muted Value and Trailing text
	InspectorNote                           // one muted line (Name)
	InspectorSpacer                         // an empty row
)
```

### UI.AddInspectorList

```go
func (ui *UI) AddInspectorList(o InspectorListOptions) (*InspectorList, error)
```

AddInspectorList は、NewInspectorList や AddTree と同様に、UI にインスペクターリストを追加します。

### InspectorList

```go
type InspectorList struct {
	// contains filtered or unexported fields
}
```

InspectorList は、セクション見出し、展開コントロール、取り消し線、カラースウォッチを備えた、名前と値の行の仮想化リストです。スタイルペインや計算値ペインのような構成になっています。すべてのメソッドは UI goroutine 上で呼び出す必要があります。

#### メソッド

```go
func (p *InspectorList) Hovered() string
```

```go
func (p *InspectorList) Reveal(id string)
```

Reveal は、行が表示範囲に入るようにスクロールします。

```go
func (p *InspectorList) Root() *Widget
```

```go
func (p *InspectorList) RowBounds(id string) Rect
```

RowBounds は、行のビューポート内の矩形です（行が表示されていない場合は空です）。

```go
func (p *InspectorList) Rows() []InspectorRow
```

```go
func (p *InspectorList) Select(id string)
```

Select は、OnSelect を呼び出さずに、ID で行を選択して表示範囲に入るようにスクロールします。

```go
func (p *InspectorList) Selected() string
```

```go
func (p *InspectorList) SetRows(rows []InspectorRow)
```

SetRows は行を置き換え、ID に基づいて選択状態を維持します。

ターミナルでこの API を読むには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInspectorList` を実行します。
