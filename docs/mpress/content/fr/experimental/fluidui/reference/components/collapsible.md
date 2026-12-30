---
title: "Zone repliable"
description: "Une zone repliable affiche ou masque une région de contenu lorsque vous activez son déclencheur. Lorsqu’il est masqué, le contenu conserve son état, notamment le texte saisi."
slug: "experimental/fluidui/reference/components/collapsible"
sourcePath: "experimental/fluidui/reference/components/collapsible.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/collapsible-dark.webp?theme=dark" alt="Un bouton à contour intitulé Afficher les fichiers modifiés avec une icône de développement et, en dessous, une liste ouverte de trois noms de fichiers" width="308" height="214">
<img src="/assets/fluidui/reference/collapsible-light.webp?theme=light" alt="Un bouton à contour intitulé Afficher les fichiers modifiés avec une icône de développement et, en dessous, une liste ouverte de trois noms de fichiers" width="308" height="214">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func collapsibleExample() fluidui.Element {
	return fluidui.NewCollapsible(fluidui.CollapsibleProps{Open: true},
		fluidui.NewButton("Show changed files", fluidui.ButtonProps{
			Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.ChevronsUpDown}, Trigger: "repo-files",
		}).WithFlex(fluidui.FlexStyle{AlignSelf: fluidui.AlignStart}),
		// The content keeps its state while it is closed.
		fluidui.NewCollapsibleContent(
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6, Padding: fluidui.AllEdges(8)},
				fluidui.NewText("README.md", fluidui.TextProps{}),
				fluidui.NewText("docs/install.md", fluidui.TextProps{}),
				fluidui.NewText("cmd/server/main.go", fluidui.TextProps{})))).ID("repo-files")
}
```

## API

### NewCollapsible

```go
func NewCollapsible(props CollapsibleProps, children ...Element) Element
```

### NewCollapsibleContent

```go
func NewCollapsibleContent(children ...Element) Element
```

### CollapsibleProps

```go
type CollapsibleProps struct {
	Open         bool
	OnOpenChange func(bool)
}
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCollapsible` avec l’un des noms ci-dessus.
