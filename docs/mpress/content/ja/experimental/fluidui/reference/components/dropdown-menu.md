---
title: "ドロップダウンメニュー"
description: "ドロップダウンメニューは、アクションの一覧を開くボタンです。項目にはショートカット、区切り線、チェックマーク、サブメニューを設定でき、ネイティブメニューと同様にキーボードで操作できます。"
slug: "experimental/fluidui/reference/components/dropdown-menu"
sourcePath: "experimental/fluidui/reference/components/dropdown-menu.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/dropdown-menu-dark.webp?theme=dark" alt="「マイアカウント」ボタンの下に開いたメニュー。ショートカット付きの「プロフィール」、「請求」、区切り線、チェック済みの「コンパクト表示」、サブメニュー矢印付きの「ヘルプ」が並んでいる" width="281" height="316">
<img src="/assets/fluidui/reference/dropdown-menu-light.webp?theme=light" alt="「マイアカウント」ボタンの下に開いたメニュー。ショートカット付きの「プロフィール」、「請求」、区切り線、チェック済みの「コンパクト表示」、サブメニュー矢印付きの「ヘルプ」が並んでいる" width="281" height="316">
</figure>

## 例

これは、上の図を描画したコードです。`Element` を返すため、ウィンドウのツリーがこれを受け取る任意の場所に配置できます。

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

SelectOption は、Go に渡される値と表示ラベルを分離します。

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

MenuChange は、状態が変更されたチェック可能なドロップダウン項目を識別します。

### UI.OpenMenu

```go
func (ui *UI) OpenMenu(id string) error
```

OpenMenu はドロップダウンメニューを開きます。項目は Select と同じキーボード操作、ホイール操作、衝突処理を使用します。アクション項目は、その値の文字列を伴う Click を発行します。

この API をターミナルで参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDropdownMenu` を実行します。
