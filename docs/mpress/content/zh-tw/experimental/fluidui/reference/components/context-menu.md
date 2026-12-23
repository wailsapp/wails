---
title: "內容選單"
description: "內容選單會在使用者按一下滑鼠右鍵的位置開啟，也可透過鍵盤按 Shift+F10 開啟，並提供適用於指標下方項目的操作。它接受與下拉式選單相同的選項。"
slug: "experimental/fluidui/reference/components/context-menu"
sourcePath: "experimental/fluidui/reference/components/context-menu.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/context-menu-dark.webp?theme=dark" alt="名為 Quarterly report.pdf 的檔案列，旁邊開啟的選單依序列出「開啟」、「重新命名」、分隔線，以及紅色的「移至垃圾桶」" width="639" height="260">
<img src="/assets/fluidui/reference/context-menu-light.webp?theme=light" alt="名為 Quarterly report.pdf 的檔案列，旁邊開啟的選單依序列出「開啟」、「重新命名」、分隔線，以及紅色的「移至垃圾桶」" width="639" height="260">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，你可以將其放在視窗樹中任何接受此項目的位置。

```go
func contextMenuExample() fluidui.Element {
	status := fluidui.NewText("Right-click the file", fluidui.TextProps{})
	file := fluidui.NewContextMenu(fluidui.ContextMenuProps{
		Options: []fluidui.SelectOption{
			{Value: "open", Label: "Open", Shortcut: "Enter"},
			{Value: "rename", Label: "Rename", Shortcut: "F2"},
			{Value: "sep", Kind: fluidui.MenuSeparator},
			{Value: "delete", Label: "Move to trash", Variant: fluidui.Destructive},
		},
		OnAction: func(value string) { status.Widget.Text = "Chose " + value },
	}, fluidui.NewItem("Quarterly report.pdf", fluidui.ItemProps{Description: "2.4 MB, edited yesterday", Variant: fluidui.Outline})).ID("file").
		WithWidth(fluidui.Px(320))
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart}, file, status)
}
```

## API

### NewContextMenu

```go
func NewContextMenu(props ContextMenuProps, children ...Element) Element
```

### ContextMenuProps

```go
type ContextMenuProps = DropdownMenuProps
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

### UI.OpenContextMenu

```go
func (ui *UI) OpenContextMenu(id string, x, y float64) error
```

OpenContextMenu 會在檢視區中的指定點開啟選單，座標單位為邏輯像素。選單會優先顯示在該點右側，並視需要翻轉或位移，以維持在檢視區內。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewContextMenu`。
