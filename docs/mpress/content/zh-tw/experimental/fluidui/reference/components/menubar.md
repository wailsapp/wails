---
title: "選單列"
description: "選單列是位於應用程式頂端的一排選單，例如「檔案」、「編輯」和「檢視」。每個選單都會開啟一組操作；開啟其中一個選單後，當指標或方向鍵移到其他選單上時，其他選單也會隨之開啟。"
slug: "experimental/fluidui/reference/components/menubar"
sourcePath: "experimental/fluidui/reference/components/menubar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/menubar-dark.webp?theme=dark" alt="選單列上方有一行「上次操作：無」，選單列包含「檔案」、「編輯」和「檢視」，其下方開啟了「檔案」選單，依序列出「新增視窗」、「開啟」、分隔線和「結束」，每個項目都有快速鍵" width="645" height="320">
<img src="/assets/fluidui/reference/menubar-light.webp?theme=light" alt="選單列上方有一行「上次操作：無」，選單列包含「檔案」、「編輯」和「檢視」，其下方開啟了「檔案」選單，依序列出「新增視窗」、「開啟」、分隔線和「結束」，每個項目都有快速鍵" width="645" height="320">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，可放在視窗樹中任何接受此項目的位置。

```go
func menubarExample() fluidui.Element {
	status := fluidui.NewText("Last action: none", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(420)},
		status,
		fluidui.NewMenubar(fluidui.MenubarOptions{
			Menus: []fluidui.MenubarMenu{
				{ID: "file", Label: "File", Items: []fluidui.SelectOption{
					{Value: "new", Label: "New window", Shortcut: "Ctrl+N"},
					{Value: "open", Label: "Open...", Shortcut: "Ctrl+O"},
					{Value: "sep", Kind: fluidui.MenuSeparator},
					{Value: "quit", Label: "Quit", Shortcut: "Ctrl+Q"}}},
				{ID: "edit", Label: "Edit", Items: []fluidui.SelectOption{
					{Value: "undo", Label: "Undo", Shortcut: "Ctrl+Z"}, {Value: "redo", Label: "Redo", Shortcut: "Ctrl+Shift+Z"}}},
				{ID: "view", Label: "View", Items: []fluidui.SelectOption{
					{Value: "sidebar", Label: "Sidebar", Kind: fluidui.MenuCheckbox, Checked: true}, {Value: "zoom", Label: "Zoom in"}}},
			},
			OnAction: func(value string) { status.Widget.Text = "Last action: " + value },
		}).ID("bar"))
}
```

## API

### NewMenubar

```go
func NewMenubar(options MenubarOptions) Element
```

NewMenubar 是應用程式選單列。Options.ID 會由 id 取代。使用 Into 來存取其\*Menubar。

### MenubarOptions

```go
type MenubarOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Menus      []MenubarMenu
	OnAction   func(string)
	OnChange   func(MenuChange)
}
```

### MenubarMenu

```go
type MenubarMenu struct {
	ID, Label string
	Disabled  bool
	Items     []SelectOption
}
```

### Menubar

```go
type Menubar struct {
	// contains filtered or unexported fields
}
```

#### 方法

```go
func (m *Menubar) Root() *Widget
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

SelectOption 將傳遞給 Go 的值與顯示的標籤分開。

### UI.AddMenubar

```go
func (ui *UI) AddMenubar(options MenubarOptions) (*Menubar, error)
```

### UI.OpenMenu

```go
func (ui *UI) OpenMenu(id string) error
```

OpenMenu 會開啟下拉式選單。項目與 Select 共用鍵盤、滾輪及碰撞處理機制；操作項目會發出 Click，並以其值字串作為內容。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMenubar`，並使用上方任一名稱。
