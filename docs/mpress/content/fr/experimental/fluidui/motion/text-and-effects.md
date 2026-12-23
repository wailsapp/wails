---
title: "Animation du texte, particules et verre"
description: "Animation du texte lettre par lettre, volets, filtres, champs de particules sur GPU et verre liquide dans FluidUI"
slug: "experimental/fluidui/motion/text-and-effects"
sourcePath: "experimental/fluidui/motion/text-and-effects.md"
---

Ces effets sont exécutés sur le GPU. `wails3 shot` utilise des animations réduites : le texte animé s’affiche donc comme du texte ordinaire, tandis que le verre reste affiché. Le verre est une surface opaque lorsque `GlassOptions.ReducedTransparency` est défini ou lorsque le moteur de rendu ne peut pas dessiner d’arrière-plan.

## Texte

`TextMotion` anime une par une les lettres du texte propre à un widget, ou anime ses mots ou ses lignes. Le GPU déplace les glyphes mis en cache : le texte reste donc net, les émojis joints et les signes combinatoires restent groupés, et le coût ne dépasse pas celui du texte ordinaire :

<!-- compile: text -->
```go
func text() fluidui.Element {
	return fluidui.Text("Motion, natively.").FontSize(40).Weight(700).WithMotion(&fluidui.MotionSpec{
		Animate: animations.NewProps(),
		Text: &fluidui.TextMotion{
			Split:      animations.SplitGraphemes,
			From:       animations.NewProps().WithOpacity(0).WithY(30).WithRotate(-8),
			To:         animations.NewProps(),
			Transition: animations.TweenTransition(.5, animations.EaseOut),
			Stagger:    .04,
		},
	})
}
```

@image{src="/assets/guides/motion/text.gif" alt="Texte apparaissant une lettre à la fois" expand}

`animations.SplitWords` et `animations.SplitLines` animent des éléments plus grands, `Reverse` commence par la fin et `UI.ReplayMotion` relance l’animation.

## Volets et filtres

Un `MotionSpec` peut révéler un élément au moyen d’un volet et animer le flou, la luminosité, la saturation, le contraste, les niveaux de gris et le sépia. Ces effets s’appliquent au widget et à tous ses enfants :

<!-- compile: wipe -->
```go
func wipe() fluidui.Element {
	reveal := func(progress float64) animations.Props {
		return animations.NewProps().WithWipe(animations.Wipe{Shape: animations.WipeCircle, OriginX: .5, OriginY: .5, Progress: progress})
	}
	return fluidui.FlexRow(
		tile("wiped", "Wipe").WithMotion(&fluidui.MotionSpec{
			Initial: reveal(0), Animate: reveal(1),
			Transition: animations.TweenTransition(.7, animations.EaseInOut),
		}),
		tile("filtered", "Filter").WithMotion(&fluidui.MotionSpec{
			Initial:    animations.NewProps().WithBlur(10).WithSaturation(0),
			Animate:    animations.NewProps().WithBlur(0).WithSaturation(1),
			Transition: animations.TweenTransition(.9, animations.EaseOut),
		}),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/wipe.gif" alt="Animation d’un volet circulaire et d’un filtre" expand}

`WipeRect` déplace un bord droit le long de `Angle`, `WipeCircle` s’étend à partir d’une origine et `WipeClock` effectue un balayage circulaire.

## Particules

`Renderer.MotionField` dessine un champ de particules : `helix`, `orbit`, `wave` ou `wails`, qui représente le logo sous la forme d’un drapeau flottant au vent. Dessinez-le dans un élément personnalisé et utilisez `OnFrame` pour faire avancer l’horloge, qui s’arrête lorsque les animations sont réduites et pendant que l’élément est masqué :

<!-- compile: particles -->
```go
func particles() fluidui.Element {
	var now float64
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.MotionField(b, fluidui.MotionField{Shape: "helix", Count: 1800, Time: now, Trails: true, Grid: true})
	}).WithHeight(fluidui.Px(320)).OnFrame(func(seconds float64) bool {
		now = seconds
		return true
	})
}
```

@image{src="/assets/guides/motion/particles.gif" alt="Une hélice de particules en rotation avec des traînées" expand}

`Time` recommence toutes les 20 secondes. `Spread` et `Twist` donnent sa forme au champ, `Rotation` et `Tilt` déplacent la caméra, et `Count` peut atteindre 4,096, ou 16,384 pour `wails`.

## Verre liquide

`WithGlass` transforme n’importe quel conteneur en une vitre qui réfracte ce qui est dessiné derrière elle. Les enfants restent nets au premier plan :

<!-- compile: glass -->
```go
func glass() fluidui.Element {
	var now float64
	return fluidui.FlexRow(
		fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
			r.MotionField(b, fluidui.MotionField{Shape: "wave", Count: 1200, Time: now, Grid: true})
		}).WithFlex(fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(0), Top: fluidui.Px(0), Right: fluidui.Px(0), Bottom: fluidui.Px(0)}).
			OnFrame(func(seconds float64) bool {
				now = seconds
				return true
			}),
		fluidui.FlexColumn(fluidui.Text("Liquid glass").FontSize(20).Weight(700)).
			Width(fluidui.Px(260)).Height(fluidui.Px(120)).Padding(18).WithGlass(fluidui.GlassOptions{Radius: 22}),
	).Height(fluidui.Px(320)).Padding(32)
}
```

@image{src="/assets/guides/motion/glass.webp" alt="Une vitre au-dessus d’un champ en mouvement" expand}

`fluidui.GlassClear` est la variante la plus transparente, tandis que `Thickness`, `BevelRadius`, `Saturation` et `Tint` modifient le matériau. `ReducedTransparency` dessine une surface opaque, tout comme un moteur de rendu qui ne prend pas en charge l’arrière-plan.

Suite : [Animation dans les vues](/experimental/fluidui/motion/views/).
