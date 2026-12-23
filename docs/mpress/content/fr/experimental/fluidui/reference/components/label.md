---
title: "Libellé"
description: "Un libellé est le nom visible d’un contrôle. L’associer au contrôle avec For permet de placer le focus sur celui-ci en cliquant sur le libellé et lui attribue son nom accessible."
slug: "experimental/fluidui/reference/components/label"
sourcePath: "experimental/fluidui/reference/components/label.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/label-dark.webp?theme=dark" alt="Le libellé Adresse e-mail au-dessus d’un champ de texte vide contenant le texte indicatif name@example.com" width="475" height="134">
<img src="/assets/fluidui/reference/label-light.webp?theme=light" alt="Le libellé Adresse e-mail au-dessus d’un champ de texte vide contenant le texte indicatif name@example.com" width="475" height="134">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func labelExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(300)},
		// For links the label to its control: clicking the label focuses it.
		fluidui.NewLabel("Email address").For("email"),
		fluidui.NewInput(fluidui.InputProps{Placeholder: "name@example.com"}).ID("email"))
}
```

## API

### NewLabel

```go
func NewLabel(text string) Element
```

### Element.For

```go
func (e Element) For(controlID string) Element
```

For fait d’un Label le libellé du contrôle portant l’ID indiqué : appuyer sur le libellé place le focus sur le contrôle et, dans le cas d’un Checkbox, Switch, Radio ou Toggle, l’active comme le ferait un clic sur le contrôle lui-même.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewLabel` avec l’un des noms ci-dessus.
