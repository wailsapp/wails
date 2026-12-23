---
title: "Liste de sélection"
description: "Une liste de sélection affiche l’option choisie dans un bouton et présente les options dans une fenêtre contextuelle. Elle prend en charge les groupes, les icônes et la recherche au clavier."
slug: "experimental/fluidui/reference/components/select"
sourcePath: "experimental/fluidui/reference/components/select.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/select-dark.webp?theme=dark" alt="Une liste de sélection affichant Banane, avec sa fenêtre contextuelle ouverte en dessous et contenant Pomme, Banane (cochée), Cerise et Raisin" width="436" height="312">
<img src="/assets/fluidui/reference/select-light.webp?theme=light" alt="Une liste de sélection affichant Banane, avec sa fenêtre contextuelle ouverte en dessous et contenant Pomme, Banane (cochée), Cerise et Raisin" width="436" height="312">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func selectExample() fluidui.Element {
	status := fluidui.NewText("Pick a fruit", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(260)},
		fluidui.NewSelect(fluidui.SelectProps{
			Placeholder: "Select a fruit",
			Value:       "banana",
			Options: []fluidui.SelectOption{
				{Value: "apple", Label: "Apple"},
				{Value: "banana", Label: "Banana"},
				{Value: "cherry", Label: "Cherry"},
				{Value: "grape", Label: "Grape"},
			},
			OnChange: func(fruit string) { status.Widget.Text = "You picked " + fruit },
		}).ID("fruit"),
		status)
}
```

## API

### NewSelect

```go
func NewSelect(props SelectProps) Element
```

### SelectProps

```go
type SelectProps struct {
	Value, Placeholder string
	Options            []SelectOption
	Disabled, Invalid  bool
	// PopupAnimation overrides the entrance of this select's menu.
	PopupAnimation PopupAnimation
	OnChange       func(string)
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

SelectOption dissocie la valeur transmise à Go du libellé affiché.

### UI.OpenSelect

```go
func (ui *UI) OpenSelect(id string) error
```

OpenSelect ouvre la liste d’une liste de sélection activée. PopupBounds permet de remplacer son positionnement par défaut sous le déclencheur ; les options sont affichées dans des lignes de 32 px.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSelect` en indiquant l’un des noms ci-dessus.
