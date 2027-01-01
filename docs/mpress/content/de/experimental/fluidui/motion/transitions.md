---
title: "Übergänge und Shader"
description: "Überblenden, Wischen, Irisblenden, Auflösen, Wellen und benutzerdefinierte GPU-Shader für jede FluidUI-Komponente"
slug: "experimental/fluidui/motion/transitions"
sourcePath: "experimental/fluidui/motion/transitions.md"
---

Ein Komponentenübergang wirkt auf die Pixel eines gesamten Teilbaums. Anders als `MotionSpec` behält die Komponente im ausgeblendeten Zustand ihren Platz im Layout, sodass sich nichts in ihrer Umgebung verschiebt und alle Widgets, ihre Eingaben sowie ihr Rückgängig-Verlauf erhalten bleiben. Beim Ausblenden wird sie inaktiv, nimmt daher keine Eingaben an und wird aus dem Barrierefreiheitsbaum entfernt.

## Übergang hinzufügen

Weise dem Element einen Übergang zu und binde die Eigenschaft, die seine Sichtbarkeit steuert:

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

@image{src="/assets/guides/motion/iris.gif" alt="Eine Irisblende schließt sich über einer Kachel" expand}

## Effekte

| Effekt | Wirkung | Parameter |
| --- | --- | --- |
| `TransitionFade` | Blendet über | |
| `TransitionSlide` | Blendet über und verschiebt | `Distance` in Pixeln, `Angle` in Grad |
| `TransitionScale` | Blendet über und skaliert | `Scale`, die Ausgangsgröße |
| `TransitionBlur` | Blendet über und zeichnet weich | `Blur`, bis zu 64 Pixel |
| `TransitionWipe` | Eine gerade Kante läuft darüber | `Angle`, `Softness` |
| `TransitionIris` | Ein Kreis schließt sich zum Mittelpunkt hin | `Softness` |
| `TransitionDissolve` | Zerstreut sich in Pixel | `Distance` (die Stärke, bei null 20), `Softness` |
| `TransitionPixelate` | Blöcke wachsen | `Distance` (die Stärke, bei null 20), `Softness` |
| `TransitionRipple` | Breitet sich wellenförmig nach außen aus | `Distance` (die Stärke, bei null 20), `Softness` |
| `TransitionNone` | Sofort | |
| `TransitionCustom` | Eigener Shader | Siehe unten |

@image{src="/assets/guides/motion/effects.gif" alt="Auflösen, Verpixeln und Wellen" expand}

Für Werte von null wird eine sinnvolle Voreinstellung verwendet. `Timing` kann ein Tween oder ein `Spring` sein; bei einer Unterbrechung wird der Übergang vom aktuellen Fortschritt aus umgekehrt.

`UI.ConfigureComponentTransition` ändert den Effekt einer laufenden Komponente. `UI.SetComponentVisible` wird von `BindVisible` aufgerufen, `UI.ReplayComponentTransition` spielt ihn erneut als Einblendung ab und `UI.ClearComponentTransition` entfernt ihn.

## Eigenen Shader schreiben

Ein benutzerdefinierter Effekt ist eine Funktion in Kage, der Shading-Sprache von Ebitengine, die für die jeweilige Plattform in Metal, HLSL oder GLSL kompiliert wird. Sie wird für jedes Pixel auf der GPU ausgeführt:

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

@image{src="/assets/guides/motion/shader.gif" alt="Ein benutzerdefinierter Shader wischt über eine Kachel" expand}

`uv` verläuft über die Komponente von 0 bis 1 und `progress` von 0 im ausgeblendeten Zustand bis 1 im eingeblendeten Zustand. `color` ist die vormultiplizierte Farbe der Komponente an diesem Punkt; auch der zurückgegebene Wert muss vormultipliziert sein. `params` enthält die vier `Parameters`, die sich ändern lassen, ohne etwas zu kompilieren.

Ein Shader wird bei seiner ersten Verwendung kompiliert. Das kann einen Moment dauern, sodass bei der ersten Wiedergabe eines langen Shaders einige Frames übersprungen werden können. Sobald das Fenster gerendert wird, kompiliert `ConfigureComponentTransition` ihn sofort und gibt einen Kompilierungsfehler zurück, ohne den aktiven Effekt zu ändern. Rufen Sie die Funktion daher über eine Schaltfläche auf, wenn Sie Fehler lieber frühzeitig erkennen möchten. Ein Shader, der gesetzt wird, während sich das Fenster noch öffnet, wird beim ersten Frame geprüft. Schlägt der Shader eines Widgets fehl, wird ersatzweise ein Überblendeffekt verwendet. Der Quelltext ist auf 64 KiB begrenzt, und es werden gleichzeitig bis zu 32 kompilierte Shader vorgehalten.

Ein Shader verschiebt Pixel und nichts anderes. Klicks werden dort registriert, wo es das Layout vorgibt. `wails3 shot` rendert mit reduzierter Bewegung und zeigt die Komponente daher am Ende ihres Übergangs an.

Shader sind nur über Go verfügbar. Eine View-Datei kann einen integrierten Effekt angeben, bietet jedoch keine Möglichkeit, einen Shader zu definieren. Siehe [Bewegung in Views](/experimental/fluidui/motion/views/).

Als Nächstes: [Morphing zwischen Zuständen](/experimental/fluidui/motion/morphing/).
