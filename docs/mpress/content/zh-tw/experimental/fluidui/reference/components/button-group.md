---
title: "按鈕群組"
description: "按鈕群組會將相關按鈕合併成單一分段控制項，並可選擇在按鈕之間加入分隔線和文字標籤。"
slug: "experimental/fluidui/reference/components/button-group"
sourcePath: "experimental/fluidui/reference/components/button-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/button-group-dark.webp?theme=dark" alt="由三個次要按鈕「清單」、「網格」和「看板」組成的相連橫列，按鈕間有細分隔線；第二個相連群組包含「縮放」標籤和兩個僅含圖示的按鈕；另有一行文字顯示「選擇版面配置」" width="322" height="214">
<img src="/assets/fluidui/reference/button-group-light.webp?theme=light" alt="由三個次要按鈕「清單」、「網格」和「看板」組成的相連橫列，按鈕間有細分隔線；第二個相連群組包含「縮放」標籤和兩個僅含圖示的按鈕；另有一行文字顯示「選擇版面配置」" width="322" height="214">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，您可以將其放在視窗樹中任何接受此項目的位置。

```go
func buttonGroupExample() fluidui.Element {
	status := fluidui.NewText("Choose a layout", fluidui.TextProps{})
	pick := func(name string) func() { return func() { status.Widget.Text = name + " layout" } }
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, AlignItems: fluidui.AlignStart},
		fluidui.NewButtonGroup(fluidui.ButtonGroupOptions{},
			fluidui.NewButton("List", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("List")}),
			fluidui.NewButtonGroupSeparator(fluidui.ButtonGroupSeparatorOptions{}),
			fluidui.NewButton("Grid", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("Grid")}).ID("grid"),
			fluidui.NewButtonGroupSeparator(fluidui.ButtonGroupSeparatorOptions{}),
			fluidui.NewButton("Board", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("Board")})),
		// A group can also hold plain text, and stack its buttons.
		fluidui.NewButtonGroup(fluidui.ButtonGroupOptions{},
			fluidui.NewButtonGroupText("Zoom"),
			fluidui.NewButton("Zoom out", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Minus}, IconOnly: true}),
			fluidui.NewButton("Zoom in", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Plus}, IconOnly: true})).ID("zoom"),
		status)
}
```

## API

### NewButtonGroup

```go
func NewButtonGroup(options ButtonGroupOptions, children ...Element) Element
```

NewButtonGroup會將相關按鈕合併成單一控制項：子項目共用邊框，且只有群組的外側邊角會呈圓角。每個按鈕仍是獨立的 Tab 停駐點，並有各自的事件。子項目可以是按鈕、切換按鈕、NewButtonGroupText標籤和NewButtonGroupSeparator分隔線；巢狀群組會保留自己的相連樣式。Vertical會將子項目垂直堆疊。

### ButtonGroupOptions

```go
type ButtonGroupOptions struct {
	Vertical bool
}
```

ButtonGroupOptions會銜接直接子項目的邊角和邊框。巢狀群組之間相隔八個像素，且各自保留其中子項目的相連樣式。按鈕仍是個別的 Tab 停駐點，並具有一般的點擊和鍵盤事件。

### NewButtonGroupSeparator

```go
func NewButtonGroupSeparator(options ButtonGroupSeparatorOptions) Element
```

NewButtonGroupSeparator是按鈕群組中位於按鈕之間的細分隔線，適用於自身樣式沒有邊框可分隔彼此的按鈕。

### ButtonGroupSeparatorOptions

```go
type ButtonGroupSeparatorOptions struct {
	Horizontal bool
}
```

無論所屬群組的方向為何，ButtonGroupSeparatorOptions預設都會使用垂直分隔線。若要在垂直群組中使用分隔線，請設定Horizontal。

### NewButtonGroupText

```go
func NewButtonGroupText(text string) Element
```

NewButtonGroupText是按鈕群組內的標籤，例如單位，或相鄰按鈕的說明文字。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewButtonGroup`。
