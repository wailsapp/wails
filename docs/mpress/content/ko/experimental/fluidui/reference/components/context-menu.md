---
title: "컨텍스트 메뉴"
description: "컨텍스트 메뉴는 사용자가 마우스 오른쪽 버튼을 클릭한 위치나 키보드에서 Shift+F10을 누른 위치에 열리며, 포인터 아래에 있는 항목에 대한 작업을 표시합니다. 드롭다운 메뉴와 동일한 옵션을 사용합니다."
slug: "experimental/fluidui/reference/components/context-menu"
sourcePath: "experimental/fluidui/reference/components/context-menu.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/context-menu-dark.webp?theme=dark" alt="Quarterly report.pdf라는 파일 행과 그 옆에 열린 메뉴가 있으며, 메뉴에는 열기, 이름 바꾸기, 구분선, 빨간색으로 표시된 휴지통으로 이동이 나열되어 있음" width="639" height="260">
<img src="/assets/fluidui/reference/context-menu-light.webp?theme=light" alt="Quarterly report.pdf라는 파일 행과 그 옆에 열린 메뉴가 있으며, 메뉴에는 열기, 이름 바꾸기, 구분선, 빨간색으로 표시된 휴지통으로 이동이 나열되어 있음" width="639" height="260">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디든 넣을 수 있습니다.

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

SelectOption은 Go에 전달되는 값과 화면에 표시되는 레이블을 분리합니다.

### UI.OpenContextMenu

```go
func (ui *UI) OpenContextMenu(id string, x, y float64) error
```

OpenContextMenu은 논리 픽셀 단위로 지정된 뷰포트 지점에 메뉴를 엽니다. 메뉴는 해당 지점의 오른쪽에 표시되는 것을 우선하며, 뷰포트 안에 머물도록 방향을 뒤집거나 위치를 조정합니다.

터미널에서 이 API를 확인하려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewContextMenu`을 실행하세요.
