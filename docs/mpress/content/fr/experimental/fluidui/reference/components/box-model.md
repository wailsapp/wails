---
title: "Modèle de boîte"
description: "Un diagramme du modèle de boîte représente la marge, la bordure, le remplissage et les dimensions du contenu d’un élément sous forme de boîtes imbriquées, comme le font les outils de développement d’un navigateur."
slug: "experimental/fluidui/reference/components/box-model"
sourcePath: "experimental/fluidui/reference/components/box-model.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/box-model-dark.webp?theme=dark" alt="Boîtes imbriquées intitulées marge, bordure et remplissage autour d’une boîte de contenu de 320 sur 96" width="817" height="352">
<img src="/assets/fluidui/reference/box-model-light.webp?theme=light" alt="Boîtes imbriquées intitulées marge, bordure et remplissage autour d’une boîte de contenu de 320 sur 96" width="817" height="352">
</figure>

## Exemple

Voici le code qui a dessiné l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func boxModelExample() fluidui.Element {
	return fluidui.NewBoxModel(&fluidui.BoxModelValues{
		Present: true,
		Margin:  [4]float64{16, 24, 16, 24},
		Border:  [4]float64{1, 1, 1, 1},
		Padding: [4]float64{12, 16, 12, 16},
		Width:   320,
		Height:  96,
	}).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(220), NoShrink: true})
}
```

## API

### NewBoxModel

```go
func NewBoxModel(values *BoxModelValues) Element
```

NewBoxModel dessine les boîtes imbriquées de marge, de bordure, de remplissage et de contenu des valeurs \*, que l’application met à jour sur place avant d’invalider l’hôte. Lorsque Hover est défini, le survol d’un anneau le signale par l’intermédiaire de OnHover (« margin », « border », « padding », « content » ou « »).

### BoxModelValues

```go
type BoxModelValues struct {
	Margin, Border, Padding [4]float64
	Width, Height           float64
	Present                 bool
	// Position names the element's position when it is not static, for the
	// diagram's caption.
	Position string
}
```

BoxModelValues correspond à ce qu’affiche un diagramme du modèle de boîte : les bords utilisés — supérieur, droit, inférieur et gauche — ainsi que les dimensions du contenu. Present vaut false pour un élément dépourvu de boîte.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBoxModel` en utilisant l’un des noms ci-dessus.
