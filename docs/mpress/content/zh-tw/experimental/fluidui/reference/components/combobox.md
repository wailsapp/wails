---
title: "下拉式組合方塊"
description: "下拉式組合方塊是一種文字輸入欄位，會顯示建議清單，並隨著使用者輸入逐步縮小範圍。它適合用於較長的清單，也可清除已選項目。"
slug: "experimental/fluidui/reference/components/combobox"
sourcePath: "experimental/fluidui/reference/components/combobox.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/combobox-dark.webp?theme=dark" alt="一個預留位置文字為「搜尋框架」的下拉式組合方塊，其清單在下方展開，顯示 Wails、Gio、Ebitengine 和 Fyne" width="487" height="315">
<img src="/assets/fluidui/reference/combobox-light.webp?theme=light" alt="一個預留位置文字為「搜尋框架」的下拉式組合方塊，其清單在下方展開，顯示 Wails、Gio、Ebitengine 和 Fyne" width="487" height="315">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回一個`Element`，你可以將它放在視窗樹中任何接受此類值的位置。

```go
func comboboxExample() fluidui.Element {
	status := fluidui.NewText("Search a framework", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(300)},
		fluidui.NewCombobox(fluidui.ComboboxProps{
			Placeholder: "Search a framework",
			Options: fluidui.ComboboxOptions{
				ShowClear:     true,
				AutoHighlight: true,
				Options: []fluidui.ComboboxOption{
					{Value: "wails", Text: "Wails"},
					{Value: "gio", Text: "Gio"},
					{Value: "ebiten", Text: "Ebitengine"},
					{Value: "fyne", Text: "Fyne"},
				},
			},
			OnChange: func(choice fluidui.ComboboxSelection) { status.Widget.Text = "Selected: " + choice.Text },
		}).ID("framework"),
		status)
}
```

## API

### NewCombobox

```go
func NewCombobox(props ComboboxProps) Element
```

### ComboboxProps

```go
type ComboboxProps struct {
	Options            ComboboxOptions
	Placeholder        string
	Disabled, Invalid  bool
	OnChange, OnCommit func(ComboboxSelection)
	OnQueryChange      func(string)
	OnOpenChange       func(bool)
}
```

### ComboboxOptions

```go
type ComboboxOptions struct {
	Options                    []ComboboxOption
	Selected, Query, EmptyText string
	ShowClear, AutoHighlight   bool
	DisableLoop                bool
	MaxHeight                  float64
	Filter                     func(ComboboxOption, string) bool
	// contains filtered or unexported fields
}
```

ComboboxOptions 用於設定可編輯的單選下拉式組合方塊。Selected 是已確認的 Value，而 Query 是可編輯的標籤。產生的 ID+"::input" 支援一般文字選取、編輯記錄和剪貼簿。呼叫 Add 後，請使用 setter，而不要直接指定 Selected 或 Query。

篩選會保留選項順序，並以不區分大小寫的子字串比對標籤和 Keywords。Filter 可提供符合地區設定的比對方式或不同的篩選規則；此預設行為不會重現 Intl.Collator 的地區設定規則。MaxHeight 會限制可捲動清單的高度（預設為348個邏輯像素）。AutoHighlight 會在輸入時選取第一個啟用的結果；否則，只有方向鍵和指標移動會反白顯示結果。導覽預設會循環。

### ComboboxOption

```go
type ComboboxOption struct {
	Value, Text string
	Icons       IconSlots
	Disabled    bool
	Keywords    []string
}
```

ComboboxOption 代表單一選項。Value 不得為空且必須唯一；Text 預設為 Value。停用的選項仍會顯示，但無法選取。

### ComboboxSelection

```go
type ComboboxSelection struct{ Value, Text string }
```

ComboboxSelection 是已確認選項的不可變快照。清除後，兩個欄位皆為空；反白顯示的結果不代表已選取。

### UI.OpenCombobox

```go
func (ui *UI) OpenCombobox(id string) error
```

OpenCombobox 會開啟錨定的清單，同時讓鍵盤焦點留在其輸入欄位中。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCombobox`，並使用上述任一名稱。
