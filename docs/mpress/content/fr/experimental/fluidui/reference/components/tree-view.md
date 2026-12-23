---
title: "Vue arborescente"
description: "Une vue arborescente affiche une hiérarchie, telle qu’un dossier de fichiers. Les branches s’ouvrent et se ferment à l’aide d’une flèche ou du clavier, et chaque ligne peut comporter une icône, un détail discret et des badges."
slug: "experimental/fluidui/reference/components/tree-view"
sourcePath: "experimental/fluidui/reference/components/tree-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tree-view-dark.webp?theme=dark" alt="Arborescence d’un projet Go avec les dossiers cmd et internal ouverts, des icônes de fichiers, la taille de chaque fichier après son nom et le fichier serveur sélectionné" width="808" height="389">
<img src="/assets/fluidui/reference/tree-view-light.webp?theme=light" alt="Arborescence d’un projet Go avec les dossiers cmd et internal ouverts, des icônes de fichiers, la taille de chaque fichier après son nom et le fichier serveur sélectionné" width="808" height="389">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func treeViewExample() fluidui.Element {
	status := fluidui.NewText("Choose a file", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewTreeView(fluidui.TreeViewOptions{
			Nodes: []fluidui.TreeNode{
				{ID: "cmd", Text: "cmd", Branch: true, Icon: lucide.Folder},
				{ID: "main", Parent: "cmd", Text: "main.go", Icon: lucide.File, Detail: "1.2 kB"},
				{ID: "internal", Text: "internal", Branch: true, Icon: lucide.Folder},
				{ID: "server", Parent: "internal", Text: "server.go", Icon: lucide.File, Detail: "4.8 kB"},
				{ID: "server-test", Parent: "internal", Text: "server_test.go", Icon: lucide.File, Detail: "2.1 kB"},
				{ID: "mod", Text: "go.mod", Icon: lucide.File, Detail: "312 B"},
				{ID: "readme", Text: "README.md", Icon: lucide.File, Detail: "1.8 kB"},
			},
			Expanded: []string{"cmd", "internal"},
			Selected: "server",
			Guides:   true,
			Flex:     &fluidui.FlexStyle{Height: fluidui.Px(220)},
			OnSelect: func(id string) { status.Widget.Text = "Selected " + id },
		}),
		status)
}
```

## API

### NewTreeView

```go
func NewTreeView(options TreeViewOptions) Element
```

NewTreeView est une arborescence dépliable. Options.ID est remplacé par id. Utilisez Into pour accéder à son \*TreeView.

### TreeViewOptions

```go
type TreeViewOptions struct {
	ID, Parent     string
	Bounds         Rect
	Flex           *FlexStyle
	Nodes          []TreeNode
	Selected       string
	Expanded       []string
	RowHeight      float64 // Defaults to 30 logical pixels, following text scale.
	FixedRowHeight bool    // keep an intentional fixed row height
	Indent         float64 // Each level's indent. Defaults to 18.
	TextSize       float64 // Defaults to 14.
	Guides         bool    // Draws lines connecting parents to their children.
	// ManualPress leaves selecting a pressed row to the owner, who has Widget.OnPointer
	// on Root, RowAt and SetMarked for selections of several rows or dragging them. The
	// disclosure arrows and the keyboard work as before.
	ManualPress bool
	RowTooltip  func(id string) string // what hovering a row says
	OnSelect    func(string)
	OnActivate  func(string)
	OnExpand    func(TreeExpansion)
}
```

### TreeNode

```go
type TreeNode struct {
	ID, Parent, Text string
	Branch, Disabled bool
	Icon             lucide.Icon   // shown before the text
	Detail           string        // quieter text after it, cut first when a row is short
	Badges           []lucide.Icon // at the row's end, for what state a node is in
	Muted            bool          // drawn quietly, without being disabled
}
```

TreeNode utilise des ID stables et des ID de parents plutôt que des pointeurs. Les éléments de même niveau conservent leur ordre d’entrée. Branch permet de déplier un nœud vide avant le chargement de ses enfants. Les nœuds désactivés restent visibles, mais l’utilisateur ne peut ni les sélectionner ni les déplier.

### TreeExpansion

```go
type TreeExpansion struct {
	ID       string
	Expanded bool
}
```

### UI.AddTreeView

```go
func (ui *UI) AddTreeView(options TreeViewOptions) (*TreeView, error)
```

### TreeView

```go
type TreeView struct {
	// contains filtered or unexported fields
}
```

TreeView est une arborescence à sélection unique comportant un seul point d’arrêt pour la touche de tabulation. Elle ne dessine que les lignes de la zone d’affichage, indépendamment du nombre de nœuds. Toutes les méthodes doivent s’exécuter dans la goroutine de l’interface utilisateur. Chargez les enfants ailleurs, puis publiez-les avec SetNodes.

#### Méthodes

```go
func (t *TreeView) Root() *Widget
```

```go
func (t *TreeView) RowAt(x, y float64) (string, bool)
```

RowAt trouve la ligne située sous un point exprimé dans les coordonnées de l’interface utilisateur.

```go
func (t *TreeView) RowBounds(id string) (Rect, bool)
```

RowBounds indique l’emplacement d’une ligne dans les coordonnées de l’interface utilisateur, qu’elle se trouve ou non dans la zone actuellement visible après défilement. Il renvoie false pour une ligne située dans une branche fermée.

```go
func (t *TreeView) Select(id string) error
```

Select révèle un nœud et le sélectionne sans appeler OnSelect. Une valeur vide efface la sélection. Les ancêtres s’ouvrent silencieusement ; OnExpand ne signale que les actions de l’utilisateur.

```go
func (t *TreeView) SetDrop(drop TreeDrop)
```

SetDrop indique où aboutirait un glisser-déposer. La valeur zéro n’affiche rien.

```go
func (t *TreeView) SetExpanded(id string, expanded bool) error
```

SetExpanded modifie une branche sans appeler OnExpand. La réduction conserve la sélection tout en déplaçant le focus clavier masqué vers l’ancêtre visible le plus proche.

```go
func (t *TreeView) SetMarked(ids []string)
```

SetMarked dessine également ces lignes comme sélectionnées afin de représenter une sélection multiple. L’arborescence ne les choisit pas : Selected reste l’unique ligne à partir de laquelle le clavier déplace la sélection.

```go
func (t *TreeView) SetNodes(input []TreeNode) error
```

SetNodes remplace atomiquement la forêt tout en conservant, dans la mesure du possible, la sélection et l’état de dépliage selon les ID. Une entrée non valide laisse l’arborescence actuelle inchangée. Cette méthode n’appelle aucun rappel d’action. L’entrée est copiée.

```go
func (t *TreeView) SetTree(input []TreeNode, expanded []string) error
```

SetTree remplace en une seule étape les nœuds et les branches ouvertes, sans appeler OnExpand. Toute branche absente de expanded est fermée.

```go
func (t *TreeView) State() TreeViewState
```


Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTreeView` avec l’un des noms ci-dessus.
