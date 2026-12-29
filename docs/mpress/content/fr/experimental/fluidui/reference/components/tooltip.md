---
title: "Infobulle"
description: "Une infobulle est une courte indication qui apparaît à côté d’un contrôle lorsque le pointeur s’y attarde ou que le contrôle reçoit le focus clavier. Tout élément peut en avoir une avec WithTooltip, tandis que WithTooltipOptions définit son côté, son alignement et sa largeur."
slug: "experimental/fluidui/reference/components/tooltip"
sourcePath: "experimental/fluidui/reference/components/tooltip.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/tooltip-dark.webp?theme=dark" alt="Un bouton Enregistrer accompagné d’une petite indication en dessous, alignée sur son bord gauche et affichant Enregistrer le document (Ctrl+S), à côté d’un bouton Partager" width="313" height="151">
<img src="/assets/fluidui/reference/tooltip-light.webp?theme=light" alt="Un bouton Enregistrer accompagné d’une petite indication en dessous, alignée sur son bord gauche et affichant Enregistrer le document (Ctrl+S), à côté d’un bouton Partager" width="313" height="151">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func tooltipExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		// Any element can have a tooltip. It shows on hover, and at once on keyboard focus.
		fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline}).ID("save").
			WithTooltip("Save the document (Ctrl+S)").
			WithTooltipOptions(fluidui.TooltipOptions{Side: fluidui.HoverBottom, Align: fluidui.HoverStart}),
		fluidui.NewButton("Share", fluidui.ButtonProps{Variant: fluidui.Outline}).
			WithTooltip("Anyone with the link can view").
			WithTooltipOptions(fluidui.TooltipOptions{MaxWidth: 160}))
}
```

## API

### Element.WithTooltip

```go
func (e Element) WithTooltip(text string) Element
```

WithTooltip ajoute une infobulle au widget racine de l’élément.

### Element.WithTooltipOptions

```go
func (e Element) WithTooltipOptions(options TooltipOptions) Element
```

WithTooltipOptions configure le placement, le délai et le comportement au survol de WithTooltip.

### TooltipOptions

```go
type TooltipOptions struct {
	Side              TooltipSide
	Align             TooltipAlign
	SideOffset        float64
	AlignOffset       float64
	CollisionPadding  float64
	DisableCollisions bool
	// MaxWidth limits the content's border-box width in logical pixels. Zero
	// preserves the natural width. A positive limit also fits the viewport.
	MaxWidth float64
	// OpenDelay overrides UI.TooltipTiming.OpenDelay; nil inherits it.
	OpenDelay *time.Duration
	// DisableHoverableContent closes the tooltip when the pointer leaves its trigger.
	DisableHoverableContent bool
}
```

TooltipOptions contrôle une infobulle associée. Les valeurs par défaut correspondent à Australis : en haut, centrée, sans décalage latéral et avec la gestion des collisions avec la zone d’affichage activée. La flèche mesurée de 10 px est ajoutée à SideOffset. Le début et la fin suivent le sens du texte de l’élément déclencheur. Une largeur et une hauteur de TooltipBounds explicitement positives conservent le placement manuel.

### TooltipTiming

```go
type TooltipTiming struct {
	OpenDelay time.Duration
	SkipDelay time.Duration
}
```

TooltipTiming configure toutes les infobulles associées dans une interface utilisateur. La valeur par défaut de OpenDelay est zéro (Australis). NewUI utilise un SkipDelay de 300 ms : après la fermeture d’une infobulle, le survol d’un autre élément déclencheur pendant cet intervalle l’ouvre immédiatement. Une valeur nulle désactive ce comportement. Le focus clavier provoque toujours une ouverture immédiate. Les durées négatives sont traitées comme nulles.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui Element.WithTooltip` avec l’un des noms ci-dessus.
