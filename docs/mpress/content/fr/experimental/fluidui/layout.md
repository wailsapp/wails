---
title: "Mise en page"
description: "Organisez une fenêtre FluidUI : lignes et colonnes, espacement, dimensions, retour à la ligne, grilles, défilement et écrans étroits."
slug: "experimental/fluidui/layout"
sourcePath: "experimental/fluidui/layout.md"
---

Dans FluidUI, la mise en page repose sur Flexbox, comme en CSS, mais sans feuille de style. Vous placez les éléments dans des lignes et des colonnes, puis appelez leurs méthodes pour régler leur espacement et leurs dimensions. Si vous n’avez pas encore créé de fenêtre, commencez par le [Démarrage rapide](/experimental/fluidui/first-app/).

## Lignes et colonnes

`fluidui.FlexRow` dispose ses enfants de gauche à droite, tandis que `fluidui.FlexColumn` les dispose de haut en bas. Chacun accepte un nombre quelconque d’éléments, y compris d’autres lignes et colonnes :

```go
fluidui.FlexColumn(
	fluidui.Text("Delete this file?"),
	fluidui.FlexRow(
		fluidui.Button("Cancel").Variant(fluidui.Outline),
		fluidui.Button("Delete").Variant(fluidui.Destructive),
	).Gap(8),
).Gap(12).Padding(24)
```

L’élément le plus externe remplit la fenêtre, sauf si vous lui attribuez sa propre largeur ou hauteur.

@image{light="/assets/fluidui/guides/layout-rows-columns-light.webp" dark="/assets/fluidui/guides/layout-rows-columns-dark.webp" alt="À gauche, un FlexRow avec les boîtes 1, 2 et 3 côte à côte ; à droite, un FlexColumn avec les mêmes boîtes superposées"}

## Espacement et marge intérieure

`Gap` définit l’espace entre les enfants. `Padding` définit l’espace à l’intérieur des bords d’un élément, et `Margin` l’espace à l’extérieur. Les dimensions sont exprimées en pixels logiques ; leur apparence reste donc identique sur un écran haute densité.

`Padding` et `Margin` acceptent une valeur pour tous les côtés, deux valeurs pour le haut et le bas puis la gauche et la droite, ou quatre valeurs pour le haut, la droite, le bas et la gauche. Tout autre nombre de valeurs est ignoré. `GapXY(row, column)` permet de définir des espacements différents entre les lignes et entre les colonnes.

@image{light="/assets/fluidui/guides/layout-gap-padding-light.webp" dark="/assets/fluidui/guides/layout-gap-padding-dark.webp" alt="Une rangée de trois boîtes dans un conteneur ombré : la bande de 24 pixels qui les entoure est indiquée par Padding(24), et les espaces de 12 pixels entre elles par Gap(12)"}

## Chaînage des méthodes et FlexStyle

Les guides chaînent les méthodes. Les [pages des composants](/experimental/fluidui/reference/components/) utilisent souvent plutôt `fluidui.NewFlex` avec un `fluidui.FlexStyle`. Les deux produisent le même résultat :

```go
fluidui.FlexColumn(title).Gap(12).Padding(24).Align(fluidui.AlignCenter)

fluidui.NewFlex(fluidui.FlexStyle{
	Direction:  fluidui.Column,
	Gap:        12,
	Padding:    fluidui.AllEdges(24),
	AlignItems: fluidui.AlignCenter,
}, title)
```

| Méthode | Champ de `FlexStyle` |
| --- | --- |
| `FlexRow`, `FlexColumn` | `Direction: fluidui.Row` ou `fluidui.Column` |
| `Gap(12)` | `Gap: 12` |
| `Padding(24)` | `Padding: fluidui.AllEdges(24)` |
| `Align(a)` | `AlignItems: a` |
| `AlignSelf(a)` | `AlignSelf: a` |
| `Justify(j)` | `Justify: j` |
| `Wrap()` | `Wrap: fluidui.Wrap` |
| `Grow(1)` | `Grow: 1` |
| `NoShrink()` | `NoShrink: true` |
| `Basis(l)`, `Width(l)`, `Height(l)` | `Basis: l`, `Width: l`, `Height: l` |

Un `FlexStyle` laissé vide correspond à une ligne. `WithFlex(style)` remplace l’intégralité du style de mise en page d’un élément ; les champs omis sont donc réinitialisés. Pour ne modifier qu’un seul aspect, utilisez plutôt la méthode correspondante.

## Dimensions

Sauf indication contraire, les dimensions d’un élément s’adaptent aux besoins de son contenu. Une dimension est un `fluidui.Length` :

- `fluidui.Px(280)` représente un nombre fixe de pixels logiques.
- `fluidui.Percent(50)` représente la moitié du parent. Écrivez `50`, et non `0.5`.
- `fluidui.TextPx(32)` fonctionne comme `Px`, mais augmente avec la taille de texte du système. Utilisez-le pour la hauteur d’un contrôle qui contient du texte.

Passez-en un à `Width`, `Height`, `MinWidth`, `MaxWidth`, `MinHeight` ou `MaxHeight`. Il existe également des raccourcis :

| Méthode | Effet |
| --- | --- |
| `Size(48, 48)` | Définit la largeur et la hauteur en pixels |
| `Fluid()` | Largeur de 100 % |
| `Fill()` | Largeur et hauteur de 100 % |

@image{light="/assets/fluidui/guides/layout-sizing-light.webp" dark="/assets/fluidui/guides/layout-sizing-dark.webp" alt="Quatre barres dans le même conteneur : l’une a uniquement la largeur de son libellé, une autre mesure 280 pixels de large, une autre occupe la moitié de la largeur du conteneur et la dernière le remplit avec Fluid()"}

## Agrandissement et réduction

Dans une ligne ou une colonne, `Grow` répartit l’espace restant. Un élément avec `Grow(2)` en reçoit deux fois plus qu’un élément avec `Grow(1)`. `Basis` définit la dimension initiale d’un élément le long de la ligne ou de la colonne, avant la répartition de l’espace.

Pour obtenir des colonnes de même largeur quel que soit leur contenu, attribuez à chacune une dimension initiale nulle :

```go
fluidui.FlexRow(
	fluidui.Card(fluidui.Text("One")).Grow(1).Basis(fluidui.Px(0)),
	fluidui.Card(fluidui.Text("A much longer second card")).Grow(1).Basis(fluidui.Px(0)),
).Gap(12)
```

Lorsque l’espace est insuffisant, les éléments rétrécissent. Ils peuvent se réduire jusqu’à disparaître ; définissez donc `MinWidth` ou `MinHeight` lorsque cela pose problème, ou appelez `NoShrink` pour conserver les dimensions d’un élément :

```go
fluidui.FlexRow(
	fluidui.Card(fluidui.Text("Fixed")).Width(fluidui.Px(120)).NoShrink(),
	fluidui.Card(fluidui.Text("The rest")).Grow(1),
).Gap(12)
```

@image{light="/assets/fluidui/guides/layout-grow-light.webp" dark="/assets/fluidui/guides/layout-grow-dark.webp" alt="Trois lignes : deux boîtes qui s’agrandissent de manière égale à partir d’une base nulle ; une boîte à côté d’une autre qui s’agrandit deux fois plus vite et devient plus large ; et une boîte de 120 pixels, de taille fixe et qui ne rétrécit pas, à côté d’une autre qui s’agrandit pour occuper l’espace restant"}

## Alignement

`Justify` positionne les enfants le long de la ligne ou de la colonne. `Align` les positionne sur l’axe transversal. Ces deux propriétés se définissent sur le parent.

- `Justify` : `JustifyStart`, `JustifyCenter`, `JustifyEnd`, `SpaceBetween`, `SpaceAround` et `SpaceEvenly`.
- `Align` : `AlignStretch`, `AlignStart`, `AlignCenter`, `AlignEnd` et `AlignBaseline`. Si vous n’en définissez aucun, les enfants s’étirent sur l’axe transversal.

Chaque nom appartient au paquet `fluidui`, comme dans `fluidui.SpaceBetween`. `AlignSelf` permet à un enfant d’avoir un alignement différent des autres, tandis que `Center()` centre les enfants sur les deux axes.

@image{light="/assets/fluidui/guides/layout-justify-light.webp" dark="/assets/fluidui/guides/layout-justify-dark.webp" alt="Six rangées de trois boîtes, disposées le long de la rangée par JustifyStart, JustifyCenter, JustifyEnd, SpaceBetween, SpaceAround et SpaceEvenly"}

@image{light="/assets/fluidui/guides/layout-align-light.webp" dark="/assets/fluidui/guides/layout-align-dark.webp" alt="Quatre rangées de trois boîtes de hauteurs différentes, disposées transversalement dans la rangée par AlignStretch, avec lequel elles occupent toute sa hauteur, AlignStart, AlignCenter et AlignEnd"}

## Retour à la ligne

`Wrap()` permet à une ligne de se poursuivre sur une nouvelle ligne lorsque ses enfants ne tiennent pas. Attribuez à chaque enfant un `Basis` correspondant à la largeur souhaitée, ainsi que `Grow(1)` pour remplir sa ligne.

@image{light="/assets/fluidui/guides/layout-wrap-light.webp" dark="/assets/fluidui/guides/layout-wrap-dark.webp" alt="Sept boîtes dans une rangée avec Wrap() : quatre tiennent sur la première ligne et les trois autres passent à la deuxième, les boîtes de chaque ligne s’agrandissant pour la remplir"}

## Grilles

Pour créer des lignes et des colonnes alignées entre elles, utilisez `fluidui.NewGrid`. Indiquez la largeur de chaque colonne ; les enfants remplissent ensuite les cellules dans l’ordre :

```go
fluidui.NewGrid(fluidui.GridStyle{
	Columns: []fluidui.GridTrack{fluidui.FixedTrack(120), fluidui.FractionTrack(1)},
},
	fluidui.Text("Name"),
	fluidui.Input().Fluid(),
	fluidui.Text("Email"),
	fluidui.Input().Fluid(),
	fluidui.Button("Save").InGrid(fluidui.GridCell{Column: 1, ColumnSpan: -1}),
).Gap(12)
```

@image{light="/assets/fluidui/guides/layout-grid-light.webp" dark="/assets/fluidui/guides/layout-grid-dark.webp" alt="Un formulaire produit par l’exemple de grille : les libellés Nom et E-mail dans une colonne de 120 pixels, à côté des champs de saisie qui occupent l’espace restant, puis un bouton Enregistrer couvrant les deux colonnes en dessous"}

`FixedTrack` correspond à une largeur en pixels, `FractionTrack` à une part de l’espace restant et
`ContentTrack` à une largeur égale à celle de son contenu. `InGrid` place un enfant. Les colonnes sont numérotées à partir de un, et
une valeur `ColumnSpan` de `-1` s’étend jusqu’à la dernière colonne.

## Défilement

Une fenêtre ne défile pas d’elle-même. Placez le contenu susceptible de ne pas tenir dans un `fluidui.ScrollArea` :

```go
fluidui.ScrollArea(
	fluidui.FlexColumn(rows...).Gap(8).Fluid(),
).Fill()
```

- Une zone de défilement commence avec des dimensions de 300 sur 200. Attribuez-lui des dimensions avec `Fill`, `Size` ou `Height`.
- Placez-y une seule ligne ou colonne, puis rattachez tout le reste à celle-ci.
- Le contenu n’occupe que la largeur qu’il demande ; ajoutez donc `Fluid()` pour qu’il remplisse la zone.

Pour une longue liste d’enregistrements, utilisez `fluidui.List`. Il défile de lui-même et ne crée que les lignes visibles : consultez l’[application de notes](/experimental/fluidui/notes-app/).

## Fenêtres étroites et téléphones

La même mise en page fonctionne sur un ordinateur de bureau et sur un téléphone ; autorisez-la donc à revenir à la ligne. Ce programme affiche une barre latérale à côté de plusieurs cartes. Dans une fenêtre large, les deux sont côte à côte. Lorsque l’espace est insuffisant pour les afficher ainsi, le contenu passe sous la barre latérale :

<!-- compile: layout -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// bookCard is one book in the list.
func bookCard(title, author string) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(title).Weight(600),
		fluidui.Text(author).FontSize(12).Muted(),
	).Gap(4).Padding(16).Basis(fluidui.Px(180)).Grow(1)
}

func library() fluidui.Element {
	sidebar := fluidui.FlexColumn(
		fluidui.Text("Library").FontSize(20).Weight(700),
		fluidui.Button("All books").Variant(fluidui.Secondary),
		fluidui.Button("Reading now").Variant(fluidui.Ghost),
		fluidui.Button("Finished").Variant(fluidui.Ghost),
	).Gap(8).Padding(16).Basis(fluidui.Px(200)).Grow(1).
		Background(fluidui.Solid(fluidui.ColorMuted))

	content := fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.Text("All books").FontSize(24).Weight(600),
			fluidui.Button("Add book"),
		).Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(12),
		fluidui.FlexRow(
			bookCard("Middlemarch", "George Eliot"),
			bookCard("Kindred", "Octavia E. Butler"),
			bookCard("Stoner", "John Williams"),
			bookCard("Beloved", "Toni Morrison"),
			bookCard("Orlando", "Virginia Woolf"),
		).Wrap().Gap(12),
	).Gap(16).Padding(24).Basis(fluidui.Px(400)).Grow(4)

	return fluidui.ScrollArea(
		fluidui.FlexRow(sidebar, content).Wrap().Fluid().MinHeight(fluidui.Percent(100)),
	).Fill()
}

func main() {
	app := application.New(application.Options{
		Name: "Library",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Library", Width: 900, Height: 560,
		Content: window.Content(library),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- La barre latérale demande 200 pixels et le contenu 400. Lorsque la largeur de la fenêtre est inférieure à 600, `Wrap` les place sur deux lignes. `Grow` étire alors chacun sur toute la largeur de la fenêtre.
- Dans une fenêtre large, le contenu s’agrandit quatre fois plus que la barre latérale.
- Les cartes reviennent à la ligne de la même manière, à raison de trois, deux ou une par ligne.
- `MinHeight(fluidui.Percent(100))` donne à la page une hauteur au moins égale à celle de la fenêtre.

Pour voir la mise en page étroite sans redimensionner une fenêtre, prenez-en une image :

```sh
wails3 shot --width 390 --height 800
```

La page [Téléphones et tablettes](/experimental/fluidui/mobile/) explique comment l’exécuter sur un appareil.

Suite : [État et liaison](/experimental/fluidui/state/).
