---
title: "選取方塊"
description: "選取方塊會在按鈕中顯示已選取的選項，並在彈出式選單中列出各選項。它支援群組、圖示和鍵盤搜尋。"
slug: "experimental/fluidui/reference/components/select"
sourcePath: "experimental/fluidui/reference/components/select.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/select-dark.webp?theme=dark" alt="一個顯示「香蕉」的選取方塊，其彈出式選單在下方展開，列出「蘋果」、「香蕉」（已勾選）、「櫻桃」和「葡萄」" width="436" height="312">
<img src="/assets/fluidui/reference/select-light.webp?theme=light" alt="一個顯示「香蕉」的選取方塊，其彈出式選單在下方展開，列出「蘋果」、「香蕉」（已勾選）、「櫻桃」和「葡萄」" width="436" height="312">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，您可以將其放在視窗樹中任何接受此類項目的位置。

```go
func selectExample() fluidui.Element {
	status := fluidui.NewText("Pick a fruit", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(260)},
		fluidui.NewSelect(fluidui.SelectProps{
			Placeholder: "Select a fruit",
			Value:       "banana",
			Options: []fluidui.SelectOption{
				{Value: "apple", Label: "Apple"},
				{Value: "banana", Label: "Banana"},
				{Value: "cherry", Label: "Cherry"},
				{Value: "grape", Label: "Grape"},
			},
			OnChange: func(fruit string) { status.Widget.Text = "You picked " + fruit },
		}).ID("fruit"),
		status)
}
```

## API

### NewSelect

```go
func NewSelect(props SelectProps) Element
```

### SelectProps

```go
type SelectProps struct {
	Value, Placeholder string
	Options            []SelectOption
	Disabled, Invalid  bool
	// PopupAnimation overrides the entrance of this select's menu.
	PopupAnimation PopupAnimation
	OnChange       func(string)
}
```

### SelectOption

```go
type SelectOption struct {
	Value, Label string
	// Icons occupies the label row; selection marks, shortcuts and submenu arrows retain their own slots.
	Icons    IconSlots
	Disabled bool
	Kind     MenuItemKind
	Checked  bool
	Group    string
	Variant  Variant
	// Children turn an action into a submenu trigger. Values are unique across
	// the whole menu tree so Click and Change identify a single item.
	Children     []SelectOption
	SubmenuWidth float64
	Shortcut     string
	Inset        bool
}
```

SelectOption 將傳遞給 Go 的值與其顯示標籤分開。

### UI.OpenSelect

```go
func (ui *UI) OpenSelect(id string) error
```

OpenSelect 會開啟已啟用選取方塊的清單。PopupBounds 可以覆寫預設顯示於觸發元件下方的位置；選項會顯示為高度32px 的列。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSelect`。
