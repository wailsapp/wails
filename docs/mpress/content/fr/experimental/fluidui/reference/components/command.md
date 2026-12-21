---
title: "Commande"
description: "Une palette de commandes est un champ de recherche associé à une liste d’actions. La saisie filtre la liste, les touches fléchées permettent de la parcourir et la touche Entrée exécute l’action choisie."
slug: "experimental/fluidui/reference/components/command"
sourcePath: "experimental/fluidui/reference/components/command.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/command-dark.webp?theme=dark" alt="Une palette de commandes comprenant un champ de recherche qui affiche Saisissez une commande ou effectuez une recherche, ainsi que deux groupes d’actions, Fichier et Affichage, chaque action étant accompagnée de son raccourci clavier" width="644" height="567">
<img src="/assets/fluidui/reference/command-light.webp?theme=light" alt="Une palette de commandes comprenant un champ de recherche qui affiche Saisissez une commande ou effectuez une recherche, ainsi que deux groupes d’actions, Fichier et Affichage, chaque action étant accompagnée de son raccourci clavier" width="644" height="567">
</figure>

## Exemple

Voici le code qui a produit l’illustration ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func commandExample() fluidui.Element {
	status := fluidui.NewText("Type to search, Enter to run", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewCommand(fluidui.CommandProps{
			Options: fluidui.CommandOptions{
				Placeholder: "Type a command or search...",
				EmptyText:   "No results found.",
				Groups: []fluidui.CommandGroup{
					{ID: "file", Heading: "File"},
					{ID: "view", Heading: "View", SeparatorBefore: true},
				},
				Items: []fluidui.CommandItem{
					{ID: "new", Text: "New file", Group: "file", Shortcut: "Ctrl+N"},
					{ID: "open", Text: "Open folder", Group: "file", Shortcut: "Ctrl+O"},
					{ID: "save", Text: "Save all", Group: "file", Shortcut: "Ctrl+Shift+S"},
					{ID: "sidebar", Text: "Toggle sidebar", Group: "view", Shortcut: "Ctrl+B"},
					{ID: "zoom", Text: "Zoom in", Group: "view", Keywords: []string{"bigger"}},
				},
			},
			OnSelect: func(selection fluidui.CommandSelection) { status.Widget.Text = "Ran " + selection.Text },
		}).WithWidth(fluidui.Px(420)),
		status)
}
```

## API

### NewCommand

```go
func NewCommand(props CommandProps) Element
```

### CommandProps

```go
type CommandProps struct {
	Options  CommandOptions
	Disabled bool
	OnChange func(CommandState)
	OnSelect func(CommandSelection)
}
```

### CommandOptions

```go
type CommandOptions struct {
	Items                                       []CommandItem
	Groups                                      []CommandGroup
	Query, Selected, Placeholder, EmptyText     string
	Loop, DisableFiltering                      bool
	DisablePointerSelection, DisableVimBindings bool
	Filter                                      func(value, search string, keywords []string) float64
	// contains filtered or unexported fields
}
```

CommandOptions configure une liste d’actions dans laquelle il est possible d’effectuer une recherche. Son enfant InputKind généré, ID+"::input", détient le focus clavier et prend en charge les API habituelles d’édition de texte et de presse-papiers. Selected est l’ID d’un élément. Query et Selected peuvent être modifiés avec SetCommandQuery et SetCommandSelected. Filter renvoie un score positif en cas de correspondance (les scores les plus élevés sont classés en premier) ; nil utilise l’algorithme de notation approximative par défaut de cmdk. DisableFiltering affiche tous les éléments dans leur ordre de déclaration.

### CommandItem

```go
type CommandItem struct {
	ID, Text, Value, Group, Icon, Shortcut string
	Icons                                  IconSlots
	Keywords                               []string
	Disabled                               bool
	// PaintIcon draws custom content in the 16px icon slot. When present it
	// takes precedence over Icons.Leading and Icon and inherits clipping and opacity.
	PaintIcon func(*Renderer, Rect)
}
```

CommandItem est une action d’un menu de commandes. ID doit être unique dans son menu. Par défaut, Value prend la valeur de Text ; Keywords contient des alias de recherche supplémentaires. Group désigne l’ID d’un CommandGroup ou reste vide pour une action sans groupe. Shortcut est une indication visuelle, et non un raccourci clavier global enregistré automatiquement.

### CommandGroup

```go
type CommandGroup struct {
	ID, Heading     string
	SeparatorBefore bool
}
```

CommandGroup fournit un en-tête et, facultativement, un séparateur avant un groupe. En l’absence de requête, les groupes conservent leur ordre de déclaration ; pendant le filtrage, ils sont classés selon l’élément correspondant ayant obtenu le meilleur score. Les séparateurs sont masqués pendant le filtrage.

### CommandSelection

```go
type CommandSelection struct {
	ID, Value, Text, Query string
}
```

CommandSelection est émis avec Commit lorsque l’utilisateur appuie sur Entrée ou termine un clic sur un élément. Le simple fait de déplacer le résultat actif ou de modifier la requête n’exécute aucune action.

### CommandState

```go
type CommandState struct {
	Query, Selected string
	VisibleIDs      []string
}
```

CommandState est émis avec Change lorsque la requête ou le résultat actif change. VisibleIDs est une copie ordonnée selon l’affichage ; les résultats désactivés restent visibles.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCommand` avec l’un des noms ci-dessus.
