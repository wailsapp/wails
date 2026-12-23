---
title: "명령"
description: "명령 팔레트는 작업 목록을 검색하는 검색 상자입니다. 입력하면 목록이 필터링되고, 화살표 키로 목록을 이동하며, Enter 키를 누르면 선택한 작업이 실행됩니다."
slug: "experimental/fluidui/reference/components/command"
sourcePath: "experimental/fluidui/reference/components/command.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/command-dark.webp?theme=dark" alt="Type a command or search라고 표시된 검색 상자와 File 및 View라는 두 작업 그룹이 있으며 각 작업에 키보드 단축키가 표시된 명령 팔레트" width="644" height="567">
<img src="/assets/fluidui/reference/command-light.webp?theme=light" alt="Type a command or search라고 표시된 검색 상자와 File 및 View라는 두 작업 그룹이 있으며 각 작업에 키보드 단축키가 표시된 명령 팔레트" width="644" height="567">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에나 넣을 수 있습니다.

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

CommandOptions는 검색 가능한 작업 목록을 구성합니다. 자동 생성된 InputKind 자식인 ID+"::input"이 키보드 포커스를 소유하며 일반적인 텍스트 편집 및 클립보드 API를 지원합니다. Selected는 항목 ID입니다. Query와 Selected는 SetCommandQuery 및 SetCommandSelected로 변경할 수 있습니다. Filter는 일치 항목에 대해 양수 점수를 반환하며 점수가 높은 항목이 먼저 정렬됩니다. nil이면 cmdk의 기본 퍼지 점수 계산기를 사용합니다. DisableFiltering을 사용하면 모든 항목이 선언 순서대로 표시됩니다.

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

CommandItem은 명령 메뉴의 작업입니다. ID는 해당 메뉴 내에서 고유해야 합니다. Value의 기본값은 Text이며, Keywords는 추가 검색 별칭입니다. Group은 CommandGroup ID를 지정하며, 그룹에 속하지 않는 작업이면 비워 둡니다. Shortcut은 시각적 안내일 뿐, 자동으로 등록되는 전역 키보드 단축키가 아닙니다.

### CommandGroup

```go
type CommandGroup struct {
	ID, Heading     string
	SeparatorBefore bool
}
```

CommandGroup은 그룹 앞에 제목과 선택적 구분선을 제공합니다. 쿼리가 없으면 그룹은 선언 순서를 유지하고, 필터링 중에는 각 그룹에서 가장 높은 일치 점수를 받은 항목을 기준으로 순위가 정해집니다. 필터링 중에는 구분선이 숨겨집니다.

### CommandSelection

```go
type CommandSelection struct {
	ID, Value, Text, Query string
}
```

Enter 키를 누르거나 항목 클릭이 완료되면 CommandSelection이 Commit과 함께 발생합니다. 활성 결과를 이동하거나 쿼리를 편집하는 것만으로는 작업이 호출되지 않습니다.

### CommandState

```go
type CommandState struct {
	Query, Selected string
	VisibleIDs      []string
}
```

쿼리나 활성 결과가 변경되면 CommandState가 Change와 함께 발생합니다. VisibleIDs는 표시 순서대로 정렬된 복사본이며, 비활성화된 결과도 계속 표시됩니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCommand`을 실행하세요.
