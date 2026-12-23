---
title: "Grille de pixels"
description: "Une grille de pixels est une grille zoomable de cellules colorées, destinée au pixel art, aux éditeurs de sprites et aux petits tableaux de valeurs. Les cellules restent nettes quel que soit le niveau de zoom, et l’application peut accepter ou refuser les modifications."
slug: "experimental/fluidui/reference/components/pixel-grid"
sourcePath: "experimental/fluidui/reference/components/pixel-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pixel-grid-dark.webp?theme=dark" alt="Une grille de cellules dans laquelle des cellules rouges forment un cœur, avec une ligne en dessous indiquant la ligne et la colonne qui se trouvent sous le pointeur" width="828" height="415">
<img src="/assets/fluidui/reference/pixel-grid-light.webp?theme=light" alt="Une grille de cellules dans laquelle des cellules rouges forment un cœur, avec une ligne en dessous indiquant la ligne et la colonne qui se trouvent sous le pointeur" width="828" height="415">
</figure>

## Exemple

Voici le code qui a dessiné l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func pixelGridExample() fluidui.Element {
	status := fluidui.NewText("Hover or choose a cell", fluidui.TextProps{})
	// A heart, one character a cell.
	art := []string{
		"..##..##..",
		".########.",
		".########.",
		".########.",
		"..######..",
		"...####...",
		"....##....",
	}
	cells := make([]fluidui.PixelGridCell, 0, len(art)*len(art[0]))
	for _, row := range art {
		for _, c := range row {
			cell := fluidui.PixelGridCell{}
			if c == '#' {
				cell.Color = fluidui.RGB(0xe11d48)
			}
			cells = append(cells, cell)
		}
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPixelGrid(fluidui.PixelGridOptions{
			Rows: len(art), Cols: len(art[0]),
			CellSize: 28,
			Cells:    cells,
			Label:    "Heart sprite",
			Flex:     &fluidui.FlexStyle{Height: fluidui.Px(230)},
			OnInspect: func(p fluidui.PixelGridPoint, _ fluidui.PixelGridCell, ok bool) {
				if ok {
					status.Widget.Text = fmt.Sprintf("Row %d, column %d", p.Row+1, p.Col+1)
				}
			},
		}),
		status)
}
```

## API

### NewPixelGrid

```go
func NewPixelGrid(o PixelGridOptions) Element
```

NewPixelGrid est une grille de cellules pouvant être peintes. Rows et Cols doivent être positifs. id remplace Options.ID. Utilisez Into pour accéder à son \*PixelGrid.

### PixelGridOptions

```go
type PixelGridOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle

	Rows, Cols int
	// CellSize (16) is the cell pitch in logical pixels at zoom 1.
	CellSize float64
	// Gap is the boundary width in logical pixels (1). Set HideGrid to omit
	// boundaries entirely. Gaps wider than one third of a cell are clamped.
	Gap      float64
	HideGrid bool

	// Zoom defaults to 1 and is constrained to MinZoom (0.5) and MaxZoom (8).
	Zoom               float64
	MinZoom, MaxZoom   float64
	Cells              []PixelGridCell
	Cursor             *PixelGridPoint
	Selection          *PixelGridRegion
	Ink                color.NRGBA
	Label, Description string

	// OnSelect reports a user-driven cursor or selection change. OnActivate
	// reports Enter or a double-click on a cell. OnInspect reports the cell
	// under the pointer; ok is false when the pointer leaves the grid.
	OnSelect   func(PixelGridSelection)
	OnActivate func(PixelGridSelection)
	OnInspect  func(PixelGridPoint, PixelGridCell, bool)
	// OnEdit is called before a text, delete or paint edit is applied. Return
	// the cell to store and true to accept, or false to reject the edit. A nil
	// callback makes the grid read-only.
	OnEdit func(PixelGridEdit) (PixelGridCell, bool)
	// OnZoom reports an accepted zoom change (keyboard, SetZoom or ZoomBy).
	OnZoom func(float64)
}
```

PixelGridOptions configure une grille bidimensionnelle de cellules avec zoom.

La grille est dessinée à partir du coin supérieur gauche lorsque son contenu dépasse le widget, et centrée lorsqu’il tient à l’intérieur. Les positions et dimensions des cellules sont alignées sur la grille de pixels physiques du moteur de rendu. Les bordures restent ainsi nettes à tous les niveaux de zoom et pour toutes les densités d’affichage, sans accumulation de raccords fractionnaires. Cells est organisé par lignes et peut contenir moins de cellules que Rows\*Cols ; les cellules restantes sont vides.

### PixelGridCell

```go
type PixelGridCell struct {
	Color color.NRGBA
	Text  string
}
```

PixelGridCell représente une cellule adressable d’un PixelGrid. Color est la couleur de remplissage de la cellule ; une valeur alpha nulle laisse visible l’arrière-plan de la grille. Text est dessiné au centre et également fourni pour l’inspection, ce qui permet à une même grille d’afficher du pixel art et de petites valeurs de données.

### PixelGridPoint

```go
type PixelGridPoint struct{ Row, Col int }
```

PixelGridPoint désigne une cellule à l’aide d’indices de ligne et de colonne commençant à zéro.

### PixelGridSelection

```go
type PixelGridSelection struct {
	Cursor PixelGridPoint
	Region PixelGridRegion
}
```

PixelGridSelection représente le curseur et la sélection transmis aux fonctions de rappel. Le curseur se trouve toujours à l’intérieur de la région.

### UI.AddPixelGrid

```go
func (ui *UI) AddPixelGrid(o PixelGridOptions) (*PixelGrid, error)
```

AddPixelGrid ajoute à l’interface utilisateur une grille de cellules-pixels. PixelGridOptions.Rows et Cols doivent être positifs ; si les options ne sont pas valides, l’interface utilisateur reste inchangée.

### PixelGrid

```go
type PixelGrid struct {
	// contains filtered or unexported fields
}
```

PixelGrid est une grille de cellules persistante contrôlée par l’application. Elle possède le tampon de cellules et la sélection, effectue le rendu selon le thème et achemine les modifications via OnEdit afin que l’application décide lesquelles prennent effet. Toutes les méthodes doivent être appelées depuis la goroutine de mise à jour de l’application.

Clavier : les touches fléchées déplacent le curseur, Maj+touches fléchées étend la sélection, Début/Fin déplace le curseur jusqu’au bord d’une ligne (Ctrl/Cmd+Début/Fin jusqu’à un coin de la grille), Page précédente/suivante le déplace d’une fenêtre d’affichage et Échap réduit la sélection au curseur. Entrée active, Espace peint la sélection avec l’encre actuelle, Suppr/Retour arrière l’efface et Ctrl/Cmd+A sélectionne tout. Les touches +/− du pavé numérique contrôlent le zoom et la touche 0 du pavé numérique rétablit le zoom à 1. Le texte saisi est transmis sous forme de modification PixelGridText.

#### Méthodes

```go
func (g *PixelGrid) Cell(row, col int) (PixelGridCell, bool)
```

Cell renvoie une copie d’une cellule.

```go
func (g *PixelGrid) CellAt(x, y float64) (PixelGridPoint, PixelGridCell, bool)
```

CellAt détermine la cellule et sa valeur à partir d’un point de la fenêtre.

```go
func (g *PixelGrid) CellBounds(p PixelGridPoint) Rect
```

CellBounds renvoie le rectangle d’une cellule dans la fenêtre. Pour un point situé hors de la grille, elle renvoie un rectangle nul.

```go
func (g *PixelGrid) Cells() []PixelGridCell
```

Cells renvoie une copie du tampon de cellules organisé par lignes.

```go
func (g *PixelGrid) Cols() int
```

```go
func (g *PixelGrid) Cursor() PixelGridPoint
```

Cursor renvoie la cellule actuelle du curseur.

```go
func (g *PixelGrid) Ink() color.NRGBA
```

Ink renvoie la couleur de peinture configurée. Une valeur alpha nulle désigne la couleur principale du thème.

```go
func (g *PixelGrid) PointAt(x, y float64) (PixelGridPoint, bool)
```

PointAt détermine une cellule à partir d’un point de la fenêtre. Les points situés dans la marge autour d’une grille centrée ou hors du widget ne désignent aucune cellule.

```go
func (g *PixelGrid) Root() *Widget
```

Root renvoie le widget persistant de la grille.

```go
func (g *PixelGrid) Rows() int
```

Rows et Cols renvoient les dimensions de la grille.

```go
func (g *PixelGrid) SelectAll()
```

SelectAll sélectionne toutes les cellules. Elle n’appelle pas OnSelect.

```go
func (g *PixelGrid) Selection() PixelGridRegion
```

Selection renvoie la région de sélection inclusive actuelle.

```go
func (g *PixelGrid) SetCell(row, col int, cell PixelGridCell) error
```

SetCell remplace une cellule. Elle n’appelle pas OnEdit.

```go
func (g *PixelGrid) SetCells(cells []PixelGridCell) error
```

SetCells remplace le tampon organisé par lignes. Une tranche plus courte efface les cellules restantes ; fournir plus de cellules que Rows\*Cols constitue une erreur. Elle n’appelle pas OnEdit.

```go
func (g *PixelGrid) SetCursor(p PixelGridPoint) error
```

SetCursor déplace le curseur et réduit la sélection à celui-ci. Elle n’appelle pas OnSelect.

```go
func (g *PixelGrid) SetInk(c color.NRGBA)
```

SetInk modifie la couleur utilisée par Espace et par les modifications de peinture de l’application. Une valeur alpha nulle sélectionne la couleur principale du thème.

```go
func (g *PixelGrid) SetSelection(region PixelGridRegion) error
```

SetSelection applique une région inclusive et place le curseur sur sa cellule inférieure droite. Elle n’appelle pas OnSelect.

```go
func (g *PixelGrid) SetZoom(zoom float64) error
```

SetZoom modifie le facteur de zoom. Elle renvoie une erreur si la valeur se trouve hors de l’intervalle MinZoom/MaxZoom et signale les modifications acceptées via OnZoom.

```go
func (g *PixelGrid) Zoom() float64
```

Zoom renvoie le facteur de zoom demandé. Le pas est aligné sur la grille de pixels physiques du moteur de rendu ; la taille dessinée des cellules peut donc différer de moins d’un pixel.

```go
func (g *PixelGrid) ZoomBy(factor float64) error
```

ZoomBy multiplie le zoom actuel par factor, en limitant le résultat à la plage configurée, puis transmet la valeur acceptée via OnZoom.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPixelGrid` avec l’un des noms ci-dessus.
