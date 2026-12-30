---
title: "Popover"
description: "Un popover est un petit panneau qui s’ouvre à côté d’un bouton et contient quelques éléments interactifs, comme un formulaire court. Il n’est pas modal : un clic ailleurs ou la touche Échap le ferme."
slug: "experimental/fluidui/reference/components/popover"
sourcePath: "experimental/fluidui/reference/components/popover.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/popover-dark.webp?theme=dark" alt="Un popover ouvert sous un bouton Dimensions, avec le titre Dimensions, une indication discrète et deux champs pour la largeur et la hauteur" width="473" height="351">
<img src="/assets/fluidui/reference/popover-light.webp?theme=light" alt="Un popover ouvert sous un bouton Dimensions, avec le titre Dimensions, une indication discrète et deux champs pour la largeur et la hauteur" width="473" height="351">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arbre d’une fenêtre en accepte un.

```go
func popoverExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Dimensions", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "dimensions"}).ID("open"),
		// The popover opens beside its anchor; its children stack under the title.
		fluidui.NewPopover(fluidui.PopoverProps{
			Title:       "Dimensions",
			Description: "Set the size of the layer.",
			Options:     fluidui.PopoverOptions{AnchorID: "open", Align: fluidui.PopoverStart},
		},
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Width, 100%"}),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Height, auto"})).ID("dimensions"))
}
```

## API

### NewPopover

```go
func NewPopover(props PopoverProps, children ...Element) Element
```

NewPopover est un panneau ancré à Options.AnchorID, ouvert par un bouton dont la propriété Trigger le désigne. Si un Title ou une Description est défini, ses enfants ordinaires sont empilés en dessous avec un espacement de 12 px ; les enfants placés avec Bounds conservent leur position, mesurée depuis le coin du panneau.

### PopoverProps

```go
type PopoverProps struct {
	Title, Description string
	Options            PopoverOptions
	Open               bool
	OnOpenChange       func(bool)
}
```

### PopoverOptions

```go
type PopoverOptions struct {
	AnchorID          string
	Side              PopoverSide
	Align             PopoverAlign
	SideOffset        *float64
	AlignOffset       float64
	CollisionPadding  float64
	DisableCollisions bool
}
```

PopoverOptions positionne une fenêtre contextuelle par rapport à une ancre existante. Des options nulles conservent les Bounds définies manuellement. Par défaut, Side/Align valent bottom/center et une valeur nil pour SideOffset applique un espacement de 4 pixels logiques ; un pointeur vers zéro supprime cet espacement. Start/end suivent la direction du texte de l’ancre. Bounds.W vaut 288 par défaut et la hauteur automatique englobe les enfants avec une marge intérieure inférieure de 17 px. Les dimensions Flex peuvent remplacer ces tailles. Parent désigne par défaut le parent de l’ancre ; le placement échappe aux zones de rognage dues au défilement des ancêtres.

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay affiche une boîte de dialogue ou un popover, émet OpenChange et place le focus sur son premier enfant activé. À la fermeture, le focus précédent est restauré. Les boîtes de dialogue confinent le focus clavier.

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay ferme une superposition ainsi que toutes les superpositions et listes de sélection imbriquées, sans activer de contrôle situé en dessous.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPopover` avec l’un des noms ci-dessus.
