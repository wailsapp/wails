---
title: "Zone de texte"
description: "Une zone de texte est un champ de saisie multiligne. Elle défile lorsque le texte dépasse sa taille et peut permettre à l’utilisateur de faire glisser son coin pour la redimensionner."
slug: "experimental/fluidui/reference/components/textarea"
sourcePath: "experimental/fluidui/reference/components/textarea.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/textarea-dark.webp?theme=dark" alt="Une zone de texte intitulée Message, avec un texte indicatif et une poignée de redimensionnement dans un coin, suivie d’une ligne indiquant 0 caractères" width="588" height="274">
<img src="/assets/fluidui/reference/textarea-light.webp?theme=light" alt="Une zone de texte intitulée Message, avec un texte indicatif et une poignée de redimensionnement dans un coin, suivie d’une ligne indiquant 0 caractères" width="588" height="274">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func textareaExample() fluidui.Element {
	count := fluidui.NewText("0 characters", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(380)},
		fluidui.NewLabel("Message").For("message"),
		fluidui.NewTextarea(fluidui.TextareaProps{
			Placeholder: "Tell us what you think",
			Resizable:   true,
			OnChange: func(text string) {
				count.Widget.Text = fmt.Sprintf("%d characters", len([]rune(text)))
			},
		}).ID("message").WithHeight(fluidui.Px(110)),
		count)
}
```

## API

### NewTextarea

```go
func NewTextarea(props TextareaProps) Element
```

### TextareaProps

```go
type TextareaProps = InputProps
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTextarea` avec l’un des noms ci-dessus.
