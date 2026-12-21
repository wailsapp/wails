---
title: "Barre de menus"
description: "Une barre de menus est la rangée de menus située en haut d’une application : Fichier, Édition, Affichage. Chacun ouvre un menu d’actions. Dès que l’un d’eux est ouvert, les autres s’ouvrent lorsque le pointeur ou les touches fléchées les survolent."
slug: "experimental/fluidui/reference/components/menubar"
sourcePath: "experimental/fluidui/reference/components/menubar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/menubar-dark.webp?theme=dark" alt="Une ligne indiquant « Dernière action : aucune » au-dessus d’une barre de menus comprenant Fichier, Édition et Affichage, avec le menu Fichier ouvert en dessous et présentant Nouvelle fenêtre, Ouvrir, un séparateur et Quitter, chaque élément étant associé à un raccourci" width="645" height="320">
<img src="/assets/fluidui/reference/menubar-light.webp?theme=light" alt="Une ligne indiquant « Dernière action : aucune » au-dessus d’une barre de menus comprenant Fichier, Édition et Affichage, avec le menu Fichier ouvert en dessous et présentant Nouvelle fenêtre, Ouvrir, un séparateur et Quitter, chaque élément étant associé à un raccourci" width="645" height="320">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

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

NewMenubar est une barre de menus d’application. id remplace Options.ID. Utilisez Into pour accéder à son \*Menubar.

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

#### Méthodes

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

SelectOption dissocie la valeur transmise à Go du libellé affiché.

### UI.AddMenubar

```go
func (ui *UI) AddMenubar(options MenubarOptions) (*Menubar, error)
```

### UI.OpenMenu

```go
func (ui *UI) OpenMenu(id string) error
```

OpenMenu ouvre un menu déroulant. Les éléments partagent avec Select la gestion du clavier, de la molette et des collisions ; les éléments d’action émettent Click avec leur chaîne de valeur.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMenubar` avec l’un des noms ci-dessus.
