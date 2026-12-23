---
title: "Transitions et shaders"
description: "Fondu, balayage, iris, dissolution, ondulation et shaders GPU personnalisés sur n’importe quel composant FluidUI"
slug: "experimental/fluidui/motion/transitions"
sourcePath: "experimental/fluidui/motion/transitions.md"
---

Une transition de composant agit sur les pixels de toute une sous-arborescence. Contrairement à `MotionSpec`, le composant conserve sa place dans la mise en page lorsqu’il est masqué : rien ne bouge autour de lui, et les widgets, leur contenu saisi ainsi que leur historique d’annulation sont tous conservés. Il devient inactif à mesure qu’il disparaît : il n’accepte alors aucune entrée et quitte l’arborescence d’accessibilité.

## Ajouter une transition

Attribuez une transition à l’élément, puis liez la valeur qui détermine son affichage :

<!-- compile: transition -->
```go
func transition() fluidui.Element {
	shown := fluidui.NewProperty(true)
	return fluidui.FlexColumn(
		tile("details", "Details").WithComponentTransition(fluidui.ComponentTransitionSpec{
			Effect: fluidui.TransitionIris,
			Timing: fluidui.Transition{Duration: .6, Easing: fluidui.EaseInOut},
		}).BindVisible(shown),
		fluidui.Button("Toggle").OnClick(func() { shown.Set(!shown.Get()) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/iris.gif" alt="Un iris se refermant sur une tuile" expand}

## Effets

| Effet | Résultat | Valeurs |
| --- | --- | --- |
| `TransitionFade` | Fondu | |
| `TransitionSlide` | Fondu et glissement | `Distance` en pixels, `Angle` en degrés |
| `TransitionScale` | Fondu et mise à l’échelle | `Scale`, la taille initiale |
| `TransitionBlur` | Fondu et flou | `Blur`, jusqu’à 64 pixels |
| `TransitionWipe` | Un bord droit le traverse | `Angle`, `Softness` |
| `TransitionIris` | Un cercle se referme vers le centre | `Softness` |
| `TransitionDissolve` | Dispersion en pixels | `Distance` (son intensité, 20 si elle vaut zéro), `Softness` |
| `TransitionPixelate` | Des blocs s’agrandissent | `Distance` (son intensité, 20 si elle vaut zéro), `Softness` |
| `TransitionRipple` | Des ondulations se propagent vers l’extérieur | `Distance` (son intensité, 20 si elle vaut zéro), `Softness` |
| `TransitionNone` | Immédiat | |
| `TransitionCustom` | Votre shader | Voir ci-dessous |

@image{src="/assets/guides/motion/effects.gif" alt="Dissolution, pixellisation et ondulation" expand}

Une valeur nulle utilise une valeur par défaut appropriée. `Timing` peut être une interpolation ou un `Spring`, et une interruption inverse la transition à partir de sa progression actuelle.

`UI.ConfigureComponentTransition` modifie l’effet d’un composant actif. `UI.SetComponentVisible` est la méthode appelée par `BindVisible`, `UI.ReplayComponentTransition` relance son apparition et `UI.ClearComponentTransition` le retire.

## Écrire votre propre shader

Un effet personnalisé est une fonction écrite en Kage, le langage de shaders d’Ebitengine, qui est compilé en Metal, HLSL ou GLSL selon la plateforme. Il s’exécute sur le GPU pour chaque pixel :

<!-- compile: shader -->
```go
const wave = `func Transition(uv vec2, progress float, params vec4, color vec4) vec4 {
	edge := uv.x + sin(uv.y*12.0)*params.x
	return color * (1.0 - smoothstep(progress-0.08, progress+0.08, edge))
}`

func shader() fluidui.Element {
	shown := fluidui.NewProperty(true)
	return fluidui.FlexColumn(
		tile("waved", "Wave").WithComponentTransition(fluidui.ComponentTransitionSpec{
			Effect: fluidui.TransitionCustom,
			Timing: fluidui.Transition{Duration: .7, Easing: fluidui.EaseInOut},
			Shader: &fluidui.TransitionShader{Name: "Wave", Source: wave, Parameters: [4]float32{.06}},
		}).BindVisible(shown),
		fluidui.Button("Toggle").OnClick(func() { shown.Set(!shown.Get()) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/shader.gif" alt="Un shader personnalisé balayant une tuile" expand}

Sur toute l’étendue du composant, `uv` va de 0 à 1, tandis que `progress` va de 0 lorsque le composant est masqué à 1 lorsqu’il est affiché. `color` est la couleur prémultipliée du composant à cet endroit ; la valeur renvoyée doit également être prémultipliée. `params` contient les quatre `Parameters`, qui peuvent changer sans aucune compilation.

Un shader est compilé lors de sa première utilisation, ce qui peut prendre un moment. La première exécution d’un shader long peut donc sauter quelques images. Une fois que la fenêtre commence à s’afficher, `ConfigureComponentTransition` le compile immédiatement et renvoie toute erreur de compilation sans modifier l’effet actif. Appelez-le donc depuis un bouton si vous préférez détecter l’erreur au plus tôt. Un shader défini pendant l’ouverture de la fenêtre est vérifié à la première image. Si le shader d’un widget échoue, celui-ci utilise un fondu à la place. La source est limitée à 64 Kio et jusqu’à 32 shaders compilés sont conservés simultanément.

Un shader déplace uniquement des pixels. Les clics sont reçus à l’emplacement défini par la mise en page. `wails3 shot` effectue le rendu avec des animations réduites et affiche donc le composant à la fin de sa transition.

Les shaders sont uniquement disponibles depuis Go. Un fichier de vue peut nommer un effet intégré, mais ne dispose d’aucune syntaxe pour définir un shader. Consultez [Mouvement dans les vues](/experimental/fluidui/motion/views/).

Suivant : [Transformation entre les états](/experimental/fluidui/motion/morphing/).
