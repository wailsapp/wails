---
title: "Grille virtuelle"
description: "Une grille virtuelle affiche de nombreuses cartes de taille identique sur autant de colonnes que l’espace le permet, puis les redispose lorsque la fenêtre est redimensionnée. Comme la liste virtuelle, elle ne dessine que les cartes visibles à l’écran, si bien qu’une collection de plusieurs milliers d’éléments reste fluide."
slug: "experimental/fluidui/reference/components/virtual-grid"
sourcePath: "experimental/fluidui/reference/components/virtual-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/virtual-grid-dark.webp?theme=dark" alt="Une grille de cartes photo, chacune avec un aperçu coloré et un nom de fichier, dont une carte est sélectionnée, avec en dessous une ligne indiquant laquelle" width="827" height="516">
<img src="/assets/fluidui/reference/virtual-grid-light.webp?theme=light" alt="Une grille de cartes photo, chacune avec un aperçu coloré et un nom de fichier, dont une carte est sélectionnée, avec en dessous une ligne indiquant laquelle" width="827" height="516">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func virtualGridExample() fluidui.Element {
	status := fluidui.NewText("Choose a photo", fluidui.TextProps{})
	var photos []fluidui.GridItem
	for i := range 5000 {
		photos = append(photos, fluidui.GridItem{ID: fmt.Sprintf("IMG_%04d", i+1)})
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewVirtualGrid(fluidui.VirtualGridOptions{
			Items:        photos,
			MinItemWidth: 120,
			ItemHeight:   90,
			Gap:          10,
			Label:        "Photos",
			Flex:         &fluidui.FlexStyle{Height: fluidui.Px(300)},
			// Paint draws one card. The grid fits as many columns as the width allows.
			Paint: func(r *fluidui.Renderer, item fluidui.GridItem, index int, b fluidui.Rect, s fluidui.GridItemState) {
				fill := r.Theme.Card
				if s.Selected {
					fill = r.Theme.Accent
				}
				r.Fill(b, 8, fill)
				r.Border(b, 8, 1, r.Theme.Border)
				swatch := fluidui.Rect{X: b.X + 8, Y: b.Y + 8, W: b.W - 16, H: b.H - 38}
				r.Fill(swatch, 4, r.Theme.Chart[index%len(r.Theme.Chart)])
				r.Text(fluidui.Rect{X: b.X + 8, Y: b.Y + b.H - 26, W: b.W - 16, H: 20}, item.ID, 12, 500, r.Theme.Foreground, false)
			},
			OnSelect: func(id string) { status.Widget.Text = "Selected " + id },
		}),
		status)
}
```

## API

### NewVirtualGrid

```go
func NewVirtualGrid(o VirtualGridOptions) Element
```

NewVirtualGrid est une grille adaptative qui ne dessine que les cartes visibles. Options.ID est remplacé par id. Utilisez Into pour accéder à son \*VirtualGrid.

### VirtualGridOptions

```go
type VirtualGridOptions struct {
	ID, Parent string
	// AccessibleLabel names each painted item; IDs are the fallback.
	AccessibleLabel func(item GridItem, index int) string
	Bounds          Rect
	Flex            *FlexStyle
	// MinItemWidth (180), ItemHeight (140) and Gap (12) are logical pixels.
	// The column count is the most columns of at least MinItemWidth that fit,
	// with the row width shared equally between them.
	MinItemWidth, ItemHeight, Gap float64
	// FixedItemSize keeps intentional image/pixel-card dimensions unchanged.
	FixedItemSize bool
	Items         []GridItem
	// Paint draws one card into b. It must only paint: no UI mutation.
	Paint func(r *Renderer, item GridItem, index int, b Rect, s GridItemState)
	// Background paints the viewport behind the cards (optional).
	Background func(r *Renderer, b Rect)
	// Empty is painted centred when there are no items ("No items").
	Empty string
	// OnSelect reports a card the user selected by pointer or keyboard,
	// OnActivate a card the user pressed Enter on or double-clicked, OnHover
	// the card under the pointer ("" when it leaves the cards).
	OnSelect, OnActivate, OnHover func(id string)
	// OnPress sees a primary press on a card before selection, with the
	// pointer relative to that card; return true to consume it (no selection,
	// no activation): a checkbox or a button inside the card.
	OnPress func(id string, x, y float64) bool
	// OnKey sees keys for the focused card before the grid's own navigation;
	// return true to consume the key.
	OnKey func(id string, key Key, mods Modifiers) bool
	// FontFamily scopes the card painter's text (MonospaceFont for code).
	FontFamily FontFamily
	// Label names the grid for accessibility adapters.
	Label string
}
```

VirtualGridOptions configure une grille adaptative qui ne dessine que les lignes présentes dans sa zone d’affichage. Les cartes sont de taille identique, se répartissent en colonnes à mesure que la zone d’affichage est redimensionnée et sont référencées par un ID d’élément stable. L’application conserve les données et dessine une seule carte à la fois, de sorte qu’une collection de cent mille cartes ne coûte pas plus que sa zone d’affichage.

### GridItem

```go
type GridItem struct {
	ID   string
	Data any
}
```

GridItem représente une carte d’une VirtualGrid. ID doit être unique et non vide : il constitue l’identité stable de l’élément au fil des mises à jour. Ainsi, le remplacement ou la réorganisation de la collection conserve la sélection et le focus sur la même carte. Les données sont opaques pour la grille ; le rappel Paint de l’application peut les utiliser pour effectuer le rendu de la carte.

### GridItemState

```go
type GridItemState struct {
	Selected, Hovered, Focused bool
}
```

GridItemState contient les informations transmises au moteur de rendu d’une carte à propos de celle-ci.

### UI.AddVirtualGrid

```go
func (ui *UI) AddVirtualGrid(o VirtualGridOptions) (*VirtualGrid, error)
```

AddVirtualGrid ajoute une grille de cartes adaptative et virtualisée.

### VirtualGrid

```go
type VirtualGrid struct {
	// contains filtered or unexported fields
}
```

VirtualGrid est une grille de cartes uniformes, à sélection unique et navigable au clavier, dont le rendu s’effectue à la demande. Les colonnes se redisposent en fonction de la zone d’affichage. Toutes les méthodes doivent être exécutées dans la goroutine de l’interface utilisateur.

Clavier : les touches fléchées permettent de se déplacer dans la grille (Gauche/Droite d’une carte, Haut/Bas d’une ligne), Début/Fin accèdent à la première et à la dernière carte, Page précédente/Page suivante se déplacent d’une hauteur de zone d’affichage exprimée en lignes, Entrée active et Espace sélectionne.

#### Méthodes

```go
func (g *VirtualGrid) Columns() int
```

```go
func (g *VirtualGrid) Count() int
```

```go
func (g *VirtualGrid) Focused() string
```

```go
func (g *VirtualGrid) Hovered() string
```

```go
func (g *VirtualGrid) IDAt(x, y float64) string
```

IDAt renvoie la carte située sous un point exprimé dans les coordonnées de la fenêtre ("" s’il n’y en a aucune).

```go
func (g *VirtualGrid) ItemBounds(id string) Rect
```

ItemBounds renvoie le rectangle d’une carte dans la zone d’affichage (vide si la carte se trouve en dehors de celle-ci).

```go
func (g *VirtualGrid) Reveal(id string)
```

Reveal fait défiler la vue pour amener une carte dans la zone d’affichage.

```go
func (g *VirtualGrid) Root() *Widget
```

```go
func (g *VirtualGrid) Select(id string)
```

Select sélectionne une carte par son ID et l’affiche dans la zone d’affichage ; "" efface la sélection. Cette méthode n’appelle pas OnSelect.

```go
func (g *VirtualGrid) Selected() string
```

```go
func (g *VirtualGrid) SetItems(items []GridItem) error
```

SetItems remplace la collection tout en conservant la sélection, le focus et le survol lorsque leurs ID existent encore. Cette méthode n’appelle aucun rappel. Des ID non valides ou en double laissent la grille inchangée et renvoient une erreur.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVirtualGrid` avec n’importe lequel des noms ci-dessus.
