---
title: "Élément"
description: "Un élément correspond à une ligne d’une liste : une icône, un titre et une description. Utilisez-le pour les paramètres, les résultats de recherche et toute liste dans laquelle chaque entrée nomme quelque chose."
slug: "experimental/fluidui/reference/components/item"
sourcePath: "experimental/fluidui/reference/components/item.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/item-dark.webp?theme=dark" alt="Deux lignes de liste : Documentation avec une icône et un contour, et Notes de version sans icône ni contour" width="644" height="263">
<img src="/assets/fluidui/reference/item-light.webp?theme=light" alt="Deux lignes de liste : Documentation avec une icône et un contour, et Notes de version sans icône ni contour" width="644" height="263">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func itemExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(420)},
		fluidui.NewItem("Documentation", fluidui.ItemProps{Description: "Guides and the API reference.", Icon: "info", Variant: fluidui.Outline}),
		fluidui.NewItem("Release notes", fluidui.ItemProps{Description: "What changed in version 3.2."}))
}
```

## API

### NewItem

```go
func NewItem(title string, props ItemProps) Element
```

### ItemProps

```go
type ItemProps struct {
	Description, Icon string
	Variant           Variant
}
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewItem` avec l’un des noms ci-dessus.
