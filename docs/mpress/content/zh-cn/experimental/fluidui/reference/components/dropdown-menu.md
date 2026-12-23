---
title: "下拉菜单"
description: "下拉菜单是一个用于打开操作列表的按钮。菜单项可以包含快捷键、分隔线、勾选标记和子菜单，并且该菜单支持像原生菜单一样通过键盘操作。"
slug: "experimental/fluidui/reference/components/dropdown-menu"
sourcePath: "experimental/fluidui/reference/components/dropdown-menu.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/dropdown-menu-dark.webp?theme=dark" alt="“我的账户”按钮下方打开的菜单，其中依次列出带快捷键的“个人资料”、“账单”、一条分隔线、已勾选的“紧凑视图”，以及带子菜单箭头的“帮助”" width="281" height="316">
<img src="/assets/fluidui/reference/dropdown-menu-light.webp?theme=light" alt="“我的账户”按钮下方打开的菜单，其中依次列出带快捷键的“个人资料”、“账单”、一条分隔线、已勾选的“紧凑视图”，以及带子菜单箭头的“帮助”" width="281" height="316">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，你可以将其放在窗口树中任何接受该对象的位置。

```go
func dropdownMenuExample() fluidui.Element {
	status := fluidui.NewText("Choose an action", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewDropdownMenu("My account", fluidui.DropdownMenuProps{
			Variant: fluidui.Outline,
			Options: []fluidui.SelectOption{
				{Value: "profile", Label: "Profile", Shortcut: "Ctrl+P"},
				{Value: "billing", Label: "Billing"},
				{Value: "sep", Kind: fluidui.MenuSeparator},
				{Value: "compact", Label: "Compact view", Kind: fluidui.MenuCheckbox, Checked: true},
				{Value: "help", Label: "Help", Children: []fluidui.SelectOption{
					{Value: "docs", Label: "Documentation"}, {Value: "support", Label: "Contact support"}}},
			},
			OnAction: func(value string) { status.Widget.Text = "Chose " + value },
		}).ID("account"),
		status)
}
```

## API

### NewDropdownMenu

```go
func NewDropdownMenu(text string, props DropdownMenuProps) Element
```

### DropdownMenuProps

```go
type DropdownMenuProps struct {
	Options  []SelectOption
	Variant  Variant
	Disabled bool
	// PopupAnimation overrides the entrance of this menu.
	PopupAnimation PopupAnimation
	OnAction       func(string)
	OnChange       func(MenuChange)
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

SelectOption 将传递给 Go 的值与显示的标签分开。

### MenuItemKind

```go
type MenuItemKind string
```

```go
const (
	MenuItem MenuItemKind = ""
	// MenuCheckbox toggles without dismissing the menu. Call UI.CloseSelect in
	// an event callback to dismiss it explicitly.
	MenuCheckbox  MenuItemKind = "checkbox"
	MenuRadio     MenuItemKind = "radio"
	MenuSeparator MenuItemKind = "separator"
	MenuLabel     MenuItemKind = "label"
)
```

### MenuChange

```go
type MenuChange struct {
	Value, Group string
	Checked      bool
}
```

MenuChange 标识状态发生变化的可勾选下拉菜单项。

### UI.OpenMenu

```go
func (ui *UI) OpenMenu(id string) error
```

OpenMenu 用于打开下拉菜单。菜单项与 Select 共用键盘、滚轮和碰撞处理逻辑；操作项会发出 Click 事件，并以其值字符串作为事件值。

要在终端中查看此 API，请使用上面的任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDropdownMenu`。
