---
title: "Groupe de boutons bascule"
description: "Un groupe de boutons bascule est une rangée de boutons associés. Par défaut, un seul peut être activé à la fois, comme avec des boutons radio ; avec Multiple, un nombre quelconque peut l’être."
slug: "experimental/fluidui/reference/components/toggle-group"
sourcePath: "experimental/fluidui/reference/components/toggle-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toggle-group-dark.webp?theme=dark" alt="Une rangée groupée de trois boutons bascule avec contour et icônes, Gauche (enfoncé et teinté), Centre et Droite, au-dessus de la ligne Alignement : gauche, puis une seconde rangée comprenant Gras, Italique et Souligné, avec Gras et Italique enfoncés" width="439" height="217">
<img src="/assets/fluidui/reference/toggle-group-light.webp?theme=light" alt="Une rangée groupée de trois boutons bascule avec contour et icônes, Gauche (enfoncé et teinté), Centre et Droite, au-dessus de la ligne Alignement : gauche, puis une seconde rangée comprenant Gras, Italique et Souligné, avec Gras et Italique enfoncés" width="439" height="217">
</figure>

## Exemple

Voici le code qui a produit l’illustration ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func toggleGroupExample() fluidui.Element {
	status := fluidui.NewText("Alignment: left", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, AlignItems: fluidui.AlignStart},
		// A single-choice group behaves like a set of radio buttons.
		fluidui.NewToggleGroup(fluidui.ToggleGroupProps{
			Variant: fluidui.Outline,
			Values:  []string{"left"},
			Options: []fluidui.Choice{
				{Value: "left", Text: "Left", Icons: fluidui.IconSlots{Leading: lucide.TextAlignStart}},
				{Value: "center", Text: "Centre", Icons: fluidui.IconSlots{Leading: lucide.TextAlignCenter}},
				{Value: "right", Text: "Right", Icons: fluidui.IconSlots{Leading: lucide.TextAlignEnd}},
			},
			OnChange: func(values []string) {
				if len(values) > 0 {
					status.Widget.Text = "Alignment: " + values[0]
				}
			},
		}),
		status,
		// Multiple lets several be on at once.
		fluidui.NewToggleGroup(fluidui.ToggleGroupProps{
			Variant:  fluidui.Outline,
			Multiple: true,
			Values:   []string{"bold", "italic"},
			Options: []fluidui.Choice{
				{Value: "bold", Text: "Bold"},
				{Value: "italic", Text: "Italic"},
				{Value: "underline", Text: "Underline"},
			},
		}))
}
```

## API

### NewToggleGroup

```go
func NewToggleGroup(props ToggleGroupProps) Element
```

### ToggleGroupProps

```go
type ToggleGroupProps struct {
	Options            []Choice
	Values             []string
	Multiple, Disabled bool
	Variant            Variant
	// Spaced separates the segments with a gap, each fully rounded. By default
	// segments are attached and only the outer ends of the group are rounded.
	Spaced   bool
	OnChange func([]string)
}
```

### Choice

```go
type Choice struct {
	Value, Text string
	Disabled    bool
	// Icons place Lucide icons beside the label where the component draws them
	// (toggle groups); other components ignore it.
	Icons IconSlots
}
```

Choice décrit une valeur dans un groupe de sélection conservant son état.

### Variant

```go
type Variant string
```

Variant sélectionne l’apparence d’un contrôle. Sa valeur zéro équivaut à Default.

```go
const (
	Default     Variant = "default"
	Secondary   Variant = "secondary"
	Outline     Variant = "outline"
	Destructive Variant = "destructive"
	Ghost       Variant = "ghost"
	Link        Variant = "link"
	// Line is the underlined style of tabs.
	Line Variant = "line"
)
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToggleGroup` avec l’un des noms ci-dessus.
