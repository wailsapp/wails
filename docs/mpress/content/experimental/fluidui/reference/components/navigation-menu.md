---
title: "Navigation menu"
description: "A navigation menu is a bar of site-level links, where some open a popup of richer content when hovered or pressed. Keyboard users move between the links and into the popup with the arrow keys."
slug: "experimental/fluidui/reference/components/navigation-menu"
sourcePath: "experimental/fluidui/reference/components/navigation-menu.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/navigation-menu-dark.webp?theme=dark" alt="A menu bar with Guides, Components and Changelog; the Guides popup is open under it with a heading, Learn the toolkit, and two ghost buttons, Installation and First app" width="574" height="316">
<img src="/assets/fluidui/reference/navigation-menu-light.webp?theme=light" alt="A menu bar with Guides, Components and Changelog; the Guides popup is open under it with a heading, Learn the toolkit, and two ghost buttons, Installation and First app" width="574" height="316">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func navigationMenuExample() fluidui.Element {
	status := fluidui.NewText("menu-status", "Open a menu", fluidui.TextProps{})
	return fluidui.NewFlex("menu-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Height: fluidui.Px(300)},
		fluidui.NewNavigationMenu("site-menu", fluidui.NavigationMenuOptions{
			Items: []fluidui.NavigationItem{
				// An item with Content opens a popup when it is hovered or pressed.
				{ID: "guides", Label: "Guides", Content: []fluidui.Element{
					fluidui.NewTypography("guides-heading", "Learn the toolkit", fluidui.TypographyProps{Style: fluidui.Heading4}),
					fluidui.NewButton("install", "Installation", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { status.Widget.Text = "Installation" }}),
					fluidui.NewButton("tutorial", "First app", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { status.Widget.Text = "First app" }}),
				}},
				{ID: "components", Label: "Components", Content: []fluidui.Element{
					fluidui.NewInput("search", fluidui.InputProps{Placeholder: "Search components"})}},
				// An item with OnClick and no Content is a plain link.
				{ID: "changelog", Label: "Changelog", OnClick: func() { status.Widget.Text = "Changelog" }},
			},
		}),
		status)
}
```

## API

### NewNavigationMenu

```go
func NewNavigationMenu(id string, options NavigationMenuOptions) Element
```

NewNavigationMenu is a row of links and panels. Options.ID is replaced by id. Use Into to reach its \*NavigationMenu.

### NavigationMenuOptions

```go
type NavigationMenuOptions struct {
	ID, Parent   string
	Bounds       Rect
	Flex         *FlexStyle
	Items        []NavigationItem
	ContentWidth float64
}
```

### NavigationItem

```go
type NavigationItem struct {
	ID, Label string
	// Choice is copied to the trigger, for a host reading it from the Click event.
	Choice   string
	Disabled bool
	Content  []Element
	OnClick  func()
}
```

### UI.AddNavigationMenu

```go
func (ui *UI) AddNavigationMenu(options NavigationMenuOptions) (*NavigationMenu, error)
```

### NavigationMenu

```go
type NavigationMenu struct {
	// contains filtered or unexported fields
}
```

#### Methods

```go
func (n *NavigationMenu) Root() *Widget
```


To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNavigationMenu`, with any name above.
