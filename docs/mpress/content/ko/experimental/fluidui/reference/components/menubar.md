---
title: "메뉴 모음"
description: "메뉴 모음은 애플리케이션 상단에 파일, 편집, 보기 등의 메뉴를 가로로 배치한 영역입니다. 각 메뉴를 열면 작업 목록이 표시되며, 하나가 열린 상태에서는 포인터나 화살표 키로 다른 메뉴를 지나갈 때 해당 메뉴가 열립니다."
slug: "experimental/fluidui/reference/components/menubar"
sourcePath: "experimental/fluidui/reference/components/menubar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/menubar-dark.webp?theme=dark" alt="파일, 편집, 보기 메뉴가 있는 메뉴 모음 위에 &#39;마지막 작업: 없음&#39;이라는 문구가 표시되어 있고, 그 아래에는 파일 메뉴가 열려 새 창, 열기, 구분선, 종료가 각각 단축키와 함께 나열된 모습" width="645" height="320">
<img src="/assets/fluidui/reference/menubar-light.webp?theme=light" alt="파일, 편집, 보기 메뉴가 있는 메뉴 모음 위에 &#39;마지막 작업: 없음&#39;이라는 문구가 표시되어 있고, 그 아래에는 파일 메뉴가 열려 새 창, 열기, 구분선, 종료가 각각 단축키와 함께 나열된 모습" width="645" height="320">
</figure>

## 예제

위 그림을 그리는 코드입니다. `Element`을 반환하며, 이를 받는 창 트리의 어느 위치에나 배치할 수 있습니다.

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

NewMenubar는 애플리케이션 메뉴 모음입니다. Options.ID는 id로 대체됩니다. Into를 사용하여 해당 \*Menubar에 접근할 수 있습니다.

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

#### 메서드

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

SelectOption은 Go에 전달되는 값과 화면에 표시되는 레이블을 분리합니다.

### UI.AddMenubar

```go
func (ui *UI) AddMenubar(options MenubarOptions) (*Menubar, error)
```

### UI.OpenMenu

```go
func (ui *UI) OpenMenu(id string) error
```

OpenMenu는 드롭다운 메뉴를 엽니다. 항목은 Select와 키보드, 휠 및 충돌 처리를 공유하며, 작업 항목은 해당 값 문자열과 함께 Click 이벤트를 발생시킵니다.

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMenubar`을 실행하세요.
