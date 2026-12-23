---
title: "Animations"
description: "Animez une interface Go native : préréglages, entrées et sorties, transitions et shaders, morphing, texte, particules et verre"
slug: "experimental/fluidui/motion"
sourcePath: "experimental/fluidui/motion/index.md"
---

FluidUI dessine chaque widget sur le GPU ; tout ce qui apparaît à l’écran peut donc bouger : une carte peut entrer avec un préréglage nommé, un panneau peut se transformer en un panneau plus grand tout en conservant des contrôles fonctionnels, et un composant peut disparaître au moyen d’une ondulation ou de votre propre shader. Tout se fait en Go, sur les mêmes widgets et dans chaque thème. Il n’y a ni second système d’animation à apprendre pour les vues, ni CSS.

@image{src="/assets/guides/motion/glass.webp" alt="Une vitre dépolie devant une vague de particules qui tourne en 3D et passe du doré au bleu sarcelle ; la vitre floute la vague lorsqu’elle passe derrière elle" expand}

@note{type="caution" title="Expérimental"}
FluidUI est une fonctionnalité expérimentale facultative. [Activez-la](/experimental/fluidui/#turn-it-on) avant de suivre cette page.

@end

## Commencez par voir le résultat

Le moyen le plus rapide de découvrir tout cela est la visite guidée, qui tient dans un seul `main.go` que vous pouvez consulter et copier :

```sh
wails3 init -n tour -t fluid-motion
cd tour
wails3 dev
```

@image{src="/assets/guides/motion/tour.png" alt="La visite guidée des animations" expand}

## Choisissez ce dont vous avez besoin

| Objectif | Fonctionnalité à utiliser | Disposition |
| --- | --- | --- |
| Utiliser une animation nommée | [Préréglages](/experimental/fluidui/motion/enter-and-exit/#presets) | Reste immobile |
| Entrer, sortir ou réagir au survol et à l’appui | [`MotionSpec`](/experimental/fluidui/motion/enter-and-exit/) | Reste immobile jusqu’à la fin |
| Utiliser un balayage, un iris, un fondu, une ondulation ou votre propre shader | [Transitions de composants](/experimental/fluidui/motion/transitions/) | Conserve sa place |
| Modifier simultanément la taille, la couleur et le rayon | [États de morphing](/experimental/fluidui/motion/morphing/) | Se déplace avec lui |
| Déplacer un contrôle vers un autre parent | [Éléments partagés](/experimental/fluidui/motion/morphing/#shared-elements) | Se déplace avec lui |
| Fusionner deux contrôles en un seul | [Morphings structurels](/experimental/fluidui/motion/morphing/#structural-morphs) | Se déplace avec lui |
| Passer d’un écran à l’autre en faisant voler les éléments correspondants de l’un vers l’autre | [Transitions de scènes](/experimental/fluidui/motion/scenes/) | La nouvelle page prend sa place |
| Déplacer du texte lettre par lettre | [Animation de texte](/experimental/fluidui/motion/text-and-effects/#text) | Reste immobile |
| Utiliser des particules, du verre, des balayages et des filtres | [Effets](/experimental/fluidui/motion/text-and-effects/) | Reste immobile |
| Utiliser n’importe laquelle de ces possibilités sans écrire de Go | [Animations dans les vues](/experimental/fluidui/motion/views/) | |

La différence indiquée dans la dernière colonne est importante. La plupart des animations modifient ce qui est dessiné, et non la position des éléments : un widget qui s’anime à son apparition occupe déjà sa place dans la disposition et y accepte les clics. Un morphing modifie la disposition elle-même, et les widgets qui l’entourent suivent le mouvement.

## L’interface utilisateur de la fenêtre

Une animation déclarative n’a besoin que de l’élément. Les opérations qui agissent sur un widget au moyen de son ID passent par le `fluidui.UI` de la fenêtre, que `window.WithView` vous fournit à l’ouverture de celle-ci :

<!-- compile: setup -->
```go
package main

import (
	"image/color"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// screen is the window's UI. Use it from OnClick, which runs on the UI thread.
var screen *fluidui.UI

// tile is a coloured box, which the examples in this guide animate.
func tile(id, label string) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(180), Height: fluidui.Px(96), Padding: fluidui.AllEdges(14), NoShrink: true},
		fluidui.Text(label).ID(id+"-label").Weight(600),
	).ID(id).WithSurface(fluidui.SurfaceStyle{Radius: 14, Fill: fluidui.Paint{Color: color.NRGBA{R: 82, G: 104, B: 232, A: 255}}})
}

func content() fluidui.Element {
	return fluidui.FlexColumn(tile("first", "Hello").WithAnimationPreset("fadeInUp")).Padding(24)
}

func main() {
	app := application.New(application.Options{
		Name: "Motion",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Motion", Width: 640, Height: 400,
		Content: window.Content(content, window.WithView(func(v *window.View) { screen = v.UI })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Une action provenant de `Do` s’exécute hors du thread de l’interface utilisateur ; elle accède donc à ces appels par l’intermédiaire de `screen.Post(func() { ... })`. Vous pouvez définir un `fluidui.Property` en toute sécurité depuis n’importe où. C’est pourquoi `BindVisible` et `BindMorphState` constituent généralement le moyen le plus simple de lancer quelque chose depuis une action.

## Animations réduites

Les personnes qui activent **Réduire les animations** dans les réglages de leur système ne devraient pas avoir à le demander à chaque application. À son ouverture, une fenêtre lit ce réglage, puis répercute ses modifications dans `UI.ReducedMotion`. Définissez vous-même ce champ pour proposer ce choix dans vos propres réglages. La prochaine modification du réglage système remplacera la valeur que vous avez définie.

Lorsque les animations réduites sont activées, rien ne bouge, mais chaque élément atteint tout de même son état final prévu :

| Fonctionnalité | Avec les animations réduites |
| --- | --- |
| Préréglages et entrées `MotionSpec` | L’état final, immédiatement. Les animations en boucle restent immobiles |
| `RemoveAnimated` | Supprime immédiatement |
| `BindVisible` avec une sortie | Masque immédiatement |
| Transitions de composants | Affiche ou masque immédiatement |
| `MorphComponent`, états de morphing, éléments partagés, morphings structurels | La destination, immédiatement |
| Transitions de scènes | La nouvelle page, immédiatement |
| Animation de texte | Texte ordinaire |
| Transitions de contrôles, indicateurs d’onglets, fenêtres contextuelles | Immédiatement |
| `OnFrame` | N’est plus appelée : une horloge s’arrête donc et la fenêtre se met en veille |
| Glissement avec `MotionSpec.Drag` | Fonctionne toujours, car c’est l’utilisateur qui effectue le déplacement |

Une fonction de dessin qui lit une horloge doit vérifier elle-même si les animations sont réduites. `OnFrame` s’en charge pour vous. Si vous utilisez `Widget.OnStep`, vérifiez `UI.ReducedMotion`, comme peut le faire un élément personnalisé avec `CustomElementContext.ReducedMotion`.

## Vérifiez votre travail

`wails3 shot` effectue le rendu avec les animations réduites activées : il montre donc l’état final des animations, et non leur mouvement. Pour observer les animations, exécutez l’application avec une adresse et enregistrez-la :

```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

Les outils `start_video` et `stop_video` enregistrent les images à mesure qu’elles sont dessinées, tandis que `input` appuie sur les boutons. Activez d’abord `show_input` pour que l’enregistrement montre les actions effectuées : un pointeur qui se déplace conformément aux événements `move` — avec `duration_ms`, il glisse —, les propres états de survol et d’appui de l’application sous ce pointeur, un cercle pour chaque clic et les touches saisies. C’est ainsi que les images de ce guide ont été réalisées sur un véritable GPU par `v3/internal/fluidui/scripts/motion-gifs.py`.

## Étapes suivantes

- [Préréglages, entrées et sorties](/experimental/fluidui/motion/enter-and-exit/)
- [Transitions et shaders](/experimental/fluidui/motion/transitions/)
- [Morphing entre états](/experimental/fluidui/motion/morphing/)
- [Passage d’un écran à l’autre](/experimental/fluidui/motion/scenes/)
- [Animation de texte, particules et verre](/experimental/fluidui/motion/text-and-effects/)
- [Animations dans les vues](/experimental/fluidui/motion/views/)
