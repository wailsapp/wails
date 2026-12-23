---
title: "Préréglages, entrées et sorties"
description: "Animations nommées, entrées, sorties, survol et appui dans FluidUI"
slug: "experimental/fluidui/motion/enter-and-exit"
sourcePath: "experimental/fluidui/motion/enter-and-exit.md"
---

Tous ces éléments utilisent `MotionSpec`, qui définit la façon dont un élément se déplace. Il modifie ce qui est affiché : la mise en page, les tests de pointage et l’accessibilité restent à l’emplacement où la mise en page a placé le widget. Chaque exemple présenté ici est une fonction qui renvoie un élément, que vous pouvez placer dans le `content` de [la configuration](/experimental/fluidui/motion/#the-windows-ui).

## Préréglages

Il existe 97 animations nommées, soit l’ensemble complet 4.1.1 d’Animate.css. Affectez-en une à un élément pour la jouer lors de son entrée :

<!-- compile: preset -->
```go
func preset() fluidui.Element {
	return tile("welcome", "Welcome").WithAnimationPreset("fadeInUp")
}
```

Pour modifier la temporisation, transmettez des options :

<!-- compile: presettiming -->
```go
func presettiming() fluidui.Element {
	return tile("slow", "Slow").WithAnimationPreset("bounceIn", fluidui.AnimationPresetOptions{Duration: 1.5, Delay: .2})
}
```

Pour en jouer une sur un élément déjà à l’écran, utilisez `UI.Animate` :

<!-- compile: animate -->
```go
func animate() fluidui.Element {
	return fluidui.FlexColumn(
		tile("target", "Press the button"),
		fluidui.Button("Shake").OnClick(func() {
			if spec, ok := fluidui.AnimationPreset("rubberBand"); ok {
				screen.Animate("target", spec)
			}
		}),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/preset.gif" alt="Un préréglage joué sur un widget à l’écran" expand}

`fluidui.AnimationPresetNames()` les répertorie toutes afin de créer un sélecteur, et `AddTree` renvoie une erreur si le nom fourni ne correspond à aucun préréglage. Comme prévu, un préréglage qui fait disparaître progressivement un élément le laisse invisible.

## Entrée

Pour créer votre propre entrée, indiquez l’état initial de l’élément. Il s’anime jusqu’à l’emplacement défini par la mise en page, tandis que les propriétés omises restent au repos :

<!-- compile: enter -->
```go
func enter() fluidui.Element {
	return tile("card", "Hello").WithMotion(&fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithY(24),
		Animate:    animations.NewProps().WithOpacity(1),
		Transition: animations.TweenTransition(.35, animations.EaseOut),
	})
}
```

`animations.SpringTransition(animations.SpringGentle())` utilise un ressort au lieu d’une interpolation. `UI.ReplayMotion` rejoue une entrée.

Pour faire entrer une liste ligne par ligne, appliquez un délai légèrement plus long à chaque ligne :

<!-- compile: stagger -->
```go
func stagger() fluidui.Element {
	rows := fluidui.FlexColumn().Gap(8)
	for i, name := range []string{"One", "Two", "Three"} {
		rows = rows.WithChildren(fluidui.Text(name).ID("row-"+name).WithMotion(&fluidui.MotionSpec{
			Initial:    animations.NewProps().WithOpacity(0).WithX(-16),
			Animate:    animations.NewProps().WithOpacity(1),
			Transition: animations.TweenTransition(.3, animations.EaseOut),
			Delay:      float64(i) * .06,
		}))
	}
	return rows
}
```

## Sortie

Un élément ne peut partir en jouant son animation de sortie que si quelque chose attend la fin de celle-ci. Deux méthodes permettent de le faire.

`UI.RemoveAnimated` joue la sortie, puis supprime l’élément. Celui-ci cesse immédiatement d’accepter les entrées. Si le parent possède `WithLayoutGroup`, les éléments restants glissent pour combler l’espace libéré :

<!-- compile: remove -->
```go
func remove() fluidui.Element {
	chip := func(id string) fluidui.Element {
		return tile(id, id).WithMotion(&fluidui.MotionSpec{
			Initial:    animations.NewProps().WithOpacity(0).WithY(24),
			Animate:    animations.NewProps().WithOpacity(1),
			Exit:       animations.NewProps().WithOpacity(0).WithScale(.6),
			Transition: animations.TweenTransition(.35, animations.EaseOut),
		})
	}
	return fluidui.FlexColumn(
		fluidui.FlexRow(chip("a"), chip("b")).ID("chips").Gap(8).
			WithLayoutGroup(fluidui.Transition{Duration: .25, Easing: fluidui.EaseInOut}),
		fluidui.Button("Remove").OnClick(func() { screen.RemoveAnimated("b") }),
		fluidui.Button("Add").OnClick(func() { screen.AddChildTree("chips", chip("c")) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/exit.gif" alt="Une puce disparaît et les autres se rapprochent" expand}

`BindVisible` produit le même résultat à partir d’une propriété et conserve l’élément afin qu’il puisse revenir en jouant son entrée. Si vous changez d’avis en cours d’animation, celle-ci repart en sens inverse depuis la position actuelle. C’est généralement le comportement souhaité, car une action peut définir une propriété depuis n’importe où :

<!-- compile: visible -->
```go
func visible() fluidui.Element {
	shown := fluidui.NewProperty(true)
	spec := (&fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithX(-60),
		Animate:    animations.NewProps().WithOpacity(1),
		Transition: animations.SpringTransition(animations.SpringGentle()),
	}).ExitPreset("fadeOutDown", fluidui.AnimationPresetOptions{Duration: .4})
	return fluidui.FlexColumn(
		tile("panel", "Now you see me").WithMotion(spec).BindVisible(shown),
		fluidui.Button("Toggle").OnClick(func() { shown.Set(!shown.Get()) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/visible.gif" alt="Une tuile sort avec un préréglage et revient avec un ressort" expand}

`Exit` est un ensemble de propriétés qui définit l’état cible de l’animation, tandis que `ExitPreset` nomme le préréglage utilisé pour la sortie. Sauf si vous définissez `ExitTransition`, la sortie utilise `Transition` sans son délai ni ses répétitions. Un élément sans animation se masque immédiatement.

Une fois parti, l’élément n’occupe plus d’espace : la mise en page change donc à la fin de la sortie. Si ce changement brusque risque d’être visible, placez `WithLayoutGroup` sur le parent ou utilisez une [transition de composant](/experimental/fluidui/motion/transitions/), qui conserve son emplacement.

## Survol et appui

Lorsqu’ils s’appliquent, `WhileHover`, `WhileTap`, `WhileFocus` et `WhileDrag` se superposent à `Animate`, et toute interruption repart de l’état affiché à l’écran. Ils fonctionnent avec n’importe quel élément, y compris un simple conteneur. Le survol d’un contrôle contenu dans une carte compte également comme un survol de la carte :

<!-- compile: hover -->
```go
func hover() fluidui.Element {
	return tile("press", "Hover or press").WithMotion(&fluidui.MotionSpec{
		Animate:    animations.NewProps().WithScale(1),
		WhileHover: animations.NewProps().WithScale(1.08),
		WhileTap:   animations.NewProps().WithScale(.94),
		Transition: animations.TweenTransition(.14, animations.EaseOut),
	})
}
```

`WhileInView` s’applique lorsque le défilement fait apparaître le widget dans la zone visible, et `InViewThreshold` définit la proportion du widget qui doit être visible.

## Variantes nommées

Les variantes sont des ensembles nommés de propriétés. Liez-en une à une propriété : l’élément s’anime vers cette variante, quel que soit son état actuel :

<!-- compile: variants -->
```go
func variants() fluidui.Element {
	mood := fluidui.NewProperty("")
	return fluidui.FlexColumn(
		tile("mood", "Mood").WithMotion(&fluidui.MotionSpec{
			Animate: animations.NewProps(),
			Variants: animations.Variants{
				"lifted": animations.NewProps().WithY(-8).WithScale(1.04),
				"faded":  animations.NewProps().WithOpacity(.4),
			},
			Transition: animations.TweenTransition(.25, animations.EaseOut),
		}).BindMotionVariant(mood),
		fluidui.Button("Lift").OnClick(func() { mood.Set("lifted") }),
		fluidui.Button("Fade").OnClick(func() { mood.Set("faded") }),
		fluidui.Button("Reset").OnClick(func() { mood.Set("") }),
	).Gap(8)
}
```

`UI.StaggerMotionVariants` en change plusieurs à la suite.

## Glissement

`Drag` suit le pointeur, puis `SnapBack` revient à sa position lors du relâchement. Le décalage reste dans les limites de `Constraints`, et `Elastic` lui permet de les dépasser avec un effet d’étirement :

<!-- compile: drag -->
```go
func drag() fluidui.Element {
	return tile("handle", "Drag me").WithMotion(&fluidui.MotionSpec{
		Animate:   animations.NewProps(),
		WhileDrag: animations.NewProps().WithScale(1.04),
		Drag: &fluidui.DragMotion{
			SnapBack: true, Elastic: .3,
			Constraints: &fluidui.DragConstraints{Left: -80, Right: 80, Top: -30, Bottom: 30},
			Transition:  animations.SpringTransition(animations.SpringGentle()),
		},
	})
}
```

## Chronologies

Pour chorégraphier vous-même plusieurs éléments, `animations.Timeline` place des interpolations à des instants et des repères précis, avec des commandes de lecture, de pause, de déplacement dans le temps et de lecture inversée. Il fonctionne sur des valeurs et appelle vos fonctions de rappel ; il peut donc piloter n’importe quoi. Faites-le avancer depuis `OnFrame` :

<!-- compile: timeline -->
```go
func timeline() fluidui.Element {
	var x float64
	line := animations.NewTimeline()
	line.FromTo(0, func(p animations.Props) { x = p.Resolved().X },
		animations.NewProps().WithX(0), animations.NewProps().WithX(200),
		animations.TweenVars{Duration: 1.5, Ease: animations.CubicOut})
	line.Play()
	last := 0.0
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(fluidui.Rect{X: b.X + x, Y: b.Y, W: 40, H: 40}, 8, r.Theme.Primary)
	}).WithHeight(fluidui.Px(40)).OnFrame(func(seconds float64) bool {
		step := min(seconds-last, .05) // (it does not run while hidden, so this can be a long time)
		last = seconds
		return line.Advance(step)
	})
}
```

## Contrôles et mise en page

Les contrôles sont déjà animés. Le `MotionTheme` du thème, qu’une fenêtre active, gère le survol et l’appui, la sélection dans les onglets et les commutateurs, les fenêtres contextuelles ainsi que la mise en page. `UI.Motion` le remplace, et `fluidui.DefaultMotion()` constitue un point de départ. `WithLayoutGroup` anime les changements de mise en page dans toute une sous-arborescence, et `WithPresence` règle la temporisation de l’ouverture et de la fermeture d’une superposition.

Le thème modifie leur apparence et leur vitesse d’exécution, mais pas leur mode d’utilisation.

Suite : [Transitions et shaders](/experimental/fluidui/motion/transitions/).
