---
title: "命令"
description: "命令選擇區是在動作清單上提供的搜尋框。輸入文字會篩選清單，方向鍵可在清單中移動，按 Enter 則會執行所選動作。"
slug: "experimental/fluidui/reference/components/command"
sourcePath: "experimental/fluidui/reference/components/command.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/command-dark.webp?theme=dark" alt="一個命令選擇區，其中的搜尋框顯示「輸入命令或搜尋」，並包含「檔案」與「檢視」兩組動作，每個動作均附有鍵盤快速鍵" width="644" height="567">
<img src="/assets/fluidui/reference/command-light.webp?theme=light" alt="一個命令選擇區，其中的搜尋框顯示「輸入命令或搜尋」，並包含「檔案」與「檢視」兩組動作，每個動作均附有鍵盤快速鍵" width="644" height="567">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，您可以將其放在視窗樹中任何接受此項目的位置。

```go
func commandExample() fluidui.Element {
	status := fluidui.NewText("Type to search, Enter to run", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewCommand(fluidui.CommandProps{
			Options: fluidui.CommandOptions{
				Placeholder: "Type a command or search...",
				EmptyText:   "No results found.",
				Groups: []fluidui.CommandGroup{
					{ID: "file", Heading: "File"},
					{ID: "view", Heading: "View", SeparatorBefore: true},
				},
				Items: []fluidui.CommandItem{
					{ID: "new", Text: "New file", Group: "file", Shortcut: "Ctrl+N"},
					{ID: "open", Text: "Open folder", Group: "file", Shortcut: "Ctrl+O"},
					{ID: "save", Text: "Save all", Group: "file", Shortcut: "Ctrl+Shift+S"},
					{ID: "sidebar", Text: "Toggle sidebar", Group: "view", Shortcut: "Ctrl+B"},
					{ID: "zoom", Text: "Zoom in", Group: "view", Keywords: []string{"bigger"}},
				},
			},
			OnSelect: func(selection fluidui.CommandSelection) { status.Widget.Text = "Ran " + selection.Text },
		}).WithWidth(fluidui.Px(420)),
		status)
}
```

## API

### NewCommand

```go
func NewCommand(props CommandProps) Element
```

### CommandProps

```go
type CommandProps struct {
	Options  CommandOptions
	Disabled bool
	OnChange func(CommandState)
	OnSelect func(CommandSelection)
}
```

### CommandOptions

```go
type CommandOptions struct {
	Items                                       []CommandItem
	Groups                                      []CommandGroup
	Query, Selected, Placeholder, EmptyText     string
	Loop, DisableFiltering                      bool
	DisablePointerSelection, DisableVimBindings bool
	Filter                                      func(value, search string, keywords []string) float64
	// contains filtered or unexported fields
}
```

CommandOptions 用於設定可搜尋的動作清單。其產生的 InputKind 子項 ID+"::input" 會取得鍵盤焦點，並支援一般文字編輯與剪貼簿 API。Selected 是項目 ID。您可以使用 SetCommandQuery 和 SetCommandSelected 變更 Query 與 Selected。若項目相符，Filter 會傳回正分（分數越高，排序越前）；設為 nil 時會使用 cmdk 的預設模糊比對評分器。DisableFiltering 會依宣告順序顯示所有項目。

### CommandItem

```go
type CommandItem struct {
	ID, Text, Value, Group, Icon, Shortcut string
	Icons                                  IconSlots
	Keywords                               []string
	Disabled                               bool
	// PaintIcon draws custom content in the 16px icon slot. When present it
	// takes precedence over Icons.Leading and Icon and inherits clipping and opacity.
	PaintIcon func(*Renderer, Rect)
}
```

CommandItem 是命令選單中的一項動作。ID 在其選單中必須是唯一的。Value 預設為 Text；Keywords 是額外的搜尋別名。Group 可指定 CommandGroup ID，若為空值則表示未分組的動作。Shortcut 只是視覺提示，並非自動註冊的全域鍵盤快速鍵。

### CommandGroup

```go
type CommandGroup struct {
	ID, Heading     string
	SeparatorBefore bool
}
```

CommandGroup 會為群組提供標題，並可選擇在群組前加入分隔線。沒有查詢時，群組會維持宣告順序；篩選時，則依群組中最相符的項目排序。篩選期間會隱藏分隔線。

### CommandSelection

```go
type CommandSelection struct {
	ID, Value, Text, Query string
}
```

按下 Enter 或完成項目點擊時，會隨 Commit 發出 CommandSelection。僅移動目前作用中的結果或編輯查詢並不會叫用動作。

### CommandState

```go
type CommandState struct {
	Query, Selected string
	VisibleIDs      []string
}
```

查詢或目前作用中的結果變更時，會隨 Change 發出 CommandState。VisibleIDs 是依顯示順序建立的副本；停用的結果仍會保持可見。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCommand`。
