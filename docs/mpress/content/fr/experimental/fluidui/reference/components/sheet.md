---
title: "Panneau latéral"
description: "Un panneau latéral glisse depuis un bord de la fenêtre pour permettre d’effectuer une tâche secondaire, telle que la configuration de paramètres, tandis que la page reste derrière. Il est modal et se ferme avec la touche Échap, son bouton de fermeture ou un clic à l’extérieur."
slug: "experimental/fluidui/reference/components/sheet"
sourcePath: "experimental/fluidui/reference/components/sheet.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/sheet-dark.webp?theme=dark" alt="Un panneau latéral ouvert sur le bord droit, intitulé Paramètres, avec une description, un champ de saisie du nom d’affichage, un interrupteur Notifications par e-mail activé et un bouton Enregistrer les modifications, par-dessus une fenêtre assombrie" width="475" height="475">
<img src="/assets/fluidui/reference/sheet-light.webp?theme=light" alt="Un panneau latéral ouvert sur le bord droit, intitulé Paramètres, avec une description, un champ de saisie du nom d’affichage, un interrupteur Notifications par e-mail activé et un bouton Enregistrer les modifications, par-dessus une fenêtre assombrie" width="475" height="475">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func sheetExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Open settings", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "settings"}).ID("open"),
		// The children stack under the title and scroll if they need to; a last
		// row of buttons stays at the foot.
		fluidui.NewSheet(fluidui.SheetProps{
			Title:       "Settings",
			Description: "Change how the app looks and behaves.",
			Options:     fluidui.SheetOptions{Side: fluidui.SheetRight, Extent: 320},
		},
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Display name"}),
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
				fluidui.NewSwitch(fluidui.SwitchProps{Checked: true}).ID("notify"),
				fluidui.NewText("Email notifications", fluidui.TextProps{})),
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("Save changes", fluidui.ButtonProps{CloseTarget: "settings"}).ID("save"))).ID("settings"))
}
```

## API

### NewSheet

```go
func NewSheet(props SheetProps, children ...Element) Element
```

NewSheet est un panneau qui glisse depuis un bord de la fenêtre. Ses enfants ordinaires sont empilés sous le titre et la description, avec un espacement de 16 px, et défilent lorsque leur hauteur dépasse l’espace disponible. Si le dernier enfant est une rangée de boutons, ou s’il s’agit de l’enfant désigné par FooterID, il constitue le pied du panneau. Désignez une zone de défilement avec Options.ContentID pour organiser vous-même le contenu, ou positionnez précisément les enfants à l’aide de Bounds.

### SheetProps

```go
type SheetProps struct {
	Title, Description string
	Options            SheetOptions
	Open, HideClose    bool
	OnOpenChange       func(bool)
}
```

### SheetOptions

```go
type SheetOptions struct {
	Side     SheetSide
	Extent   float64
	FooterID string
	// ContentID names a direct ScrollArea child that the sheet gives the room under
	// its header and above its footer. What it holds is laid out across the sheet,
	// and scrolls when it is taller than that room.
	ContentID string
	// StayOpen ignores presses outside the sheet. Escape still closes it.
	StayOpen bool
}
```

SheetOptions contrôle un panneau modal ancré à la fenêtre d’affichage. Par défaut, Side vaut right. Extent définit facultativement une largeur (left/right) ou une hauteur (top/bottom) ; une valeur nulle utilise la largeur latérale adaptative de shadcn ou la hauteur du contenu du panneau horizontal. FooterID désigne facultativement un enfant direct de type FlexKind. Ses enfants sont disposés verticalement avec un espacement de 8 px, et le pied reste à 16 px des bords du panneau. Text et Content fournissent le titre et la description ; omettez-les pour utiliser des enfants d’en-tête personnalisés. Les coordonnées des enfants ordinaires commencent à l’intérieur de la bordure unique.

### SheetSide

```go
type SheetSide string
```

SheetSide indique le bord de la fenêtre d’affichage auquel un panneau s’attache.

```go
const (
	SheetRight  SheetSide = "right"
	SheetLeft   SheetSide = "left"
	SheetTop    SheetSide = "top"
	SheetBottom SheetSide = "bottom"
)
```

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay affiche une boîte de dialogue ou une fenêtre contextuelle, émet OpenChange et place le focus sur son premier enfant activé. À la fermeture, le focus précédent est rétabli. Les boîtes de dialogue retiennent le focus clavier.

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay ferme une superposition ainsi que toutes les superpositions et listes de sélection imbriquées, sans activer de contrôle situé en dessous.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSheet` avec l’un des noms ci-dessus.
