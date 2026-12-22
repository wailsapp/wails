---
title: "Champ numérique"
description: "Un champ numérique permet de modifier un nombre au clavier, avec les touches fléchées ou en faisant glisser le pointeur sur le champ. Il peut comporter une unité, des mots-clés tels que auto, un pas et des limites."
slug: "experimental/fluidui/reference/components/number-input"
sourcePath: "experimental/fluidui/reference/components/number-input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/number-input-dark.webp?theme=dark" alt="Deux champs numériques : le premier affiche 240 avec une liste déroulante d’unités px et le second affiche 0.3 avec le suffixe s, au-dessus de la ligne Largeur : 240px" width="392" height="214">
<img src="/assets/fluidui/reference/number-input-light.webp?theme=light" alt="Deux champs numériques : le premier affiche 240 avec une liste déroulante d’unités px et le second affiche 0.3 avec le suffixe s, au-dessus de la ligne Largeur : 240px" width="392" height="214">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func numberInputExample() fluidui.Element {
	status := fluidui.NewText("Width: 240px", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(240)},
		fluidui.NewNumberInput(fluidui.NumberInputOptions{
			Label: "Width",
			Value: fluidui.NumberValue{Number: 240, Unit: "px"},
			Units: []fluidui.NumberUnit{
				{Value: "px", Precision: 0, Factor: 1},
				{Value: "%", Precision: 1},
				{Value: "rem", Step: 0.1, Precision: 2, Factor: 16},
			},
			Keywords: []string{"auto"},
			Min:      fluidui.NumberLimit(0),
			OnCommit: func(v fluidui.NumberValue) { status.Widget.Text = "Width: " + v.String() },
		}),
		fluidui.NewNumberInput(fluidui.NumberInputOptions{
			Label:  "Duration",
			Value:  fluidui.NumberValue{Number: 0.3},
			Suffix: "s",
			Step:   0.05,
			Min:    fluidui.NumberLimit(0),
		}),
		status)
}
```

## API

### NewNumberInput

```go
func NewNumberInput(options NumberInputOptions) Element
```

NewNumberInput permet de modifier un nombre, généralement associé à une unité. Options.ID est remplacé par id. Utilisez Into pour accéder à son \*NumberInput.

### NumberInputOptions

```go
type NumberInputOptions struct {
	ID, Parent  string
	Value       NumberValue
	Units       []NumberUnit
	Suffix      string
	Keywords    []string
	Min, Max    *float64
	Step        float64
	Precision   int
	AllowEmpty  bool
	Default     float64
	Placeholder string
	Label       string
	Description string
	Tooltip     string
	Disabled    bool
	Invalid     bool
	OnChange    func(NumberValue)
	OnCommit    func(NumberValue)
	OnText      func(string) bool
	Flex        *FlexStyle
}
```

NumberInputOptions configure un champ numérique accompagné d’une unité facultative, les deux formant un seul contrôle. Units fournit une liste déroulante ; Suffix constitue l’alternative pour une seule unité fixe. Les mots-clés sont des valeurs sans nombre, comme auto : ils sont ajoutés à la liste déroulante et, lorsque vous en sélectionnez un, le nombre est désactivé jusqu’à ce que vous choisissiez de nouveau une unité.

La valeur par défaut de Step est 1. Precision définit le nombre maximal de décimales conservées par une valeur, sans jamais être inférieur au nombre requis par Step. Si Min ou Max vaut nil, la limite correspondante reste ouverte. Value est bornée lors de sa saisie ou de son déplacement, mais pas lorsqu’elle est fournie ; une valeur hors limites provenant d’un fichier reste donc affichée.

OnChange se déclenche pour chaque valeur traversée par un geste, tandis que OnCommit ne se déclenche qu’une fois à la fin ; chaque OnCommit correspond donc à une étape d’annulation. Un glissement, une modification saisie, une pression sur une touche fléchée et chaque cran de la molette constituent chacun un geste. Appuyer sur Échap pendant un glissement restaure la valeur ; cette restauration est signalée par OnChange et clôturée par OnCommit comme toute autre modification. La saisie seule ne déclenche rien tant que vous n’appuyez pas sur Entrée ou ne quittez pas le champ.

AllowEmpty permet d’effacer le contenu du champ, ce qui produit une valeur Empty. Default indique la valeur de départ des changements par pas lorsque le champ est vide. OnText reçoit le texte saisi qui ne constitue pas une valeur, comme calc(100% - 8px) ; renvoyer true l’accepte. Dans le cas contraire, le champ est signalé comme non valide et le texte est conservé pour permettre sa correction.

### NumberValue

```go
type NumberValue struct {
	Number  float64
	Unit    string
	Keyword string
	Empty   bool
}
```

NumberValue représente le contenu d’un NumberInput : un nombre et son unité, un mot-clé sans nombre, comme auto, ou, lorsque AllowEmpty est activé, aucune valeur. Number et Unit n’ont aucune signification lorsque Keyword est défini ou que Empty vaut true.

### NumberUnit

```go
type NumberUnit struct {
	Value, Label string
	Step         float64
	Precision    int
	Factor       float64
}
```

NumberUnit représente une option de la liste déroulante des unités d’un NumberInput. Value correspond à la valeur portée par un NumberValue et à ce qui est saisi après le nombre ; Label utilise Value par défaut. Pour cette unité, Step et Precision remplacent les valeurs du champ : un pas en rem est plus petit qu’un pas en pixel. Factor représente la taille de l’unité dans une base quelconque commune à toute la liste, par exemple px 1 et rem 16. Deux unités dotées d’un Factor peuvent être converties l’une dans l’autre, lors de la sélection d’une unité comme dans les calculs saisis tels que 1rem+4px. Une unité dépourvue de Factor conserve le nombre tel quel.

### NumberLimit

```go
func NumberLimit(value float64) *float64
```

NumberLimit crée une valeur Min ou Max pour NumberInputOptions.

### UI.AddNumberInput

```go
func (ui *UI) AddNumberInput(options NumberInputOptions) (*NumberInput, error)
```

AddNumberInput monte un champ numérique et renvoie son contrôleur.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNumberInput` avec l’un des noms ci-dessus.
