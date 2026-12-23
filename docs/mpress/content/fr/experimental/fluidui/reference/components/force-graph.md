---
title: "Graphe de forces"
description: "Un graphe de forces représente les relations entre des éléments. Les nœuds se repoussent et les arêtes s’attirent jusqu’à ce que la disposition se stabilise. L’utilisateur peut faire glisser le graphe pour le déplacer, utiliser la molette pour zoomer et sélectionner un nœud ; chaque groupe possède sa propre couleur."
slug: "experimental/fluidui/reference/components/force-graph"
sourcePath: "experimental/fluidui/reference/components/force-graph.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/force-graph-dark.webp?theme=dark" alt="Graphe de sept paquets Go représentés par des cercles colorés reliés par des lignes, avec le paquet server sélectionné et son nom indiqué sur une ligne en dessous" width="828" height="516">
<img src="/assets/fluidui/reference/force-graph-light.webp?theme=light" alt="Graphe de sept paquets Go représentés par des cercles colorés reliés par des lignes, avec le paquet server sélectionné et son nom indiqué sur une ligne en dessous" width="828" height="516">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func forceGraphExample() fluidui.Element {
	status := fluidui.NewText("Choose a package", fluidui.TextProps{})
	graph := fluidui.NewForceGraph("packages", fluidui.ForceGraphProps{
		Label: "Package dependencies",
		Nodes: []fluidui.ForceGraphNode{
			{ID: "app", Label: "app", Group: "main"},
			{ID: "server", Label: "server", Group: "services"},
			{ID: "store", Label: "store", Group: "services"},
			{ID: "auth", Label: "auth", Group: "services"},
			{ID: "log", Label: "log", Group: "libraries"},
			{ID: "config", Label: "config", Group: "libraries"},
			{ID: "sql", Label: "sql", Group: "libraries"},
		},
		Edges: []fluidui.ForceGraphEdge{
			{From: "app", To: "server"}, {From: "app", To: "config"},
			{From: "server", To: "store"}, {From: "server", To: "auth"}, {From: "server", To: "log"},
			{From: "store", To: "sql"}, {From: "auth", To: "store"}, {From: "auth", To: "log"},
		},
		Selected: "server",
		OnSelect: func(id string) { status.Widget.Text = "Selected " + id },
	})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		graph.Element.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(300), NoShrink: true}),
		status)
}
```

## API

### NewForceGraph

```go
func NewForceGraph(id string, props ForceGraphProps) *ForceGraph
```

NewForceGraph crée un élément de graphe. Les données initiales sont validées et mises en page lors de l’ajout de l’élément ; si elles ne sont pas valides, AddTree renvoie une erreur.

### ForceGraphProps

```go
type ForceGraphProps struct {
	Nodes       []ForceGraphNode
	Edges       []ForceGraphEdge
	Selected    string
	Label       string
	Description string
	NodeRadius  float64
	EdgeWidth   float64
	Colors      []color.NRGBA
	HideLabels  bool
	MinZoom     float64
	MaxZoom     float64
	OnSelect    func(string)
	OnActivate  func(string)
}
```

ForceGraphProps configure un graphe de relations. Label et Description servent respectivement de nom de groupe accessible et d’instructions accessibles. Colors permet de remplacer la palette de couleurs du thème utilisée pour les groupes. HideLabels masque les libellés des nœuds tout en conservant leur nom accessible et les libellés affichés au survol ou lors de la sélection.

Pointeur : faites glisser un espace vide pour déplacer le graphe ; utilisez la molette au-dessus du graphe pour zoomer autour du pointeur ; cliquez sur un nœud pour le sélectionner. Clavier : les touches fléchées déplacent la sélection vers le nœud le plus proche dans la direction choisie, Début et Fin permettent d’atteindre une extrémité, Entrée et Espace activent le nœud sélectionné, et Échap efface la sélection ou réinitialise la vue.

### ForceGraphNode

```go
type ForceGraphNode struct {
	ID, Label, Group string
	Color            color.NRGBA
	Radius           float64
}
```

ForceGraphNode représente un nœud appartenant à l’application. ID doit être non vide et unique. Par défaut, Label prend la valeur de ID. Group sélectionne une couleur dans la palette ; Color la remplace. Radius est exprimé en unités de disposition sans mise à l’échelle (0 utilise ForceGraphProps.NodeRadius).

### ForceGraphEdge

```go
type ForceGraphEdge struct {
	ID, From, To, Label string
	Weight              float64
	Color               color.NRGBA
	Width               float64
}
```

ForceGraphEdge relie deux ID de nœuds. ID et Label sont facultatifs. Weight met à l’échelle la force du ressort (0 utilise 1) ; Width remplace la largeur du trait de l’arête.

### ForceGraph

```go
type ForceGraph struct {
	Element Element
	// contains filtered or unexported fields
}
```

ForceGraph conserve un composant de graphe et ses méthodes de contrôle. Toutes les méthodes doivent être appelées dans la goroutine de l’interface utilisateur. Element monte le graphe dans une disposition normale.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewForceGraph` avec l’un des noms ci-dessus.
