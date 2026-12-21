---
title: "Champ de saisie"
description: "Un champ de saisie est un champ de texte sur une seule ligne. Il signale chaque modification, peut afficher un texte indicatif et peut être marqué comme non valide."
slug: "experimental/fluidui/reference/components/input"
sourcePath: "experimental/fluidui/reference/components/input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-dark.webp?theme=dark" alt="Un champ de saisie de texte intitulé Votre nom, avec le texte indicatif Ada Lovelace, une ligne de salutation en dessous et un champ de saisie intitulé E-mail contenant ada@example, encadré en rouge pour indiquer qu’il n’est pas valide" width="503" height="268">
<img src="/assets/fluidui/reference/input-light.webp?theme=light" alt="Un champ de saisie de texte intitulé Votre nom, avec le texte indicatif Ada Lovelace, une ligne de salutation en dessous et un champ de saisie intitulé E-mail contenant ada@example, encadré en rouge pour indiquer qu’il n’est pas valide" width="503" height="268">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func inputExample() fluidui.Element {
	greeting := fluidui.NewText("Hello, stranger!", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(320)},
		fluidui.NewLabel("Your name").For("name"),
		fluidui.NewInput(fluidui.InputProps{
			Placeholder: "Ada Lovelace",
			OnChange: func(name string) {
				if name == "" {
					name = "stranger"
				}
				greeting.Widget.Text = "Hello, " + name + "!"
			},
		}).ID("name"),
		greeting,
		fluidui.NewLabel("Email").For("email"),
		// Invalid marks the value as wrong with a red outline.
		fluidui.NewInput(fluidui.InputProps{Value: "ada@example", Invalid: true}).ID("email"))
}
```

## API

### NewInput

```go
func NewInput(props InputProps) Element
```

### InputProps

```go
type InputProps struct {
	Value, Placeholder string
	Disabled, Invalid  bool
	// Resizable adds a drag grip so users can change a Textarea's height.
	// Textareas are fixed-size by default; Inputs ignore it.
	Resizable bool
	// LineNumbers adds a gutter to a Textarea. Wrapped continuations share the
	// source line's number; Inputs ignore this option.
	LineNumbers        bool
	OnChange, OnCommit func(string)
}
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInput` avec l’un des noms ci-dessus.
