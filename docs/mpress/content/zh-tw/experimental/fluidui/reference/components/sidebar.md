---
title: "側邊欄"
description: "側邊欄是應用程式的主要導覽區：由目的地清單組成，並可選擇加入頁首與頁尾。它可以收合為圖示；視窗較窄時，則會移入面板中。"
slug: "experimental/fluidui/reference/components/sidebar"
sourcePath: "experimental/fluidui/reference/components/sidebar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/sidebar-dark.webp?theme=dark" alt="一個標題為 Acme 的高側邊欄，列出「收件匣」、「專案」、「行事曆」和「設定」，其中「收件匣」處於作用中狀態，頁尾顯示「已以 Alex 身分登入」；旁邊有一行文字，提示選擇目的地" width="587" height="475">
<img src="/assets/fluidui/reference/sidebar-light.webp?theme=light" alt="一個標題為 Acme 的高側邊欄，列出「收件匣」、「專案」、「行事曆」和「設定」，其中「收件匣」處於作用中狀態，頁尾顯示「已以 Alex 身分登入」；旁邊有一行文字，提示選擇目的地" width="587" height="475">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，你可以將其放在視窗樹接受此類項目的任何位置。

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

NewSidebar 是可收合的導覽元件，在窄視窗中會變成面板。Options.ID 會由 id 取代。使用 Into 存取其\*Sidebar。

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

SidebarOptions 會組合一棵導覽樹，並提供選用的頁首／頁尾插槽。在窄檢視區中，同一棵保留的樹會移入模態 Sheet；輸入值與所選目的地在移動後仍會保留。Width 預設為256、CollapsedWidth 預設為56，Breakpoint 預設為768邏輯像素。

### SidebarItem

```go
type SidebarItem struct {
	Value, Text, Icon string
	Disabled          bool
}
```

SidebarItem 是導覽目的地。Icon 是選用的簡短字符標籤，在收合時使用；若未指定，則使用 Text 的第一個字母。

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

#### 方法

```go
func (s *Sidebar) Open() error
```

Open 會展開桌面導覽列；在行動裝置上，它會開啟模態面板，並將焦點移入其中現有的控制項。

```go
func (s *Sidebar) Root() *Widget
```

```go
func (s *Sidebar) SetActive(value string) error
```

SetActive 會變更選取項目，但不會叫用導覽動作回呼函式。

```go
func (s *Sidebar) SetCollapsed(collapsed bool) error
```

```go
func (s *Sidebar) State() SidebarState
```

```go
func (s *Sidebar) Toggle() error
```

Toggle 會收合桌面導覽列，或開啟／關閉其行動版面板。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSidebar`。
