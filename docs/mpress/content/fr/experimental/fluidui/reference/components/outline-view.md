---
title: "Vue hiérarchique"
description: "Une vue hiérarchique affiche une grande arborescence dont vous fournissez les nœuds à la demande, par exemple les éléments d’un document. Les nœuds fermés affichent un résumé et les nœuds ouverts leur ligne de fermeture."
slug: "experimental/fluidui/reference/components/outline-view"
sourcePath: "experimental/fluidui/reference/components/outline-view.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/outline-view-dark.webp?theme=dark" alt="Vue hiérarchique d’un document HTML dans laquelle html, body et main sont ouverts, chaque élément est représenté sous forme de balise et une ligne en dessous indique l’élément sélectionné" width="417" height="237">
<img src="/assets/fluidui/reference/outline-view-light.webp?theme=light" alt="Vue hiérarchique d’un document HTML dans laquelle html, body et main sont ouverts, chaque élément est représenté sous forme de balise et une ligne en dessous indique l’élément sélectionné" width="417" height="237">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
// outlineSource serves the nodes of a small document to an OutlineView.
type outlineSource struct{ children map[string][]string }

func (s outlineSource) Children(id string) []string { return s.children[id] }

func (s outlineSource) Parent(id string) string {
	for parent, kids := range s.children {
		for _, kid := range kids {
			if kid == id {
				return parent
			}
		}
	}
	return ""
}

func (s outlineSource) Row(id string) fluidui.OutlineRow {
	return fluidui.OutlineRow{Text: "<" + id + ">", Close: "</" + id + ">", Summary: "…", Expandable: len(s.children[id]) > 0}
}

func outlineViewExample() fluidui.Element {
	status := fluidui.NewText("Choose an element", fluidui.TextProps{})
	// An outline asks its source for children only when a node is opened.
	source := outlineSource{children: map[string][]string{
		"":     {"html"},
		"html": {"head", "body"},
		"head": {"title", "style"},
		"body": {"header", "main", "footer"},
		"main": {"h1", "p"},
	}}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewOutlineView(fluidui.OutlineViewOptions{
			Source:   source,
			Expanded: []string{"html", "body"},
			Flex:     &fluidui.FlexStyle{Width: fluidui.Px(260), Height: fluidui.Px(104)},
			OnSelect: func(id string) { status.Widget.Text = "Selected <" + id + ">" },
		}),
		status)
}
```

## API

### NewOutlineView

```go
func NewOutlineView(o OutlineViewOptions) Element
```

NewOutlineView est une arborescence des nœuds d’un document, lus depuis sa Source à mesure que les lignes deviennent visibles, ce qui garantit sa rapidité quel que soit leur nombre. Options.ID est remplacé par id. Utilisez Into pour accéder à son \*OutlineView.

### OutlineViewOptions

```go
type OutlineViewOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Source     OutlineSource
	// RowHeight (20), Indent (14) and FontSize (12) in logical pixels.
	RowHeight, Indent, FontSize float64
	Expanded                    []string
	OnSelect, OnActivate        func(id string)
	OnHover                     func(id string) // "" when the pointer leaves the rows
	OnExpand                    func(id string, expanded bool)
}
```

### OutlineSource

```go
type OutlineSource interface {
	Children(id string) []string // the children of id; of the roots for ""
	Parent(id string) string     // "" for a root
	Row(id string) OutlineRow
}
```

OutlineSource fournit à la demande les nœuds d’une vue hiérarchique, à partir d’identifiants stables. Les enfants ne sont demandés que lorsqu’un nœud est développé, de sorte que le coût d’une grande arborescence dépend uniquement de ce qui est ouvert.

### OutlineRow

```go
type OutlineRow struct {
	Text  string
	Spans []TextSpan
	// Close is the row painted after the children while the node is expanded
	// (a closing tag); "" for none. Summary is painted after Text, muted,
	// while the node is collapsed ("…</div>").
	Close      string
	CloseSpans []TextSpan
	Summary    string
	Expandable bool
}
```

OutlineRow décrit ce qu’une vue hiérarchique affiche pour un nœud.

### UI.AddOutlineView

```go
func (ui *UI) AddOutlineView(o OutlineViewOptions) (*OutlineView, error)
```

AddOutlineView ajoute une vue hiérarchique à l’interface utilisateur, comme le font NewOutlineView et AddTree.

### OutlineView

```go
type OutlineView struct {
	// contains filtered or unexported fields
}
```

OutlineView est une arborescence virtualisée dont les lignes sont composées de segments colorés de texte à chasse fixe, avec des lignes de fermeture et des résumés pour les nœuds repliés, comme lorsqu’un inspecteur de balisage affiche un document. Toutes les méthodes doivent être appelées dans la goroutine de l’interface utilisateur.

#### Méthodes

```go
func (t *OutlineView) ExpandAll(id string, depth int)
```

ExpandAll ouvre un nœud et ses descendants jusqu’à depth niveaux de profondeur (0 : uniquement le nœud), sans invoquer OnExpand.

```go
func (t *OutlineView) Expanded() []string
```

Expanded répertorie les nœuds ouverts, sans ordre particulier.

```go
func (t *OutlineView) Hovered() string
```

```go
func (t *OutlineView) IsExpanded(id string) bool
```

```go
func (t *OutlineView) Refresh()
```

Refresh relit la source tout en conservant l’état de développement et la sélection par identifiant.

```go
func (t *OutlineView) Reveal(id string)
```

Reveal ouvre les ancêtres d’un nœud et fait défiler sa ligne jusqu’à ce qu’elle soit visible, sans modifier la sélection.

```go
func (t *OutlineView) Root() *Widget
```

```go
func (t *OutlineView) RowBounds(id string) Rect
```

RowBounds est le rectangle de la ligne d’un nœud dans la zone d’affichage.

```go
func (t *OutlineView) RowID(index int) string
```

RowID renvoie le nœud correspondant à l’indice de ligne (une ligne de fermeture renvoie son nœud).

```go
func (t *OutlineView) Select(id string)
```

Select révèle un nœud en ouvrant ses ancêtres, puis le sélectionne sans invoquer OnSelect ; "" efface la sélection.

```go
func (t *OutlineView) Selected() string
```

Selected est l’identifiant du nœud sélectionné ("" s’il n’y en a aucun) ; Hovered est celui du nœud sous le pointeur.

```go
func (t *OutlineView) SetExpanded(id string, expanded bool)
```

SetExpanded ouvre ou ferme un nœud sans invoquer OnExpand.

```go
func (t *OutlineView) SetHighlights(ids []string)
```

SetHighlights marque les nœuds (résultats de recherche) en teintant leur ligne.

```go
func (t *OutlineView) SetSource(src OutlineSource)
```

SetSource remplace la source des nœuds et reconstruit les lignes ; l’état de développement et la sélection sont conservés pour les identifiants toujours présents dans la nouvelle source.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewOutlineView` avec n’importe lequel des noms ci-dessus.
