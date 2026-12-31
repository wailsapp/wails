---
title: "Groupe de saisie"
description: "Un groupe de saisie réunit un champ de saisie avec du texte et des boutons à ses extrémités, comme un préfixe d’URL ou un bouton d’envoi, afin qu’ils apparaissent comme un seul contrôle."
slug: "experimental/fluidui/reference/components/input-group"
sourcePath: "experimental/fluidui/reference/components/input-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-group-dark.webp?theme=dark" alt="Un contrôle unique regroupant le texte https:// à gauche, un champ de saisie avec le texte indicatif example.com et un bouton Go à droite, au-dessus de la ligne Saisissez une adresse" width="588" height="147">
<img src="/assets/fluidui/reference/input-group-light.webp?theme=light" alt="Un contrôle unique regroupant le texte https:// à gauche, un champ de saisie avec le texte indicatif example.com et un bouton Go à droite, au-dessus de la ligne Saisissez une adresse" width="588" height="147">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func inputGroupExample() fluidui.Element {
	status := fluidui.NewText("Type an address", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(380)},
		fluidui.NewInputGroup(
			fluidui.NewInputGroupAddon(fluidui.InputGroupAddonOptions{},
				fluidui.NewInputGroupText("https://")),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "example.com"}),
			fluidui.NewInputGroupAddon(fluidui.InputGroupAddonOptions{Align: fluidui.InputGroupInlineEnd},
				fluidui.NewInputGroupButton("Go", fluidui.InputGroupButtonProps{ButtonProps: fluidui.ButtonProps{
					Variant: fluidui.Secondary,
					OnClick: func() { status.Widget.Text = "Address submitted" },
				}}))),
		status)
}
```

## API

### NewInputGroup

```go
func NewInputGroup(children ...Element) Element
```

### NewInputGroupAddon

```go
func NewInputGroupAddon(options InputGroupAddonOptions, children ...Element) Element
```

### InputGroupAddonOptions

```go
type InputGroupAddonOptions struct{ Align InputGroupAlign }
```

### NewInputGroupText

```go
func NewInputGroupText(text string) Element
```

### NewInputGroupButton

```go
func NewInputGroupButton(text string, props InputGroupButtonProps) Element
```

### InputGroupButtonProps

```go
type InputGroupButtonProps struct {
	ButtonProps
	Size InputGroupButtonSize
}
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInputGroup` avec l’un des noms ci-dessus.
