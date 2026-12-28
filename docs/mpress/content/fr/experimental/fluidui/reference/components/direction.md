---
title: "Direction"
description: "Un conteneur de direction définit le sens de lecture de tout son contenu. Le mode de droite à gauche inverse les lignes, les espacements internes et l’alignement ainsi que le texte, afin qu’une interface en arabe ou en hébreu se déploie depuis la droite."
slug: "experimental/fluidui/reference/components/direction"
sourcePath: "experimental/fluidui/reference/components/direction.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/direction-dark.webp?theme=dark" alt="Un formulaire de droite à gauche : à droite, un libellé en arabe pour le nom d’utilisateur, un champ de texte avec un texte indicatif en arabe, puis deux boutons, Enregistrer et Annuler en arabe, à partir du bord droit" width="807" height="200">
<img src="/assets/fluidui/reference/direction-light.webp?theme=light" alt="Un formulaire de droite à gauche : à droite, un libellé en arabe pour le nom d’utilisateur, un champ de texte avec un texte indicatif en arabe, puis deux boutons, Enregistrer et Annuler en arabe, à partir du bord droit" width="807" height="200">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type de valeur.

```go
func directionExample() fluidui.Element {
	return fluidui.NewDirection(fluidui.RightToLeft,
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(8)},
			fluidui.NewText("اسم المستخدم", fluidui.TextProps{}),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "اكتب اسمك"}),
			// A row runs from the right, and "start" is the right edge.
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("حفظ", fluidui.ButtonProps{}),
				fluidui.NewButton("إلغاء", fluidui.ButtonProps{Variant: fluidui.Outline}))))
}
```

## API

### NewDirection

```go
func NewDirection(direction Direction, children ...Element) Element
```

NewDirection définit le flux visuel hérité et l’alignement logique. Il préserve les widgets et les styles appartenant à l’appelant ; les styles effectifs sont dérivés pendant la mise en page. Les conteneurs de direction imbriqués remplacent la direction de leur parent.

### Direction

```go
type Direction string
```

Direction fournit un flux visuel hérité aux composants qui le prennent en charge. Une valeur vide entraîne l’héritage ; sans remplacement, la racine utilise LeftToRight. Il définit également le sens du texte et inverse les retraits flexibles logiques, les espacements internes, les marges, le flux des lignes et l’alignement. Les conteneurs de direction imbriqués remplacent la direction de leurs ancêtres.

```go
const (
	LeftToRight Direction = "ltr"
	RightToLeft Direction = "rtl"
)
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDirection` avec l’un des noms ci-dessus.
