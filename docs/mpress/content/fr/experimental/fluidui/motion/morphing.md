---
title: "Morphing entre états"
description: "Modifiez la taille, la couleur et la forme d’un composant FluidUI, déplacez des contrôles entre leurs parents et transformez des contrôles en d’autres contrôles"
slug: "experimental/fluidui/motion/morphing"
sourcePath: "experimental/fluidui/motion/morphing.md"
---

Un morphing modifie le composant lui-même. La disposition, le rayon, les couleurs, les bordures, les ombres et l’opacité évoluent ensemble, les éléments qui l’entourent suivent le mouvement et le composant reste actif tout au long de l’animation : un champ conserve son texte et son curseur, tandis qu’un bouton continue de fonctionner pendant son déplacement. En cas d’interruption, l’animation reprend à partir de ce qui est affiché à l’écran.

## États de morphing

Nommez les apparences d’un composant et liez l’apparence qu’il affiche. Un état décrit ce qui diffère du composant tel que vous l’avez créé ; `nil` correspond donc à cette apparence :

<!-- compile: states -->
```go
func states() fluidui.Element {
	look := fluidui.NewProperty("small")
	return fluidui.FlexColumn(
		tile("morphing", "Morph me").WithMorphStates(fluidui.MorphStates{
			Initial: "small",
			Timing:  fluidui.Transition{Duration: .5, Easing: fluidui.EaseInOut},
			States: map[string]func(*fluidui.ComponentMorph){
				"small": nil,
				"large": func(m *fluidui.ComponentMorph) {
					part := m.Part("morphing")
					part.Flex.Width, part.Flex.Height = fluidui.Px(400), fluidui.Px(150)
					part.Surface.Radius = 48
					part.Surface.Shadows = fluidui.Elevation(3)
				},
			},
		}).BindMorphState(look),
		fluidui.Button("Large").ID("grow").OnClick(func() { look.Set("large") }),
		fluidui.Button("Small").ID("shrink").OnClick(func() { look.Set("small") }),
	).ID("states-page").Gap(12)
}
```

@image{src="/assets/guides/motion/morph.gif" alt="Une tuile qui change de taille, de rayon et de couleur pour devenir plus grande" expand}

`Part` renvoie l’entrée d’un widget dans la capture, qu’il s’agisse de la racine ou de tout élément qu’elle contient. `Flex` vaut nil pour un widget sans style flex, et `Surface` pour un widget sans surface ; attribuez donc `WithSurface` à un widget si un état modifie sa couleur. `UI.MorphToState` effectue la même opération depuis le code, et `OnChange` détecte chaque modification.

## Morphing ponctuel

Pour une modification déterminée au moment de l’exécution, capturez le composant, modifiez la copie, puis appliquez-lui un morphing. La capture contient des copies : rien ne bouge donc tant que vous ne le demandez pas :

<!-- compile: once -->
```go
func once() fluidui.Element {
	return fluidui.FlexColumn(
		tile("resize", "Wider"),
		fluidui.Button("Widen").ID("wider").OnClick(func() {
			target, err := screen.CaptureComponentMorph("resize")
			if err != nil {
				return
			}
			target.Part("resize").Flex.Width = fluidui.Px(360)
			screen.MorphComponent("resize", target, fluidui.Transition{Duration: .4, Easing: fluidui.EaseInOut})
		}),
	).ID("once-page").Gap(12)
}
```

`UI.ValidateComponentMorph` vérifie une capture enregistrée sans rien modifier, notamment lorsqu’elle a été chargée depuis un fichier.

## Éléments partagés

Définissez la propriété `Parent` d’un élément pour déplacer un contrôle vers un autre conteneur. Il s’agit du même contrôle, avec sa valeur, son focus, ses fonctions de rappel et son historique ; pendant son déplacement, il passe au-dessus des autres panneaux. Rien n’est copié : vous pouvez donc saisir du texte dans un champ pendant qu’il se déplace. La racine capturée doit contenir les deux conteneurs :

<!-- compile: shared -->
```go
func shared() fluidui.Element {
	panel := func(id string, children ...fluidui.Element) fluidui.Element {
		return fluidui.FlexColumn(children...).ID(id).Width(fluidui.Px(240)).Height(fluidui.Px(120)).Padding(12).Gap(8)
	}
	return fluidui.FlexColumn(
		fluidui.FlexRow(
			panel("left", fluidui.Input().ID("traveller").Placeholder("Type, then move me")),
			panel("right", fluidui.Text("Inspector").ID("right-title").Muted()),
		).ID("shared-root").Gap(12),
		fluidui.Button("Move across").ID("move").OnClick(func() {
			target, err := screen.CaptureComponentMorph("shared-root")
			if err != nil {
				return
			}
			target.Part("traveller").Parent = "right"
			screen.MorphComponent("shared-root", target, fluidui.Transition{Duration: .6, Easing: fluidui.EaseInOut})
		}),
	).ID("shared-page").Gap(12)
}
```

@image{src="/assets/guides/motion/shared.gif" alt="Un champ passant d’un panneau à un autre" expand}

## Morphings structurels

`MorphStructure` modifie les contrôles présents. Fournissez-lui l’arborescence finale et indiquez quels contrôles se transforment en quels autres. `Transfer` définit ce qu’il advient de leurs valeurs, car vous seul savez si les valeurs de deux curseurs doivent être moyennées ou additionnées :

<!-- compile: structural -->
```go
func structural() fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.FlexColumn(
			fluidui.Slider().ID("channel-left").Position(20).Fluid(),
			fluidui.Slider().ID("channel-right").Position(80).Fluid(),
		).ID("channels").Gap(12).Width(fluidui.Px(360)),
		fluidui.Button("Combine").ID("combine").OnClick(func() {
			link := fluidui.MorphLink{
				From: []string{"channel-left", "channel-right"}, To: []string{"master"},
				Transfer: func(from, to []fluidui.MorphValue) error {
					to[0].Value = (from[0].Value + from[1].Value) / 2
					return nil
				},
			}
			screen.MorphStructure("channels", fluidui.StructuralMorph{
				Tree:  fluidui.FlexColumn(fluidui.Slider().ID("master").Fluid()).ID("channels").Width(fluidui.Px(360)),
				Links: []fluidui.MorphLink{link},
			}, fluidui.Transition{Duration: .5, Easing: fluidui.EaseInOut})
		}),
	).ID("structural-page").Gap(12)
}
```

@image{src="/assets/guides/motion/structural.gif" alt="Deux curseurs fusionnant en un seul" expand}

La modification entière est vérifiée avant le moindre mouvement ; en cas d’échec, l’original reste inchangé. `Retain` maintient un composant actif pendant la modification. Placez dans la nouvelle arborescence un espace réservé portant son identifiant. `UI.RegisterStructuralStates` et `UI.MorphStructuralState` nomment également ces éléments, comme `MorphStates` le fait pour les apparences.

## Quelle option choisir ?

| Ce que vous modifiez | À utiliser |
| --- | --- |
| L’apparence d’un composant, entre des apparences connues | `WithMorphStates` |
| Son apparence, déterminée au moment de l’exécution | `CaptureComponentMorph` et `MorphComponent` |
| L’emplacement d’un contrôle | `Part(id).Parent` |
| Les contrôles présents | `MorphStructure` |

Lorsque la réduction des animations est activée, chacune de ces opérations passe directement à son état final.

Suite : [Passer d’un écran à un autre](/experimental/fluidui/motion/scenes/).
