---
title: "Menu de navigation"
description: "Un menu de navigation est une barre de liens à l’échelle du site, dont certains ouvrent une fenêtre contextuelle au contenu plus riche lors du survol ou de l’activation. Les utilisateurs du clavier passent d’un lien à l’autre et accèdent à la fenêtre contextuelle à l’aide des touches fléchées."
slug: "experimental/fluidui/reference/components/navigation-menu"
sourcePath: "experimental/fluidui/reference/components/navigation-menu.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/navigation-menu-dark.webp?theme=dark" alt="Une barre de menus comprenant Guides, Composants et Journal des modifications ; la fenêtre contextuelle Guides est ouverte en dessous et contient le titre Découvrir la boîte à outils ainsi que deux boutons fantômes, Installation et Première application" width="574" height="316">
<img src="/assets/fluidui/reference/navigation-menu-light.webp?theme=light" alt="Une barre de menus comprenant Guides, Composants et Journal des modifications ; la fenêtre contextuelle Guides est ouverte en dessous et contient le titre Découvrir la boîte à outils ainsi que deux boutons fantômes, Installation et Première application" width="574" height="316">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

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

NewNavigationMenu est une rangée de liens et de panneaux. Options.ID est remplacé par id. Utilisez Into pour accéder à son \*NavigationMenu.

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

#### Méthodes

```go
func (n *NavigationMenu) Root() *Widget
```


Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNavigationMenu` avec l’un des noms ci-dessus.
