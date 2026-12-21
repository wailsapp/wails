---
title: "사이드바"
description: "사이드바는 애플리케이션의 기본 탐색 영역으로, 선택적 머리글 및 바닥글과 함께 이동할 위치를 나열합니다. 아이콘 형태로 축소할 수 있으며, 창이 좁으면 시트로 이동합니다."
slug: "experimental/fluidui/reference/components/sidebar"
sourcePath: "experimental/fluidui/reference/components/sidebar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/sidebar-dark.webp?theme=dark" alt="Acme라는 머리글 아래에 받은 편지함, 프로젝트, 캘린더, 설정이 나열되고 받은 편지함이 활성화되어 있으며, 바닥글에 &#39;Alex로 로그인됨&#39;이라고 표시된 세로로 긴 사이드바와 그 옆에 이동할 위치를 선택하라는 텍스트 줄" width="587" height="475">
<img src="/assets/fluidui/reference/sidebar-light.webp?theme=light" alt="Acme라는 머리글 아래에 받은 편지함, 프로젝트, 캘린더, 설정이 나열되고 받은 편지함이 활성화되어 있으며, 바닥글에 &#39;Alex로 로그인됨&#39;이라고 표시된 세로로 긴 사이드바와 그 옆에 이동할 위치를 선택하라는 텍스트 줄" width="587" height="475">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 어느 위치에나 배치할 수 있습니다.

```go
func sidebarExample() fluidui.Element {
	status := fluidui.NewText("Pick a destination", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 16},
		fluidui.NewSidebar(fluidui.SidebarOptions{
			Flex: &fluidui.FlexStyle{Height: fluidui.Px(300)},
			Header: []fluidui.Element{fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.AllEdges(12)},
				fluidui.NewTypography("Acme", fluidui.TypographyProps{Style: fluidui.Heading4}))},
			Items: []fluidui.SidebarItem{
				{Value: "inbox", Text: "Inbox"},
				{Value: "projects", Text: "Projects"},
				{Value: "calendar", Text: "Calendar"},
				{Value: "settings", Text: "Settings"},
			},
			Footer: []fluidui.Element{fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.AllEdges(12)},
				fluidui.NewText("Signed in as Alex", fluidui.TextProps{Size: 12}))},
			Active: "inbox",
			// Below this window width the sidebar collapses; the default is 768.
			Breakpoint: 320,
			OnNavigate: func(value string) { status.Widget.Text = "Go to " + value },
		}),
		status)
}
```

## API

### NewSidebar

```go
func NewSidebar(options SidebarOptions) Element
```

NewSidebar는 축소할 수 있는 탐색 영역으로, 창이 좁으면 시트가 됩니다. Options.ID는 id로 대체됩니다. Into를 사용하여 내부의 \*Sidebar에 접근하세요.

### SidebarOptions

```go
type SidebarOptions struct {
	ID, Parent                        string
	Bounds                            Rect
	Flex                              *FlexStyle
	Items                             []SidebarItem
	Header, Footer                    []Element
	Active                            string
	Collapsed                         bool
	Width, CollapsedWidth, Breakpoint float64
	OnChange                          func(SidebarState)
	OnNavigate                        func(string)
}
```

SidebarOptions는 선택적 머리글/바닥글 슬롯과 하나의 탐색 트리를 구성합니다. 뷰포트가 좁아지면 유지된 동일한 트리가 모달 Sheet로 이동하며, 입력값과 선택한 이동 위치는 이동 후에도 유지됩니다. Width의 기본값은 256, CollapsedWidth의 기본값은 56, Breakpoint의 기본값은 768 논리 픽셀입니다.

### SidebarItem

```go
type SidebarItem struct {
	Value, Text, Icon string
	Disabled          bool
}
```

SidebarItem은 탐색 대상입니다. Icon은 축소 상태에서 사용하는 선택적 짧은 글리프 레이블이며, 지정하지 않으면 Text의 첫 글자를 사용합니다.

### SidebarState

```go
type SidebarState struct {
	Active                  string
	Collapsed, Mobile, Open bool
}
```

### UI.AddSidebar

```go
func (ui *UI) AddSidebar(options SidebarOptions) (*Sidebar, error)
```

### Sidebar

```go
type Sidebar struct {
	// contains filtered or unexported fields
}
```

#### 메서드

```go
func (s *Sidebar) Open() error
```

Open은 데스크톱 레일을 펼칩니다. 모바일에서는 모달 시트를 열고 기존 컨트롤로 포커스를 이동합니다.

```go
func (s *Sidebar) Root() *Widget
```

```go
func (s *Sidebar) SetActive(value string) error
```

SetActive는 탐색 작업 콜백을 호출하지 않고 선택 항목을 변경합니다.

```go
func (s *Sidebar) SetCollapsed(collapsed bool) error
```

```go
func (s *Sidebar) State() SidebarState
```

```go
func (s *Sidebar) Toggle() error
```

Toggle은 데스크톱 레일을 축소하거나 모바일 시트를 열고 닫습니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSidebar`을 실행하세요.
