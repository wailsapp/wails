---
title: "檢查器清單"
description: "檢查器清單以瀏覽器開發人員工具的樣式顯示具名值。資料列可包含用來停用項目的核取方塊、色票、加上刪除線的值，以及右側的來源。"
slug: "experimental/fluidui/reference/components/inspector-list"
sourcePath: "experimental/fluidui/reference/components/inspector-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/inspector-list-dark.webp?theme=dark" alt="button.primary 的 CSS 宣告清單，每個項目都有核取方塊、名稱、值與來源行；其中一個色彩附有藍色色票，另有一個宣告加上刪除線" width="794" height="211">
<img src="/assets/fluidui/reference/inspector-list-light.webp?theme=light" alt="button.primary 的 CSS 宣告清單，每個項目都有核取方塊、名稱、值與來源行；其中一個色彩附有藍色色票，另有一個宣告加上刪除線" width="794" height="211">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回`Element`，您可以將其放在視窗樹狀結構中任何可接受此項目的位置。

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

NewInspectorList 是名稱和值的清單，就像檢查器顯示所選項目的屬性一樣：資料列可停用、展開、著色或執行動作。Options.ID 會由 id 取代。使用 Into 取得其\*InspectorList。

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

InspectorRow 是屬性清單中的一個資料列。

### InspectorRowKind

```go
type InspectorRowKind uint8
```

InspectorRowKind 表示屬性清單資料列的種類。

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

AddInspectorList 會將檢查器清單加入 UI，方式與 NewInspectorList 和 AddTree 相同。

### InspectorList

```go
type InspectorList struct {
	// contains filtered or unexported fields
}
```

InspectorList 是名稱／值資料列的虛擬化清單，支援區段標題、展開與收合、刪除線和色票，呈現樣式或計算值窗格的結構。所有方法都必須在 UI goroutine 上執行。

#### 方法

```go
func (p *InspectorList) Hovered() string
```

```go
func (p *InspectorList) Reveal(id string)
```

Reveal 會捲動清單，使資料列顯示在可見範圍內。

```go
func (p *InspectorList) Root() *Widget
```

```go
func (p *InspectorList) RowBounds(id string) Rect
```

RowBounds 是資料列在檢視區中的矩形範圍（未顯示時為空）。

```go
func (p *InspectorList) Rows() []InspectorRow
```

```go
func (p *InspectorList) Select(id string)
```

Select 會依 ID 選取資料列並捲動至可見範圍內，但不會呼叫 OnSelect。

```go
func (p *InspectorList) Selected() string
```

```go
func (p *InspectorList) SetRows(rows []InspectorRow)
```

SetRows 會取代資料列，並依 ID 保留選取狀態。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInspectorList`。
