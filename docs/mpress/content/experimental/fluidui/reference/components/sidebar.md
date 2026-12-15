---
title: "Sidebar"
description: "A sidebar is the main navigation of an application: a list of destinations with an optional header and footer. It collapses to icons, and on a narrow window it moves into a sheet."
slug: "experimental/fluidui/reference/components/sidebar"
sourcePath: "experimental/fluidui/reference/components/sidebar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/sidebar-dark.webp?theme=dark" alt="A tall sidebar headed Acme listing Inbox, Projects, Calendar and Settings with Inbox active and a footer reading Signed in as Alex, beside a line of text saying to pick a destination" width="587" height="475">
<img src="/assets/fluidui/reference/sidebar-light.webp?theme=light" alt="A tall sidebar headed Acme listing Inbox, Projects, Calendar and Settings with Inbox active and a footer reading Signed in as Alex, beside a line of text saying to pick a destination" width="587" height="475">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func sidebarExample() fluidui.Element {
	status := fluidui.NewText("sidebar-status", "Pick a destination", fluidui.TextProps{})
	return fluidui.NewFlex("sidebar-example", fluidui.FlexStyle{Gap: 16},
		fluidui.NewSidebar("app-sidebar", fluidui.SidebarOptions{
			Flex: &fluidui.FlexStyle{Height: fluidui.Px(300)},
			Header: []fluidui.Element{fluidui.NewFlex("sidebar-head", fluidui.FlexStyle{Padding: fluidui.AllEdges(12)},
				fluidui.NewTypography("sidebar-title", "Acme", fluidui.TypographyProps{Style: fluidui.Heading4}))},
			Items: []fluidui.SidebarItem{
				{Value: "inbox", Text: "Inbox"},
				{Value: "projects", Text: "Projects"},
				{Value: "calendar", Text: "Calendar"},
				{Value: "settings", Text: "Settings"},
			},
			Footer: []fluidui.Element{fluidui.NewFlex("sidebar-foot", fluidui.FlexStyle{Padding: fluidui.AllEdges(12)},
				fluidui.NewText("sidebar-user", "Signed in as Alex", fluidui.TextProps{Size: 12}))},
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
func NewSidebar(id string, options SidebarOptions) Element
```

NewSidebar is collapsible navigation that becomes a sheet on narrow windows. Options.ID is replaced by id. Use Into to reach its \*Sidebar.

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

SidebarOptions composes one navigation tree with optional header/footer slots. On narrow viewports the same retained tree moves into a modal Sheet; input values and selected destinations survive the move. Width defaults to 256, CollapsedWidth to 56, and Breakpoint to 768 logical pixels.

### SidebarItem

```go
type SidebarItem struct {
	Value, Text, Icon string
	Disabled          bool
}
```

SidebarItem is a navigation destination. Icon is an optional short glyph label used while collapsed; otherwise the first letter of Text is used.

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

#### Methods

```go
func (s *Sidebar) Open() error
```

Open expands the desktop rail; on mobile it opens the modal sheet and moves focus into its existing controls.

```go
func (s *Sidebar) Root() *Widget
```

```go
func (s *Sidebar) SetActive(value string) error
```

SetActive changes selection without invoking the navigation action callback.

```go
func (s *Sidebar) SetCollapsed(collapsed bool) error
```

```go
func (s *Sidebar) State() SidebarState
```

```go
func (s *Sidebar) Toggle() error
```

Toggle collapses the desktop rail or opens/closes its mobile sheet.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSidebar`, with any name above.
