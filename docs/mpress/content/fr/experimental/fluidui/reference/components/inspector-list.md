---
title: "Liste d’inspection"
description: "Une liste d’inspection affiche des valeurs nommées à la manière des outils de développement d’un navigateur. Les lignes peuvent comporter une case à cocher pour les désactiver, un échantillon de couleur, une valeur barrée et une source à droite."
slug: "experimental/fluidui/reference/components/inspector-list"
sourcePath: "experimental/fluidui/reference/components/inspector-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/inspector-list-dark.webp?theme=dark" alt="Une liste de déclarations CSS pour button.primary, chacune avec une case à cocher, un nom, une valeur et une ligne source, dont une couleur accompagnée d’un échantillon bleu et une déclaration barrée" width="794" height="211">
<img src="/assets/fluidui/reference/inspector-list-light.webp?theme=light" alt="Une liste de déclarations CSS pour button.primary, chacune avec une case à cocher, un nom, une valeur et une ligne source, dont une couleur accompagnée d’un échantillon bleu et une déclaration barrée" width="794" height="211">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func inspectorListExample() fluidui.Element {
	ink := fluidui.RGB(0x2563eb)
	return fluidui.NewInspectorList(fluidui.InspectorListOptions{
		NameWidth: 120,
		Flex:      &fluidui.FlexStyle{Height: fluidui.Px(140)},
		Rows: []fluidui.InspectorRow{
			{ID: "selector", Kind: fluidui.InspectorValue, Plain: true, Name: "button.primary {"},
			{ID: "display", Name: "display", Value: "flex", Checkable: true, Checked: true, Trailing: "app.css:12"},
			{ID: "padding", Name: "padding", Value: "8px 16px", Checkable: true, Checked: true, Trailing: "app.css:13"},
			{ID: "color", Name: "color", Value: "#2563eb", Swatch: &ink, Checkable: true, Checked: true, Trailing: "app.css:14"},
			{ID: "border", Name: "border", Value: "1px solid", Checkable: true, Strike: true, Trailing: "app.css:15"},
			{ID: "end", Plain: true, Name: "}"},
		},
	})
}
```

## API

### NewInspectorList

```go
func NewInspectorList(o InspectorListOptions) Element
```

NewInspectorList est une liste de noms et de valeurs, semblable à celle qu’utilise un inspecteur pour afficher les propriétés de l’élément sélectionné : ses lignes peuvent être désactivées, développées, colorées ou associées à des actions. Options.ID est remplacé par id. Utilisez Into pour accéder à son \*InspectorList.

### InspectorListOptions

```go
type InspectorListOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Rows       []InspectorRow
	// RowHeight (20) and FontSize (12) in logical pixels.
	RowHeight, FontSize float64
	// FontFamily defaults to monospace for inspector compatibility.
	FontFamily FontFamily
	// NameWidth aligns values in a column when nonzero.
	NameWidth                     float64
	OnSelect, OnActivate, OnHover func(id string)
	// OnToggle reports a press on a row's checkbox, with the state it asks for;
	// OnSwatch a press on its colour swatch, with the swatch's rectangle.
	OnToggle func(id string, checked bool)
	OnSwatch func(id string, swatch Rect)
	// OnExpand reports a press on an expandable row's disclosure triangle.
	OnExpand func(id string)
	// OnAction reports a press on a row's Action button.
	OnAction func(id string)
	// OnKey sees keys for the selected row before the list's own navigation;
	// return true to consume one (Left and Right to close and open a row).
	OnKey func(id string, key Key, mods Modifiers) bool
}
```

### InspectorRow

```go
type InspectorRow struct {
	ID         string
	Kind       InspectorRowKind
	Name       string
	Value      string
	ValueSpans []TextSpan
	// Trailing is painted right-aligned and muted (a source, a count).
	Trailing string
	// Strike crosses the declaration out; Muted dims it; Important marks it.
	Strike, Muted, Important bool
	// Swatch paints a colour square before the value.
	Swatch *color.NRGBA
	// Checkable rows show a checkbox in the gutter on hover and selection, and
	// always when unchecked: a declaration that can be switched off.
	Checkable, Checked bool
	// Plain draws Name without the colon after it: a row that is not a property.
	Plain bool
	// FontFamily overrides the list's face for this row.
	FontFamily FontFamily
	// Color, when set, colours the row's text instead of the property colours.
	Color  *color.NRGBA
	Indent int
	// Action is a small button at the right end of the row (OnAction receives its press).
	Action string
	// Syntax colours Value as a JavaScript value would be: strings, numbers,
	// keywords, element tags and property names each in their own colour.
	Syntax bool
	// MutedName draws Name in the muted ink (an array index, a prototype).
	MutedName bool
	// Expandable rows show a disclosure triangle (Expanded: open).
	Expandable, Expanded bool
}
```

InspectorRow représente une ligne d’une liste de propriétés.

### InspectorRowKind

```go
type InspectorRowKind uint8
```

InspectorRowKind indique la nature d’une ligne de liste de propriétés.

```go
const (
	InspectorValue  InspectorRowKind = iota // Name: Value
	InspectorHeader                         // a section title, with an optional muted Value and Trailing text
	InspectorNote                           // one muted line (Name)
	InspectorSpacer                         // an empty row
)
```

### UI.AddInspectorList

```go
func (ui *UI) AddInspectorList(o InspectorListOptions) (*InspectorList, error)
```

AddInspectorList ajoute une liste d’inspection à l’interface utilisateur, comme le font NewInspectorList et AddTree.

### InspectorList

```go
type InspectorList struct {
	// contains filtered or unexported fields
}
```

InspectorList est une liste virtualisée de lignes nom/valeur comportant des en-têtes de section, des contrôles de développement et de réduction, des valeurs barrées et des échantillons de couleur : elle reprend la structure d’un volet de styles ou de valeurs calculées. Toutes les méthodes doivent être exécutées dans la goroutine de l’interface utilisateur.

#### Méthodes

```go
func (p *InspectorList) Hovered() string
```

```go
func (p *InspectorList) Reveal(id string)
```

Reveal fait défiler la liste pour afficher une ligne.

```go
func (p *InspectorList) Root() *Widget
```

```go
func (p *InspectorList) RowBounds(id string) Rect
```

RowBounds est le rectangle d’une ligne dans la fenêtre d’affichage (il est vide lorsque la ligne n’est pas affichée).

```go
func (p *InspectorList) Rows() []InspectorRow
```

```go
func (p *InspectorList) Select(id string)
```

Select sélectionne une ligne par son ID et fait défiler la liste pour l’afficher, sans appeler OnSelect.

```go
func (p *InspectorList) Selected() string
```

```go
func (p *InspectorList) SetRows(rows []InspectorRow)
```

SetRows remplace les lignes tout en conservant la sélection selon son ID.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInspectorList` avec l’un des noms ci-dessus.
