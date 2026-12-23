---
title: "Graphique"
description: "Un graphique représente des nombres sous forme de courbes, d’aires, de barres, de secteurs, d’anneaux, de graphiques radiaux ou de carte proportionnelle. Il comporte des axes, une légende et des infobulles, et l’utilisateur peut sélectionner une valeur avec le pointeur ou le clavier."
slug: "experimental/fluidui/reference/components/chart"
sourcePath: "experimental/fluidui/reference/components/chart.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/chart-dark.webp?theme=dark" alt="Un graphique à barres des visites mensuelles sur six mois, avec pour chaque mois une barre Web bleue et une seconde barre Mobile, une légende et une ligne en dessous" width="800" height="459">
<img src="/assets/fluidui/reference/chart-light.webp?theme=light" alt="Un graphique à barres des visites mensuelles sur six mois, avec pour chaque mois une barre Web bleue et une seconde barre Mobile, une légende et une ligne en dessous" width="800" height="459">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func chartExample() fluidui.Element {
	status := fluidui.NewText("Choose a point or bar", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewChart(fluidui.ChartProps{
			Options: fluidui.ChartOptions{
				Type:   fluidui.ChartBar,
				Title:  "Visits per month",
				Labels: []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"},
				Series: []fluidui.ChartSeries{
					{Key: "web", Label: "Web", Values: []float64{186, 305, 237, 173, 209, 314}},
					{Key: "mobile", Label: "Mobile", Values: []float64{80, 200, 120, 190, 130, 140}},
				},
			},
			OnChange: func(s fluidui.ChartSelection) {
				status.Widget.Text = fmt.Sprintf("%s, %s: %.0f", s.Label, s.SeriesKey, s.Value)
			},
		}).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(280), NoShrink: true}),
		status)
}
```

## API

### NewChart

```go
func NewChart(props ChartProps) Element
```

NewChart possède une copie du jeu de données et restitue une géométrie de graphique native sur le GPU.

### ChartProps

```go
type ChartProps struct {
	Options  ChartOptions
	OnChange func(ChartSelection)
	OnClear  func()
}
```

### ChartOptions

```go
type ChartOptions struct {
	Type   ChartType
	Labels []string
	Series []ChartSeries
	// Nodes is the hierarchy rendered by ChartTreemap. A branch is sized by the
	// sum of its positive children, or by its own Value when that is larger.
	// Nonpositive leaves are omitted; negative values are rejected. Colors
	// optionally supplies the top-level palette.
	Nodes                             []ChartNode
	Title, Description                string
	HideAxes, HideLegend, HideTooltip bool
	Min, Max                          *float64
	Colors                            []color.NRGBA
	ValueFormat                       func(float64) string
	Selection                         *ChartSelection

}
```

ChartOptions décrit des données catégorielles. Les graphiques en courbes, en aires et à barres groupées acceptent plusieurs séries. Les graphiques en secteurs, en anneaux et radiaux acceptent une seule série de valeurs non négatives ; Colors permet éventuellement de fournir une couleur par catégorie. Un graphique radial affiche chaque valeur sous forme d’arc de progression concentrique par rapport à Max (ou à la valeur la plus élevée). Les cartes proportionnelles utilisent Nodes au lieu de Labels et Series pour agencer les valeurs hiérarchiques en rectangles imbriqués.

Les domaines cartésiens incluent zéro, sauf si Min/Max remplacent leurs limites. Les axes, les légendes et les infobulles sont visibles par défaut. La sélection est mise à jour lors d’un clic ou d’une navigation au clavier ; le survol est temporaire. Change transmet ChartSelection, ou nil lorsque la touche Escape efface la sélection. Les options et les données ne doivent pas être modifiées pendant Draw.

### ChartSeries

```go
type ChartSeries struct {
	Key, Label       string
	Values           []float64
	Color, DarkColor color.NRGBA
}
```

ChartSeries associe une valeur à chaque entrée de ChartOptions.Labels. Si la couleur est omise, la palette du thème est utilisée ; DarkColor peut remplacer Color en mode sombre.

### ChartType

```go
type ChartType string
```

ChartType sélectionne une géométrie de graphique native. Sa valeur zéro correspond à un graphique en courbes.

```go
const (
	ChartLine    ChartType = "line"
	ChartArea    ChartType = "area"
	ChartBar     ChartType = "bar"
	ChartPie     ChartType = "pie"
	ChartDonut   ChartType = "donut"
	ChartRadial  ChartType = "radial"
	ChartTreemap ChartType = "treemap"
)
```

### ChartNode

```go
type ChartNode struct {
	Key, Label       string
	Value            float64
	Color, DarkColor color.NRGBA
	Children         []ChartNode
}
```

ChartNode représente un rectangle dans une hiérarchie ChartTreemap. Key ne doit pas être vide et doit être unique dans toute l’arborescence ; par défaut, Label prend la valeur de Key. Si la Value d’une feuille est négative ou nulle, cette feuille et son rectangle sont omis. La taille d’une branche est déterminée par la somme de ses enfants ou par sa propre Value si celle-ci est supérieure, la différence étant laissée sous forme d’espace sans libellé. Color et DarkColor teintent le nœud et ses descendants, sauf si un descendant fournit sa propre couleur.

### ChartSelection

```go
type ChartSelection struct {
	Index, Series    int
	Label, SeriesKey string
	Value            float64
	Key, Path        string
}
```

ChartSelection identifie une valeur réelle, et non une coordonnée à l’écran. Les indices font autorité ; les libellés et Value sont actualisés à partir du jeu de données. Les sélections d’une carte proportionnelle contiennent également la Key du nœud et son Path depuis la racine jusqu’au nœud.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewChart` avec l’un des noms ci-dessus.
