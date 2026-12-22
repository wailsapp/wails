---
title: "Sélecteur natif"
description: "Un sélecteur natif est une liste déroulante qui accepte une simple liste d’options et se comporte comme un sélecteur propre à la plateforme. Il s’agit d’un menu rendu par le GPU avec le reste de la fenêtre, et non par le système d’exploitation."
slug: "experimental/fluidui/reference/components/native-select"
sourcePath: "experimental/fluidui/reference/components/native-select.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/native-select-dark.webp?theme=dark" alt="Une liste déroulante avec le texte indicatif Choisissez une langue et un chevron, au-dessus de la ligne Sélectionnez une langue" width="420" height="147">
<img src="/assets/fluidui/reference/native-select-light.webp?theme=light" alt="Une liste déroulante avec le texte indicatif Choisissez une langue et un chevron, au-dessus de la ligne Sélectionnez une langue" width="420" height="147">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func nativeSelectExample() fluidui.Element {
	status := fluidui.NewText("Pick a language", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(260)},
		fluidui.NewNativeSelect(fluidui.NativeSelectProps{
			Placeholder: "Choose a language",
			Options: []fluidui.SelectOption{
				{Value: "go", Label: "Go"},
				{Value: "rust", Label: "Rust"},
				{Value: "ts", Label: "TypeScript"},
			},
			OnChange: func(language string) { status.Widget.Text = "Selected: " + language },
		}),
		status)
}
```

## API

### NewNativeSelect

```go
func NewNativeSelect(props NativeSelectProps) Element
```

### NativeSelectProps

```go
type NativeSelectProps struct {
	Options            []SelectOption
	Value, Placeholder string
	Disabled, Invalid  bool
	OnChange           func(string)
}
```

NativeSelectProps fournit la sémantique d’un sélecteur conforme au style de la plateforme au moyen du menu GPU natif. Il ne s’agit ni d’une fenêtre contextuelle appartenant au système d’exploitation ni d’un élément select HTML.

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

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNativeSelect` avec l’un des noms ci-dessus.
