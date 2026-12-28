---
title: "Liste virtuelle"
description: "Une liste virtuelle permet de parcourir une très longue liste de lignes. Vous conservez les données et affichez une ligne à la fois ; seules les lignes visibles à l’écran sont affichées, si bien que cent mille lignes ne coûtent pas plus qu’une douzaine."
slug: "experimental/fluidui/reference/components/virtual-list"
sourcePath: "experimental/fluidui/reference/components/virtual-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/virtual-list-dark.webp?theme=dark" alt="Une liste déroulante de lignes de journal numérotées dans une police à chasse fixe, avec en dessous une ligne indiquant laquelle" width="826" height="427">
<img src="/assets/fluidui/reference/virtual-list-light.webp?theme=light" alt="Une liste déroulante de lignes de journal numérotées dans une police à chasse fixe, avec en dessous une ligne indiquant laquelle" width="826" height="427">
</figure>

## Exemple

Voici le code qui a produit l’illustration ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func virtualListExample() fluidui.Element {
	status := fluidui.NewText("Choose a line", fluidui.TextProps{})
	const count = 100000
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewVirtualList(fluidui.VirtualListOptions{
			Count:      count,
			RowHeight:  24,
			FontFamily: fluidui.MonospaceFont,
			Flex:       &fluidui.FlexStyle{Height: fluidui.Px(240)},
			// Paint draws one row. Only the rows on screen are ever painted.
			Paint: func(r *fluidui.Renderer, index int, b fluidui.Rect, s fluidui.VirtualRowState) {
				if s.Selected {
					r.Fill(b, 4, r.Theme.Accent)
				} else if s.Hovered {
					r.Fill(b, 4, r.Theme.Secondary)
				}
				line := fluidui.Rect{X: b.X + 10, Y: b.Y, W: b.W - 20, H: b.H}
				r.Text(line, fmt.Sprintf("%06d  request handled in %d ms", index+1, 3+index%40), 13, 400, r.Theme.Foreground, false)
			},
			OnSelect: func(index int) { status.Widget.Text = fmt.Sprintf("Line %d of %d", index+1, count) },
		}).ID("log"),
		status)
}
```

## API

### NewVirtualList

```go
func NewVirtualList(o VirtualListOptions) Element
```

NewVirtualList affiche uniquement les lignes visibles d’une longue liste. Options.ID est remplacé par id. Utilisez Into pour accéder à son \*VirtualList.

### VirtualListOptions

```go
type VirtualListOptions struct {
	ID, Parent string
	// AccessibleLabel names each painted row without inspecting pixels.
	AccessibleLabel func(index int) string
	Bounds          Rect
	Flex            *FlexStyle
	RowHeight       float64 // defaults to 22 logical pixels, following text scale
	FixedRowHeight  bool    // keep row height independent of accessibility text scale
	Count           int
	// Paint draws row index into b. It must only paint: no UI mutation.
	Paint func(r *Renderer, index int, b Rect, s VirtualRowState)
	// Background paints the viewport behind the rows (optional).
	Background func(r *Renderer, b Rect)
	// OnSelect reports a row the user selected by pointer or keyboard,
	// OnActivate a row the user pressed Enter on or double-clicked, OnHover
	// the row under the pointer (-1 when it leaves the rows).
	OnSelect, OnActivate, OnHover func(index int)
	// OnPress sees a primary press on a row before selection, with the pointer
	// in window coordinates; return true to consume it (no selection, no
	// activation): a checkbox or a swatch inside the row.
	OnPress func(index int, x, y float64) bool
	// OnKey sees keys for the focused row before the list's own navigation;
	// return true to consume the key.
	OnKey func(index int, key Key, mods Modifiers) bool
	// FontFamily scopes the row painter's text (MonospaceFont for code).
	FontFamily FontFamily
}
```

VirtualListOptions configure une liste qui affiche uniquement ses lignes visibles. Les lignes sont référencées par leur indice ; l’application conserve les données et la fonction d’affichage dessine une ligne à la fois, si bien qu’une liste de cent mille lignes ne coûte pas plus que sa zone d’affichage.

### VirtualRowState

```go
type VirtualRowState struct {
	Selected, Hovered, Focused bool
}
```

VirtualRowState contient les informations transmises à la fonction d’affichage d’une ligne au sujet de celle-ci.

### UI.AddVirtualList

```go
func (ui *UI) AddVirtualList(o VirtualListOptions) (*VirtualList, error)
```

### VirtualList

```go
type VirtualList struct {
	// contains filtered or unexported fields
}
```

VirtualList est une liste à sélection unique composée de lignes uniformes, navigable au clavier et affichée à la demande. Toutes les méthodes doivent être exécutées dans la goroutine de l’interface utilisateur.

#### Méthodes

```go
func (l *VirtualList) Count() int
```

```go
func (l *VirtualList) Focused() int
```

```go
func (l *VirtualList) Hovered() int
```

```go
func (l *VirtualList) Reveal(index int)
```

Reveal fait défiler la liste pour amener une ligne dans la zone d’affichage.

```go
func (l *VirtualList) Root() *Widget
```

```go
func (l *VirtualList) RowAt(x, y float64) int
```

RowAt renvoie la ligne située sous un point exprimé dans les coordonnées de la fenêtre, ou -1 s’il n’y en a aucune.

```go
func (l *VirtualList) RowBounds(index int) Rect
```

RowBounds renvoie le rectangle d’une ligne dans la zone d’affichage ; ce rectangle est vide si la ligne se trouve hors de celle-ci.

```go
func (l *VirtualList) Select(index int)
```

Select sélectionne et révèle une ligne (-1 efface la sélection) sans appeler OnSelect.

```go
func (l *VirtualList) Selected() int
```

```go
func (l *VirtualList) SetCount(count int)
```

SetCount modifie le nombre de lignes tout en conservant la sélection si elle existe encore. Cette méthode n’appelle aucune fonction de rappel.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVirtualList` avec l’un des noms ci-dessus.
