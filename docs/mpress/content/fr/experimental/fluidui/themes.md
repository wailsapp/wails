---
title: "Thèmes et apparences"
description: "Modifiez l’apparence d’une application avec une apparence intégrée ou un thème personnalisé, en mode clair ou sombre, ainsi qu’avec des animations."
slug: "experimental/fluidui/themes"
sourcePath: "experimental/fluidui/themes.md"
---

Il n’existe qu’un seul ensemble de widgets. Une apparence modifie leur aspect et leur animation, jamais leur comportement, et chaque apparence propose un thème clair et un thème sombre. Une fenêtre suit l’apparence de votre système, y compris lorsque celle-ci change alors que la fenêtre est ouverte ; sous macOS, sa barre de titre s’adapte également. Sous Linux, cela nécessite un portail de bureau qui signale l’apparence, ce que proposent les environnements de bureau. Une vue peut en imposer une avec `"mode": "light"` ou `"dark"` dans son `theme` ; les nouvelles vues indiquent `"system"`.

## Apparences intégrées

Deux apparences sont intégrées : `borealis`, utilisée par défaut, et `australis`. Essayez l’autre en ajoutant une option à `window.Content` et en important `github.com/wailsapp/wails/v3/pkg/fluidui/skins` :

```go
Content: window.Content(notes, window.Skin(skins.Australis)),
```

## Créer votre propre thème

Pour créer le vôtre, décrivez les modifications et utilisez `window.Theme`. Dans l’application de notes, remplacez `main` par ceci :

<!-- compile: theme -->
```go
func main() {
	brand, err := skins.ParseTheme("brand", []byte(`{
		"extends": "australis",
		"tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
		"dark": { "primary": "#a78bfa" },
		"metrics": { "buttonHeight": 40 }
	}`))
	if err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes, window.Theme(brand)),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/themed-light.webp" dark="/assets/fluidui/themed-dark.webp" alt="L’application de notes avec son propre thème : boutons violets, angles plus arrondis et contrôles plus hauts" expand}

### Application d’un thème

L’apparence appartient au contenu, et non à la fenêtre : elle constitue donc une option de `window.Content`, et deux fenêtres peuvent avoir deux apparences différentes. Tous les contrôles la suivent, car un thème modifie les mêmes widgets au lieu de les remplacer. Toute faute de frappe dans un jeton est signalée avec la liste des noms utilisables. Il s’agit du même format que celui des fichiers de thème dans les [vues JSON](/experimental/constructor/components-themes/#make-your-own-theme) ; le thème peut donc également résider dans un fichier que vous incorporez.

## Graisse du texte

Le texte est rendu de la même manière sur toutes les plateformes, comme les navigateurs le rendent sous macOS avec `-webkit-font-smoothing: antialiased`, le réglage utilisé par VS Code et de nombreuses applications web. Pour obtenir les traits plus épais du lissage de police propre à macOS, utilisé par défaut dans les applications Mac natives, Safari et Chrome, ajoutez `window.FontSmoothing` :

```go
Content: window.Content(notes, window.FontSmoothing(fluidui.FontSmoothingMacOS)),
```

Ce réglage épaissit surtout le texte fin sur fond sombre, et un peu plus le texte de grande taille que le petit texte, comme le fait macOS. Il ne modifie que la graisse des traits : la police, sa taille et la position de chaque glyphe restent identiques, de sorte que la mise en page ne bouge pas. Il est ajusté au rendu produit par macOS avec la police Inter fournie. Une fenêtre lit ce réglage une seule fois, à son ouverture.

## Ajouter du mouvement

L’animation fait partie de chaque élément, dans chaque apparence, et ne nécessite aucune configuration. Le moyen le plus rapide de tout découvrir est de parcourir une démonstration que vous pouvez consulter et dont vous pouvez copier le code ; elle tient dans un seul `main.go` :

```sh
wails3 init -n tour -t fluid-motion
```

### Un exemple complet

Elle couvre les préréglages 97, les entrées et sorties, les transitions de composants et les shaders, le morphing, le texte, les particules et le verre. Il s’agit d’un programme complet. La tuile apparaît avec un préréglage, se soulève au survol, et les boutons la masquent avec son animation de sortie ou la transforment pour lui donner une autre taille :

<!-- compile: motion -->
```go
package main

import (
	"image/color"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func content() fluidui.Element {
	shown, look := fluidui.NewProperty(true), fluidui.NewProperty("small")
	spec := &fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithY(24),
		Animate:    animations.NewProps().WithOpacity(1),
		Exit:       animations.NewProps().WithOpacity(0).WithScale(.8),
		WhileHover: animations.NewProps().WithScale(1.04),
		Transition: animations.TweenTransition(.3, animations.EaseOut),
	}
	fill := fluidui.Paint{Color: color.NRGBA{R: 82, G: 104, B: 232, A: 255}}
	return fluidui.FlexColumn(
		fluidui.Card(fluidui.Text("Hello").Weight(600)).ID("tile").
			WithSurface(fluidui.SurfaceStyle{Radius: 14, Fill: fill}).Width(fluidui.Px(200)).
			WithMotion(spec).BindVisible(shown).
			WithMorphStates(fluidui.MorphStates{
				Initial: "small",
				States: map[string]func(*fluidui.ComponentMorph){
					"small": nil,
					"large": func(m *fluidui.ComponentMorph) {
						m.Part("tile").Flex.Width = fluidui.Px(360)
						m.Part("tile").Surface.Radius = 40
					},
				},
			}).BindMorphState(look),
		fluidui.Button("Show or hide").OnClick(func() { shown.Set(!shown.Get()) }),
		fluidui.Button("Morph").Variant(fluidui.Outline).OnClick(func() {
			look.Set(map[string]string{"small": "large", "large": "small"}[look.Get()])
		}),
	).Padding(24).Gap(12)
}

func main() {
	app := application.New(application.Options{
		Name: "Motion",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Motion", Width: 480, Height: 340,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/motion-light.webp" dark="/assets/fluidui/motion-dark.webp" alt="L’exemple d’animation : une tuile, avec Afficher ou masquer et Transformer" expand}

### Ce que le mouvement modifie

Le mouvement modifie ce qui est dessiné ; la mise en page et les zones de clic restent donc en place jusqu’à la fin d’une sortie. Un morphing modifie le composant lui-même, et ses contrôles continuent de fonctionner pendant son déplacement. Une fenêtre suit le réglage système **Réduire les animations** ; lorsqu’il est activé, chaque élément passe directement à son état final.

`wails3 shot` indique où se termine le mouvement. Les vues JSON définissent le même mouvement dans une [clé `motion`](/experimental/constructor/more/#make-it-move-in-a-view). L’ensemble est décrit dans le [guide des animations](/experimental/fluidui/motion/), et le fichier `AGENTS.md` de chaque projet explique à un agent comment l’utiliser.

À suivre : [Captures d’écran et agents d’IA](/experimental/fluidui/agents/).
