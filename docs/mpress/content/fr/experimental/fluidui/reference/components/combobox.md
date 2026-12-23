---
title: "Zone de liste modifiable"
description: "Une zone de liste modifiable est un champ de saisie accompagné d’une liste de suggestions qui se réduit à mesure que l’utilisateur saisit du texte. Elle convient aux longues listes et permet d’effacer le choix."
slug: "experimental/fluidui/reference/components/combobox"
sourcePath: "experimental/fluidui/reference/components/combobox.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/combobox-dark.webp?theme=dark" alt="Une zone de liste modifiable avec le texte indicatif Rechercher un framework et sa liste ouverte en dessous, affichant Wails, Gio, Ebitengine et Fyne" width="487" height="315">
<img src="/assets/fluidui/reference/combobox-light.webp?theme=light" alt="Une zone de liste modifiable avec le texte indicatif Rechercher un framework et sa liste ouverte en dessous, affichant Wails, Gio, Ebitengine et Fyne" width="487" height="315">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func comboboxExample() fluidui.Element {
	status := fluidui.NewText("Search a framework", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(300)},
		fluidui.NewCombobox(fluidui.ComboboxProps{
			Placeholder: "Search a framework",
			Options: fluidui.ComboboxOptions{
				ShowClear:     true,
				AutoHighlight: true,
				Options: []fluidui.ComboboxOption{
					{Value: "wails", Text: "Wails"},
					{Value: "gio", Text: "Gio"},
					{Value: "ebiten", Text: "Ebitengine"},
					{Value: "fyne", Text: "Fyne"},
				},
			},
			OnChange: func(choice fluidui.ComboboxSelection) { status.Widget.Text = "Selected: " + choice.Text },
		}).ID("framework"),
		status)
}
```

## API

### NewCombobox

```go
func NewCombobox(props ComboboxProps) Element
```

### ComboboxProps

```go
type ComboboxProps struct {
	Options            ComboboxOptions
	Placeholder        string
	Disabled, Invalid  bool
	OnChange, OnCommit func(ComboboxSelection)
	OnQueryChange      func(string)
	OnOpenChange       func(bool)
}
```

### ComboboxOptions

```go
type ComboboxOptions struct {
	Options                    []ComboboxOption
	Selected, Query, EmptyText string
	ShowClear, AutoHighlight   bool
	DisableLoop                bool
	MaxHeight                  float64
	Filter                     func(ComboboxOption, string) bool
	// contains filtered or unexported fields
}
```

ComboboxOptions configure une zone de liste modifiable à sélection unique. Selected est une Value validée, tandis que Query est le libellé modifiable. L’identifiant généré ID+"::input" prend en charge la sélection de texte habituelle, l’historique des modifications et le presse-papiers. Après Add, utilisez les méthodes de définition au lieu d’affecter directement Selected ou Query.

Le filtrage conserve l’ordre des options et recherche, sans tenir compte de la casse, les sous-chaînes dans les libellés et les Keywords. Filter peut fournir une correspondance adaptée aux paramètres régionaux ou appliquer une autre politique ; le comportement par défaut ne reproduit pas les règles régionales d’Intl.Collator. MaxHeight limite la hauteur de la liste déroulante (348 pixels logiques par défaut). AutoHighlight met en surbrillance le premier résultat activé pendant la saisie ; sinon, seuls les touches fléchées et les mouvements du pointeur mettent les résultats en surbrillance. Par défaut, la navigation revient au début après le dernier élément, et inversement.

### ComboboxOption

```go
type ComboboxOption struct {
	Value, Text string
	Icons       IconSlots
	Disabled    bool
	Keywords    []string
}
```

ComboboxOption représente un choix unique. Value doit être non vide et unique ; Text prend la valeur de Value par défaut. Les choix désactivés restent visibles, mais ne peuvent pas être sélectionnés.

### ComboboxSelection

```go
type ComboboxSelection struct{ Value, Text string }
```

ComboboxSelection est un instantané immuable du choix validé. Les deux champs sont vides après l’effacement ; les résultats mis en surbrillance ne constituent pas des sélections.

### UI.OpenCombobox

```go
func (ui *UI) OpenCombobox(id string) error
```

OpenCombobox ouvre la liste ancrée tout en conservant le focus clavier dans son champ de saisie.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCombobox` avec l’un des noms ci-dessus.
