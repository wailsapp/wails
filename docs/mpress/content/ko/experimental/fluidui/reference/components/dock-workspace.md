---
title: "도킹 워크스페이스"
description: "도킹 워크스페이스는 탭 그룹과 분할 영역에 패널을 배치하는 IDE 스타일의 구성입니다. 사용자는 탭을 드래그하여 다른 그룹에 합치거나, 분할하거나, 플로팅 상태로 전환할 수 있고 패널을 닫을 수도 있으며, 레이아웃을 저장하고 복원할 수 있습니다. 앱에서는 NewWorkspace를 사용하세요. NewWorkspace는 NewDockWorkspace의 레이아웃 모델을 래핑하고 스킨의 크롬과 함께 마운트합니다."
slug: "experimental/fluidui/reference/components/dock-workspace"
sourcePath: "experimental/fluidui/reference/components/dock-workspace.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/dock-workspace-dark.webp?theme=dark" alt="왼쪽에는 Files 탭 그룹, 오른쪽 위에는 main.go 및 notes.md 편집기 그룹, 그 아래에는 Console 그룹이 있고 각 그룹에 탭 표시줄이 있는 워크스페이스" width="828" height="475">
<img src="/assets/fluidui/reference/dock-workspace-light.webp?theme=light" alt="왼쪽에는 Files 탭 그룹, 오른쪽 위에는 main.go 및 notes.md 편집기 그룹, 그 아래에는 Console 그룹이 있고 각 그룹에 탭 표시줄이 있는 워크스페이스" width="828" height="475">
</figure>

## 예제

위 그림을 그린 코드입니다. ID가 `parent`인 위젯 아래의 `*fluidui.UI`에 컴포넌트를 추가합니다.

```go
// A workspace is added to a live UI, inside the element named parent.
func dockWorkspaceExample(u *fluidui.UI, parent string) error {
	// Each panel's content is an ordinary element.
	pad := func(id, text string) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.AllEdges(12)}, fluidui.NewText(text, fluidui.TextProps{}).ID(id+"-text")).ID(id)
	}
	ws, err := fluidui.NewWorkspace([]fluidui.DockPanel{
		{ID: "files", Title: "Files", Icon: lucide.Folder, Content: pad("files-body", "main.go, notes.md")},
		{ID: "main.go", Title: "main.go", Content: pad("main-body", "package main")},
		{ID: "notes.md", Title: "notes.md", Content: pad("notes-body", "# Release notes")},
		{ID: "console", Title: "Console", Icon: lucide.Terminal, Content: pad("console-body", "$ go build ./...")},
	},
		// A tree of splits and tab groups. Every panel appears in exactly one group.
		fluidui.HorizontalSplit("root", 0.3,
			fluidui.TabGroup("sidebar", "files", "files"),
			fluidui.VerticalSplit("main", 0.65,
				fluidui.TabGroup("editor", "main.go", "main.go", "notes.md"),
				fluidui.TabGroup("bottom", "console", "console"))))
	if err != nil {
		return err
	}
	// Mount adds the workspace, with its tabs and splitters, inside parent.
	return ws.Mount(u, fluidui.WorkspaceProps{ID: "workspace", Parent: parent, Flex: fluidui.FlexStyle{Grow: 1}})
}
```

## API

### NewWorkspace

```go
func NewWorkspace(panels []DockPanel, root *DockNode) (*Workspace, error)
```

NewWorkspace는 어떤 항목도 마운트하기 전에 전체 트리를 검증합니다. 등록된 각 패널은 정확히 하나의 탭 그룹에 속해야 합니다.

### WorkspaceProps

```go
type WorkspaceProps struct {
	ID, Parent string
	Flex       FlexStyle
	// OnNewTab, when set, shows a "+" button after each group's last tab and
	// calls it with that group's ID. Typically it calls Workspace.AddPanel.
	OnNewTab func(group string)
}
```

WorkspaceProps는 마운트된 워크스페이스를 UI 트리에 배치합니다.

### Workspace

```go
type Workspace struct {
	*DockWorkspace
	// contains filtered or unexported fields
}
```

Workspace는 사용자가 탭을 드래그하거나, 탭을 그룹으로 합치거나, 패널을 분할하거나, 플로팅하거나, 숨기는 동안 패널 콘텐츠를 유지합니다. 라이브러리의 나머지 부분과 마찬가지로 모든 작업과 콜백은 UI goroutine에서 실행됩니다.

### DockPanel

```go
type DockPanel struct {
	ID, Title string
	Content   Element
	// Recreate builds this panel's view for another UI from application-owned
	// state. Native-window transfers require it when Content is nonempty.
	// The source is still mounted while the factory and Mounted run, allowing
	// editing, selection and scroll state to be captured before it is retired.
	Recreate            func(destination *UI) (DockContent, error)
	MinWidth, MinHeight float64
	Unclosable          bool
	// Icon is passed to the retained tab's leading icon slot for its chrome to draw.
	Icon lucide.Icon
	// Fill gives Content the whole panel, for content that scrolls itself. Otherwise
	// it sits in a scroll area of the panel's.
	Fill bool
	// Actions are this panel's own commands, listed first in its header menu.
	Actions []DockAction
	// Pins are the actions shown as header buttons until the person changes them.
	// It may name the panel's Actions and the DockAction constants.
	Pins []string
	// Toolbar names Actions shown as buttons in the tab strip after the tabs while the
	// panel is its group's selected tab, as an IDE's tool window has its toolbar there.
	// An empty name is a separator. Buttons that do not fit are left to the menu.
	Toolbar []string
	// Header gives the panel room in its group's strip, after the tabs, for controls of
	// its own, as an editor has its open files there. The dock makes an empty row,
	// whose ID PanelHeaderID gives, for the application to fill; it shows while the
	// panel is its group's chosen tab. A panel alone in its group with a Header shows
	// no tab or title: what its Header holds says what it is.
	Header bool
	// Fixed keeps the panel where the layout puts it: it cannot be dragged, floated or
	// moved to another group, and neither can a group it is in. Other panels can still
	// be arranged around it, and dropped beside it.
	Fixed bool
}
```

DockPanel은 안정적인 콘텐츠 ID를 등록합니다. 워크스페이스가 UI에 연결될 때 콘텐츠는 한 번만 마운트됩니다. Close는 콘텐츠를 숨기고 Reopen은 콘텐츠의 상태를 유지합니다.

### DockNode

```go
type DockNode struct {
	ID     string    `json:"id"`
	Tabs   []string  `json:"tabs,omitempty"`
	Active string    `json:"active,omitempty"`
	Axis   DockAxis  `json:"axis,omitempty"`
	Ratio  float64   `json:"ratio,omitempty"`
	First  *DockNode `json:"first,omitempty"`
	Second *DockNode `json:"second,omitempty"`
	// FirstSize wins when both are set.
	FirstSize  float64 `json:"firstSize,omitempty"`
	SecondSize float64 `json:"secondSize,omitempty"`
	// AutoHide reduces a docked tab group to a strip that gives its neighbours the
	// space, until the pointer or the keyboard brings the group out over them. It
	// belongs to the group, as the header and the place in a split do. It has no
	// effect on a group with no neighbours, or while the group floats.
	AutoHide bool `json:"autoHide,omitempty"`
}
```

DockNode는 탭 그룹(Tabs 및 Active)이거나 이진 분할(Axis, Ratio, First 및 Second)입니다. 상위 노드가 정규화되어도 ID는 그대로 유지됩니다. Ratio는 구분선을 제외한 사용 가능 공간에서 첫 번째 자식이 차지하는 비율입니다. 그 대신 FirstSize 또는 SecondSize를 사용하면 워크스페이스의 크기가 변경될 때 해당 자식의 크기를 논리 픽셀 단위로 유지하므로, 측면 열은 제자리에 있고 가운데 영역이 줄어듭니다.

### TabGroup

```go
func TabGroup(id, active string, panels ...string) *DockNode
```

TabGroup은 패널 ID를 보유하는 리프 노드이며, active는 선택된 패널입니다.

### HorizontalSplit

```go
func HorizontalSplit(id string, ratio float64, first, second *DockNode) *DockNode
```

HorizontalSplit은 first를 second의 왼쪽에 배치합니다. ratio는 first가 차지하는 비율입니다.

### VerticalSplit

```go
func VerticalSplit(id string, ratio float64, first, second *DockNode) *DockNode
```

VerticalSplit은 first를 second의 위쪽에 배치합니다. ratio는 first가 차지하는 비율입니다.

### NewDockWorkspace

```go
func NewDockWorkspace(panels []DockPanel, layout DockLayout) (*DockWorkspace, error)
```

### DockLayout

```go
type DockLayout struct {
	Version       int          `json:"version"`
	Root          *DockNode    `json:"root,omitempty"`
	Floating      []DockFloat  `json:"floating,omitempty"`
	Hidden        []DockHidden `json:"hidden,omitempty"`
	Frame         string       `json:"frame,omitempty"`
	PreviousFrame string       `json:"previousFrame,omitempty"`
	// Pins lists, by panel, the actions shown as header buttons. A panel with no
	// entry uses DockPanel.Pins; an empty entry means the person removed them all.
	Pins map[string][]string `json:"pins,omitempty"`
}
```

DockLayout에는 레이아웃 상태만 포함됩니다. 애플리케이션 콘텐츠는 별도로 등록되며 RestoreJSON에 의해 직렬화되거나 다시 생성되지 않습니다.

### DockWorkspace

```go
type DockWorkspace struct {

	// AnimationDuration controls rearrangements, including drag previews; zero is immediate.
	// ReducedMotion disables animation, including transitions already running.
	AnimationDuration time.Duration
	ReducedMotion     bool
	// DropSettle is how long the pointer must rest on a new drop target before the
	// layout makes room for it, so that sweeping across panels moves nothing.
	// Zero makes room at once. Release always takes the target under the pointer.
	DropSettle time.Duration
	// TabClose puts a close button on each closable tab. The header menu always
	// has Close, so tabs lose nothing without one. See SetTabClose.
	TabClose      bool
	OnEvent       func(DockEvent)
	WindowActions *DockWindowActions

}
```

DockWorkspace는 도킹 모델을 소유합니다. UI와 마찬가지로 UI goroutine에서 사용하세요. 실패한 작업은 원자성을 보장하며 OnEvent를 호출하지 않습니다.

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewWorkspace`을 실행하세요.
