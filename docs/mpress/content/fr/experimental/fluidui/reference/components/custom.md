---
title: "Dessin personnalisé"
description: "Un élément personnalisé assure son propre rendu : NewCustom accepte une fonction qui dessine avec le Renderer dans l’espace que la mise en page lui attribue. Utilisez-le pour une forme qu’aucun composant ne dessine. Comme il n’a pas de dimensions propres, donnez-lui-en et récupérez les couleurs depuis le Theme du Renderer afin qu’il s’adapte aux modes clair et sombre. Le Renderer est public, mais peut évoluer."
slug: "experimental/fluidui/reference/components/custom"
sourcePath: "experimental/fluidui/reference/components/custom.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/custom-dark.webp?theme=dark" alt="Trois barres avec libellés : Stockage, 72 % utilisé ; Mémoire, 35 % utilisée ; et Batterie, 90 % restante. Chacune comporte une piste grise arrondie remplie avec la couleur d’accentuation selon la proportion indiquée" width="459" height="229">
<img src="/assets/fluidui/reference/custom-light.webp?theme=light" alt="Trois barres avec libellés : Stockage, 72 % utilisé ; Mémoire, 35 % utilisée ; et Batterie, 90 % restante. Chacune comporte une piste grise arrondie remplie avec la couleur d’accentuation selon la proportion indiquée" width="459" height="229">
</figure>

## Exemple

Voici le code qui a dessiné l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arbre d’une fenêtre accepte ce type d’élément.

```go
func customExample() fluidui.Element {
	// meter is a bar filled to share, from 0 to 1, painted by hand.
	meter := func(share float64) fluidui.Element {
		return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
			r.Fill(b, 4, r.Theme.Muted)
			r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W * share, H: b.H}, 4, r.Theme.Primary)
		}).Height(fluidui.Px(8))
	}
	row := func(label string, share float64) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6},
			fluidui.NewText(label, fluidui.TextProps{}), meter(share))
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(320)},
		row("Storage, 72% used", .72), row("Memory, 35% used", .35), row("Battery, 90% left", .9))
}
```

## API

### NewCustom

```go
func NewCustom(paint func(*Renderer, Rect)) Element
```

NewCustom conserve un rappel de dessin personnalisé dans le système normal de mise en page, de découpage et d’opacité. Les méthodes du Renderer utilisent le moteur de rendu sélectionné.

### Renderer

```go
type Renderer struct {
	Theme Theme
	Font  string
	// contains filtered or unexported fields
}
```

### Rect

```go
type Rect struct{ X, Y, W, H float64 }
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCustom` avec l’un des noms ci-dessus.
