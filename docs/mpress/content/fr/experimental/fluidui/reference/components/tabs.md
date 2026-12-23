---
title: "Onglets"
description: "Les onglets affichent un seul panneau de contenu associé à la fois, choisi dans une rangée de libellés. Les touches fléchées permettent de passer d’un onglet à l’autre. Un onglet peut être désactivé ou comporter une icône."
slug: "experimental/fluidui/reference/components/tabs"
sourcePath: "experimental/fluidui/reference/components/tabs.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tabs-dark.webp?theme=dark" alt="Une rangée de trois onglets, Compte, Mot de passe et Facturation grisé, avec l’onglet Compte sélectionné et, en dessous, sa carte contenant un champ de nom d’affichage" width="828" height="308">
<img src="/assets/fluidui/reference/tabs-light.webp?theme=light" alt="Une rangée de trois onglets, Compte, Mot de passe et Facturation grisé, avec l’onglet Compte sélectionné et, en dessous, sa carte contenant un champ de nom d’affichage" width="828" height="308">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func tabsExample() fluidui.Element {
	return fluidui.NewTabs(fluidui.TabsProps{
		Value: "account",
		Items: []fluidui.TabItem{
			{Value: "account", Text: "Account", Children: []fluidui.Element{
				fluidui.NewCard(fluidui.CardProps{Title: "Account", Description: "Change how you appear to others."},
					fluidui.NewInput(fluidui.InputProps{Placeholder: "Display name"}))}},
			{Value: "password", Text: "Password", Children: []fluidui.Element{
				fluidui.NewText("Change your password here.", fluidui.TextProps{})}},
			{Value: "billing", Text: "Billing", Disabled: true},
		},
	})
}
```

## API

### NewTabs

```go
func NewTabs(props TabsProps) Element
```

NewTabs conserve tous les panneaux afin que les modifications persistent lors du changement d’onglet. Si Value est vide, le premier onglet activé est sélectionné. Les panneaux masqués sont exclus de la mise en page et des tests de pointage.

### TabsProps

```go
type TabsProps struct {
	Items          []TabItem
	Value          string
	Variant        Variant
	OnChange       func(string)
	Orientation    TabsOrientation
	ActivationMode TabsActivationMode
	// Toolbar sits in the tab strip after the tabs, as an IDE's tool windows have
	// theirs: buttons for what the tabs show.
	Toolbar []Element
}
```

### TabItem

```go
type TabItem struct {
	Value, Text string
	Disabled    bool
	// Icons place Lucide icons beside the tab label.
	Icons    IconSlots
	Children []Element
}
```

### TabsOrientation

```go
type TabsOrientation string
```

```go
const (
	TabsHorizontal TabsOrientation = "horizontal"
	TabsVertical   TabsOrientation = "vertical"
)
```

### TabsActivationMode

```go
type TabsActivationMode string
```

```go
const (
	TabsAutomatic TabsActivationMode = "automatic"
	TabsManual    TabsActivationMode = "manual"
)
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTabs` avec l’un des noms ci-dessus.
