---
title: "Navigationsmenü"
description: "Ein Navigationsmenü ist eine Leiste mit Links auf Website-Ebene, von denen einige beim Daraufzeigen oder Betätigen ein Pop-up mit umfangreicheren Inhalten öffnen. Tastaturnutzer wechseln mit den Pfeiltasten zwischen den Links und in das Pop-up."
slug: "experimental/fluidui/reference/components/navigation-menu"
sourcePath: "experimental/fluidui/reference/components/navigation-menu.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/navigation-menu-dark.webp?theme=dark" alt="Eine Menüleiste mit Anleitungen, Komponenten und Änderungsprotokoll; darunter ist das Pop-up „Anleitungen“ mit der Überschrift „Toolkit kennenlernen“ und zwei dezenten Schaltflächen geöffnet: „Installation“ und „Erste App“" width="574" height="316">
<img src="/assets/fluidui/reference/navigation-menu-light.webp?theme=light" alt="Eine Menüleiste mit Anleitungen, Komponenten und Änderungsprotokoll; darunter ist das Pop-up „Anleitungen“ mit der Überschrift „Toolkit kennenlernen“ und zwei dezenten Schaltflächen geöffnet: „Installation“ und „Erste App“" width="574" height="316">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das du überall dort einsetzen kannst, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func navigationMenuExample() fluidui.Element {
	status := fluidui.NewText("Open a menu", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Height: fluidui.Px(300)},
		fluidui.NewNavigationMenu(fluidui.NavigationMenuOptions{
			Items: []fluidui.NavigationItem{
				// An item with Content opens a popup when it is hovered or pressed.
				{ID: "guides", Label: "Guides", Content: []fluidui.Element{
					fluidui.NewTypography("Learn the toolkit", fluidui.TypographyProps{Style: fluidui.Heading4}),
					fluidui.NewButton("Installation", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { status.Widget.Text = "Installation" }}),
					fluidui.NewButton("First app", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { status.Widget.Text = "First app" }}),
				}},
				{ID: "components", Label: "Components", Content: []fluidui.Element{
					fluidui.NewInput(fluidui.InputProps{Placeholder: "Search components"})}},
				// An item with OnClick and no Content is a plain link.
				{ID: "changelog", Label: "Changelog", OnClick: func() { status.Widget.Text = "Changelog" }},
			},
		}).ID("site-menu"),
		status)
}
```

## API

### NewNavigationMenu

```go
func NewNavigationMenu(options NavigationMenuOptions) Element
```

NewNavigationMenu ist eine Zeile aus Links und Bereichen. Options.ID wird durch id ersetzt. Verwende Into, um auf das zugehörige \*NavigationMenu zuzugreifen.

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

#### Methoden

```go
func (n *NavigationMenu) Root() *Widget
```


Um diese API in einem Terminal zu lesen, führe `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNavigationMenu` mit einem beliebigen der oben genannten Namen aus.
