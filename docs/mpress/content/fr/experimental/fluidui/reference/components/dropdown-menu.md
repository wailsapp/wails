---
title: "Menu déroulant"
description: "Un menu déroulant est un bouton qui ouvre une liste d’actions. Les éléments peuvent comporter des raccourcis, des séparateurs, des coches et des sous-menus, et le menu s’utilise au clavier comme un menu natif."
slug: "experimental/fluidui/reference/components/dropdown-menu"
sourcePath: "experimental/fluidui/reference/components/dropdown-menu.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/dropdown-menu-dark.webp?theme=dark" alt="Un menu ouvert sous un bouton Mon compte, contenant Profil avec un raccourci, Facturation, un séparateur, Vue compacte cochée et Aide avec une flèche de sous-menu" width="281" height="316">
<img src="/assets/fluidui/reference/dropdown-menu-light.webp?theme=light" alt="Un menu ouvert sous un bouton Mon compte, contenant Profil avec un raccourci, Facturation, un séparateur, Vue compacte cochée et Aide avec une flèche de sous-menu" width="281" height="316">
</figure>

## Exemple

Voici le code qui a produit l’illustration ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func dropdownMenuExample() fluidui.Element {
	status := fluidui.NewText("Choose an action", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewDropdownMenu("My account", fluidui.DropdownMenuProps{
			Variant: fluidui.Outline,
			Options: []fluidui.SelectOption{
				{Value: "profile", Label: "Profile", Shortcut: "Ctrl+P"},
				{Value: "billing", Label: "Billing"},
				{Value: "sep", Kind: fluidui.MenuSeparator},
				{Value: "compact", Label: "Compact view", Kind: fluidui.MenuCheckbox, Checked: true},
				{Value: "help", Label: "Help", Children: []fluidui.SelectOption{
					{Value: "docs", Label: "Documentation"}, {Value: "support", Label: "Contact support"}}},
			},
			OnAction: func(value string) { status.Widget.Text = "Chose " + value },
		}).ID("account"),
		status)
}
```

## API

### NewDropdownMenu

```go
func NewDropdownMenu(text string, props DropdownMenuProps) Element
```

### DropdownMenuProps

```go
type DropdownMenuProps struct {
	Options  []SelectOption
	Variant  Variant
	Disabled bool
	// PopupAnimation overrides the entrance of this menu.
	PopupAnimation PopupAnimation
	OnAction       func(string)
	OnChange       func(MenuChange)
}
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

SelectOption sépare la valeur transmise à Go de son libellé affiché.

### MenuItemKind

```go
type MenuItemKind string
```

```go
const (
	MenuItem MenuItemKind = ""
	// MenuCheckbox toggles without dismissing the menu. Call UI.CloseSelect in
	// an event callback to dismiss it explicitly.
	MenuCheckbox  MenuItemKind = "checkbox"
	MenuRadio     MenuItemKind = "radio"
	MenuSeparator MenuItemKind = "separator"
	MenuLabel     MenuItemKind = "label"
)
```

### MenuChange

```go
type MenuChange struct {
	Value, Group string
	Checked      bool
}
```

MenuChange identifie un élément de menu déroulant cochable dont l’état a changé.

### UI.OpenMenu

```go
func (ui *UI) OpenMenu(id string) error
```

OpenMenu ouvre un menu déroulant. Les éléments partagent avec Select la gestion du clavier, de la molette et des collisions ; les éléments d’action émettent Click avec leur chaîne de valeur.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDropdownMenu` avec l’un des noms ci-dessus.
