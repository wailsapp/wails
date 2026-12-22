---
title: "Honeycomb"
description: "Un graphique en nid d’abeilles affiche une valeur par tuile dans une grille d’hexagones, colorée des valeurs faibles aux valeurs élevées, avec une légende et une infobulle qui indique le nom de la tuile au survol. L’utilisateur peut sélectionner une tuile avec le pointeur ou les touches fléchées, puis l’activer avec Entrée ou Espace. Fournissez-lui Colors ou une ColorMap ; à défaut, il utilise les couleurs de graphique du thème."
slug: "experimental/fluidui/reference/components/honeycomb"
sourcePath: "experimental/fluidui/reference/components/honeycomb.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/honeycomb-dark.webp?theme=dark" alt="Une grille titrée de tuiles hexagonales, une par ville, chacune affichant son nombre de commandes et prenant une teinte allant du violet clair au violet profond selon ce nombre, avec une légende de 18 à 95 en dessous" width="737" height="471">
<img src="/assets/fluidui/reference/honeycomb-light.webp?theme=light" alt="Une grille titrée de tuiles hexagonales, une par ville, chacune affichant son nombre de commandes et prenant une teinte allant du violet clair au violet profond selon ce nombre, avec une légende de 18 à 95 en dessous" width="737" height="471">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arbre d’une fenêtre en accepte un.

```go
func honeycombExample() fluidui.Element {
	orders := []fluidui.HoneycombTile{
		{Key: "lis", Label: "Lisbon", Value: 42}, {Key: "mad", Label: "Madrid", Value: 77},
		{Key: "par", Label: "Paris", Value: 95}, {Key: "ams", Label: "Amsterdam", Value: 61},
		{Key: "ber", Label: "Berlin", Value: 88}, {Key: "cph", Label: "Copenhagen", Value: 23},
		{Key: "rom", Label: "Rome", Value: 54}, {Key: "vie", Label: "Vienna", Value: 36},
		{Key: "prg", Label: "Prague", Value: 18}, {Key: "war", Label: "Warsaw", Value: 47},
		{Key: "sto", Label: "Stockholm", Value: 29}, {Key: "dub", Label: "Dublin", Value: 66},
	}
	return fluidui.NewHoneycomb(fluidui.HoneycombProps{
		Options: fluidui.HoneycombOptions{
			Title: "Orders by city",
			Tiles: orders,
			// Low to high: a sequential scale reads as more or less, where the
			// theme's chart colours, made for telling series apart, do not.
			Colors: []color.NRGBA{{R: 0x9d, G: 0x93, B: 0xe8, A: 0xff}, {R: 0x3b, G: 0x2a, B: 0xa8, A: 0xff}},
		},
	}).WithWidth(fluidui.Px(520)).WithHeight(fluidui.Px(340))
}
```

## API

### NewHoneycomb

```go
func NewHoneycomb(props HoneycombProps) Element
```

NewHoneycomb affiche les valeurs sous forme de graphique à tuiles hexagonales, coloré des valeurs faibles aux valeurs élevées, avec une légende, une infobulle au survol et une sélection déplaçable au clavier. Il conserve sa propre copie des tuiles.

### HoneycombProps

```go
type HoneycombProps struct {
	Options     HoneycombOptions
	Label       string
	Description string
	OnChange    func(HoneycombSelection)
	OnClear     func()
	OnActivate  func(HoneycombSelection)
}
```

HoneycombProps configure NewHoneycomb. Label et Description nomment le graphique pour les technologies d’assistance ; par défaut, Label reprend le titre. OnChange reçoit une nouvelle sélection, OnClear reçoit l’effacement d’une sélection, et OnActivate reçoit l’appui sur Entrée ou Espace lorsque la tuile sélectionnée est active.

### HoneycombOptions

```go
type HoneycombOptions struct {
	Tiles                               []HoneycombTile
	Title, Description                  string
	HideLegend, HideTooltip, HideValues bool
	Min, Max                            *float64
	Colors                              []color.NRGBA
	ColorMap                            func(value, min, max float64) color.NRGBA
	ValueFormat                         func(float64) string
	Selection                           *HoneycombSelection
	Hover                               *HoneycombSelection
}
```

HoneycombOptions décrit un graphique à tuiles hexagonales alimenté par des données. Les valeurs sont associées à des couleurs à l’aide de ColorMap lorsqu’elle est définie, sinon de Colors, ou à défaut de la palette de graphiques du thème. Colors est interprété comme un dégradé des valeurs faibles aux valeurs élevées, avec interpolation linéaire. Min/Max peuvent remplacer la plage de valeurs. La palette par défaut du thème est inversée en mode sombre afin que les valeurs élevées restent lumineuses.

Le survol affiche temporairement les détails ; un clic ou la navigation au clavier met à jour Selection et émet un événement Change. Entrée/Espace émet Commit. Lorsque Tiles est vide, un état vide explicite est affiché. Les options et les données ne doivent pas être modifiées pendant Draw.

### HoneycombTile

```go
type HoneycombTile struct {
	Key, Label       string
	Value            float64
	Color, DarkColor color.NRGBA
}
```

HoneycombTile représente une valeur dans une disposition de tuiles hexagonales. Key doit être unique et non vide ; par défaut, Label reprend Key. Color et DarkColor peuvent remplacer l’association entre la valeur et la couleur pour cette tuile. Une composante alpha nulle signifie « utiliser l’association ».

### HoneycombSelection

```go
type HoneycombSelection struct {
	Index      int
	Key, Label string
	Value      float64
}
```

HoneycombSelection identifie une tuile par son indice dans le jeu de données. Key, Label et Value sont actualisés à partir du jeu de données ; ils ne contiennent donc jamais de valeurs obsolètes de l’application.

### UI.HoneycombSelection

```go
func (ui *UI) HoneycombSelection(id string) (HoneycombSelection, bool)
```

HoneycombSelection renvoie la tuile sélectionnée du graphique en nid d’abeilles identifié par id, et non celle sous le pointeur, ainsi que false lorsqu’aucune tuile n’est sélectionnée.

### UI.SetHoneycombSelection

```go
func (ui *UI) SetHoneycombSelection(id string, index int) error
```

SetHoneycombSelection sélectionne la tuile située à index dans le graphique en nid d’abeilles identifié par id et émet Change si la sélection change. Passez -1 pour effacer la sélection.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoneycomb` avec l’un des noms ci-dessus.
