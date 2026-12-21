---
title: "Tiroir"
description: "Un tiroir est un panneau qui s’élève depuis le bord inférieur et s’ajuste à différentes tailles. L’utilisateur fait glisser sa poignée ou utilise les touches fléchées lorsqu’elle a le focus pour augmenter ou réduire sa hauteur."
slug: "experimental/fluidui/reference/components/drawer"
sourcePath: "experimental/fluidui/reference/components/drawer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/drawer-dark.webp?theme=dark" alt="Un tiroir ouvert au bas de la fenêtre, avec une poignée de déplacement, le titre Objectif de mouvement quotidien, une description, un curseur et un bouton Terminé, superposé à une fenêtre assombrie, avec une petite infobulle au-dessus de la poignée" width="840" height="380">
<img src="/assets/fluidui/reference/drawer-light.webp?theme=light" alt="Un tiroir ouvert au bas de la fenêtre, avec une poignée de déplacement, le titre Objectif de mouvement quotidien, une description, un curseur et un bouton Terminé, superposé à une fenêtre assombrie, avec une petite infobulle au-dessus de la poignée" width="840" height="380">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func drawerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Set daily goal", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "goal"}).ID("open"),
		// A drawer rises from the bottom and snaps to the sizes in SnapPoints; drag its handle or use the arrow keys.
		fluidui.NewDrawer(fluidui.DrawerOptions{
			Title:       "Daily move goal",
			Description: "Set how many calories you want to burn each day.",
			SnapPoints:  []float64{.6, .9},
			Content: []fluidui.Element{
				fluidui.NewSlider(fluidui.SliderProps{Value: 350, Min: 100, Max: 800}),
			},
			Footer: []fluidui.Element{fluidui.NewButton("Done", fluidui.ButtonProps{CloseTarget: "goal"})},
		}).ID("goal"))
}
```

## API

### NewDrawer

```go
func NewDrawer(options DrawerOptions) Element
```

NewDrawer est un panneau qui s’ajuste à différentes tailles et peut être déplacé à l’aide de sa poignée. id remplace Options.ID. Utilisez Into pour accéder à son \*Drawer.

### DrawerOptions

```go
type DrawerOptions struct {
	ID, Parent, Title, Description string
	Side                           SheetSide
	SnapPoints                     []float64
	InitialSnap                    int
	Open                           bool
	Content, Footer                []Element
	AnimationDuration              time.Duration
	OnEvent                        func(Event)
	OnOpenChange                   func(bool)
	OnSnapChange                   func(DrawerSnap)
}
```

DrawerOptions compose un Sheet modal avec une poignée de déplacement accessible au clavier, un Content à défilement indépendant et un Footer fixe. Side vaut bottom par défaut. Les SnapPoints sont des fractions croissantes de l’axe pertinent de la zone d’affichage dans l’intervalle (0,1] ; s’ils sont omis, ils valent par défaut 50 % et 85 %. InitialSnap est un indice commençant à zéro. AnimationDuration permet d’adoucir la transition entre les points d’ancrage à l’aide de l’horloge de UI.Update ; une valeur nulle applique les changements immédiatement. L’ouverture et la fermeture utilisent le cycle de vie modal existant.

### Drawer

```go
type Drawer struct {
	HandleID, ContentID, BodyID, FooterID string
	// contains filtered or unexported fields
}
```

Drawer est un contrôleur Sheet conservé. Root peut servir de Trigger ou de CloseTarget à un bouton ordinaire. Le déplacement est limité à HandleID ; le défilement et la modification du contenu ne déclenchent donc jamais de geste du tiroir.

### UI.AddDrawer

```go
func (ui *UI) AddDrawer(options DrawerOptions) (*Drawer, error)
```

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay affiche une boîte de dialogue ou une fenêtre contextuelle, émet OpenChange et place le focus sur son premier enfant activé. À la fermeture, le focus précédent est rétabli. Les boîtes de dialogue confinent le focus clavier.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDrawer` avec l’un des noms ci-dessus.
