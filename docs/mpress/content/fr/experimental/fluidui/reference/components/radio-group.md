---
title: "Groupe de boutons radio"
description: "Un groupe de boutons radio propose plusieurs options, dont une seule est sélectionnée. Les touches fléchées permettent de passer de l’une à l’autre, et chaque option peut être désactivée individuellement."
slug: "experimental/fluidui/reference/components/radio-group"
sourcePath: "experimental/fluidui/reference/components/radio-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/radio-group-dark.webp?theme=dark" alt="Quatre options radio, Starter (sélectionnée), Pro, Team et Enterprise estompée, au-dessus de la ligne Forfait : Starter" width="178" height="262">
<img src="/assets/fluidui/reference/radio-group-light.webp?theme=light" alt="Quatre options radio, Starter (sélectionnée), Pro, Team et Enterprise estompée, au-dessus de la ligne Forfait : Starter" width="178" height="262">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func radioGroupExample() fluidui.Element {
	status := fluidui.NewText("Plan: Starter", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewRadioGroup(fluidui.RadioGroupProps{
			Value: "starter",
			Options: []fluidui.Choice{
				{Value: "starter", Text: "Starter"},
				{Value: "pro", Text: "Pro"},
				{Value: "team", Text: "Team"},
				{Value: "enterprise", Text: "Enterprise", Disabled: true},
			},
			OnChange: func(plan string) { status.Widget.Text = "Plan: " + plan },
		}).ID("plan"),
		status)
}
```

## API

### NewRadioGroup

```go
func NewRadioGroup(props RadioGroupProps) Element
```

NewRadioGroup associe à chaque option un bouton radio et un libellé lisible. L’état du groupe et la navigation au clavier reposent sur le modèle d’interaction existant des boutons radio.

### RadioGroupProps

```go
type RadioGroupProps struct {
	Options  []Choice
	Value    string
	Disabled bool
	OnChange func(string)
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

Choice décrit une valeur dans un groupe de sélection conservé.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewRadioGroup` avec l’un des noms ci-dessus.
