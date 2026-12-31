---
title: "Grille"
description: "Une grille place ses enfants dans des lignes et des colonnes alignées, avec des pistes de taille fixe, fractionnelle ou adaptée au contenu. Un enfant peut commencer dans une cellule donnée et s’étendre sur plusieurs colonnes ou lignes."
slug: "experimental/fluidui/reference/components/grid"
sourcePath: "experimental/fluidui/reference/components/grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/grid-dark.webp?theme=dark" alt="Trois cartes de même taille sur une ligne, Visiteurs, Commandes et Chiffre d’affaires, chacune affichant un grand nombre, et une quatrième carte, Résumé, contenant une ligne de texte et occupant toute la largeur en dessous" width="828" height="387">
<img src="/assets/fluidui/reference/grid-light.webp?theme=light" alt="Trois cartes de même taille sur une ligne, Visiteurs, Commandes et Chiffre d’affaires, chacune affichant un grand nombre, et une quatrième carte, Résumé, contenant une ligne de texte et occupant toute la largeur en dessous" width="828" height="387">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func gridExample() fluidui.Element {
	card := func(id, title, value string) fluidui.Element {
		return fluidui.NewCard(fluidui.CardProps{Title: title}, fluidui.NewText(value, fluidui.TextProps{Size: 22, Weight: 600}).ID(id+"-value")).ID(id)
	}
	return fluidui.NewGrid(fluidui.GridStyle{
		// Three equal columns.
		Columns: []fluidui.GridTrack{fluidui.FractionTrack(1), fluidui.FractionTrack(1), fluidui.FractionTrack(1)},
	},
		card("visitors", "Visitors", "12,480"),
		card("orders", "Orders", "342"),
		card("revenue", "Revenue", "$9,120"),
		// This card starts in column one and runs to the end of the row.
		fluidui.NewCard(fluidui.CardProps{Title: "Summary"},
			fluidui.NewText("Traffic is up 8% on last week.", fluidui.TextProps{})).
			InGrid(fluidui.GridCell{Column: 1, ColumnSpan: -1})).
		WithFlex(fluidui.FlexStyle{Gap: 12})
}
```

## API

### NewGrid

```go
func NewGrid(style GridStyle, children ...Element) Element
```

### GridStyle

```go
type GridStyle struct {
	Columns, Rows       []GridTrack
	AutoColumn, AutoRow GridTrack
	JustifyItems        FlexAlign
	Dense               bool
}
```

GridStyle spécifie les pistes explicites et celles créées par le placement automatique. Si Columns est vide, la grille commence avec une colonne. Les lignes non définies s’adaptent à leur contenu. JustifyItems aligne les enfants horizontalement ; Flex.AlignItems les aligne verticalement. Dense comble les espaces laissés précédemment ; par défaut, l’ordre de lecture progressif est préservé.

### GridTrack

```go
type GridTrack struct {
	Kind       GridTrackKind
	Value, Min float64
}
```

GridTrack décrit une piste de taille fixe, adaptée au contenu ou fractionnelle. Min définit une limite inférieure en pixels logiques. La valeur zéro adapte la taille au contenu.

### FixedTrack

```go
func FixedTrack(pixels float64) GridTrack
```

### FractionTrack

```go
func FractionTrack(weight float64) GridTrack
```

### ContentTrack

```go
func ContentTrack() GridTrack
```

### MinTrack

```go
func MinTrack(minimum float64, track GridTrack) GridTrack
```

### GridCell

```go
type GridCell struct {
	Column, Row, ColumnSpan, RowSpan int
	JustifySelf                      FlexAlign
}
```

GridCell utilise des positions de départ indexées à partir de un ; zéro indique un placement automatique. Une étendue de zéro correspond à une piste, tandis que -1 étend la cellule jusqu’à la fin de l’axe explicite.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewGrid` avec n’importe lequel des noms ci-dessus.
