---
title: "드롭다운 메뉴"
description: "드롭다운 메뉴는 작업 목록을 여는 버튼입니다. 항목에는 단축키, 구분선, 체크 표시, 하위 메뉴를 포함할 수 있으며, 키보드로 네이티브 메뉴처럼 조작할 수 있습니다."
slug: "experimental/fluidui/reference/components/dropdown-menu"
sourcePath: "experimental/fluidui/reference/components/dropdown-menu.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/dropdown-menu-dark.webp?theme=dark" alt="내 계정 버튼 아래에 열린 메뉴로, 단축키가 있는 프로필, 결제, 구분선, 선택된 간단히 보기, 하위 메뉴 화살표가 있는 도움말이 나열되어 있음" width="281" height="316">
<img src="/assets/fluidui/reference/dropdown-menu-light.webp?theme=light" alt="내 계정 버튼 아래에 열린 메뉴로, 단축키가 있는 프로필, 결제, 구분선, 선택된 간단히 보기, 하위 메뉴 화살표가 있는 도움말이 나열되어 있음" width="281" height="316">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 이를 받는 창 트리의 어느 위치에나 배치할 수 있습니다.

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

SelectOption은 Go에 전달되는 값과 화면에 표시되는 레이블을 분리합니다.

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

MenuChange는 상태가 변경된 체크 가능한 드롭다운 항목을 식별합니다.

### UI.OpenMenu

```go
func (ui *UI) OpenMenu(id string) error
```

OpenMenu는 드롭다운 메뉴를 엽니다. 항목은 Select와 키보드, 휠 및 충돌 처리를 공유하며, 작업 항목은 값 문자열과 함께 Click을 내보냅니다.

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDropdownMenu`을 실행하세요.
