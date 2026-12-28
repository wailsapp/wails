---
title: "Séparateur"
description: "Un séparateur est une ligne fine qui divise le contenu, en travers d’une colonne ou entre des éléments voisins d’une ligne. Donnez-lui une hauteur d’un pixel pour qu’il s’étende horizontalement, ou une largeur d’un pixel et une hauteur pour qu’il se dresse entre les éléments."
slug: "experimental/fluidui/reference/components/separator"
sourcePath: "experimental/fluidui/reference/components/separator.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/separator-dark.webp?theme=dark" alt="Un titre et un slogan, une ligne horizontale, puis, en dessous, trois liens — Documentation, Source et Blog — séparés par de courtes lignes verticales" width="503" height="189">
<img src="/assets/fluidui/reference/separator-light.webp?theme=light" alt="Un titre et un slogan, une ligne horizontale, puis, en dessous, trois liens — Documentation, Source et Blog — séparés par de courtes lignes verticales" width="503" height="189">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func separatorExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(320)},
		fluidui.NewTypography("Wails", fluidui.TypographyProps{Style: fluidui.Heading4}).ID("name"),
		fluidui.NewText("Desktop apps in Go.", fluidui.TextProps{}),
		fluidui.NewSeparator().WithHeight(fluidui.Px(1)),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter, Height: fluidui.Px(20)},
			fluidui.NewText("Docs", fluidui.TextProps{}),
			fluidui.NewSeparator().WithWidth(fluidui.Px(1)).WithHeight(fluidui.Px(16)),
			fluidui.NewText("Source", fluidui.TextProps{}),
			fluidui.NewSeparator().WithWidth(fluidui.Px(1)).WithHeight(fluidui.Px(16)),
			fluidui.NewText("Blog", fluidui.TextProps{})))
}
```

## API

### NewSeparator

```go
func NewSeparator() Element
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSeparator` avec l’un des noms ci-dessus.
