---
title: "Themes und Skins"
description: "Ändere das Erscheinungsbild einer Anwendung mit einem Skin, einem eigenen Theme, hellen und dunklen Varianten sowie Animationen."
slug: "experimental/fluidui/themes"
sourcePath: "experimental/fluidui/themes.md"
---

Es gibt einen einzigen Satz von Widgets. Ein Skin ändert nur ihr Aussehen und ihre Bewegung, niemals ihre Funktion. Jeder Skin umfasst ein helles und ein dunkles Theme. Ein Fenster übernimmt das Erscheinungsbild deines Systems – auch wenn es sich ändert, während das Fenster geöffnet ist. Unter macOS passt sich auch seine Titelleiste an. Unter Linux ist dafür ein Desktop-Portal erforderlich, das das Erscheinungsbild meldet; Desktop-Umgebungen stellen ein solches Portal bereit. Eine View kann in ihrem `theme` mit `"mode": "light"` oder `"dark"` eines davon festlegen; neue Views verwenden `"system"`.

## Integrierte Skins

Es gibt zwei integrierte Erscheinungsbilder: `borealis` als Standard und `australis`. Probiere das andere aus, indem du `window.Content` eine Option hinzufügst und `github.com/wailsapp/wails/v3/pkg/fluidui/skins` importierst:

```go
Content: window.Content(notes, window.Skin(skins.Australis)),
```

## Eigenes Theme erstellen

Beschreibe für dein eigenes Theme die gewünschten Änderungen und verwende `window.Theme`. Ersetze `main` in der Notizen-App durch Folgendes:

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

@image{light="/assets/fluidui/themed-light.webp" dark="/assets/fluidui/themed-dark.webp" alt="Die Notizen-App mit einem eigenen Theme: violette Schaltflächen, stärker abgerundete Ecken und höhere Steuerelemente" expand}

### Wie ein Theme angewendet wird

Das Erscheinungsbild gehört zum Inhalt und nicht zum Fenster. Daher ist es eine Option von `window.Content`, und zwei Fenster können unterschiedliche Erscheinungsbilder haben. Jedes Steuerelement übernimmt das Theme, weil es dieselben Widgets verändert, statt sie zu ersetzen. Bei einem falsch geschriebenen Token werden die verfügbaren Namen gemeldet. Das Format entspricht den Theme-Dateien in [JSON-Views](/experimental/constructor/components-themes/#make-your-own-theme). Das Theme kann daher auch in einer eingebetteten Datei gespeichert werden.

## Textstärke

Text wird auf jeder Plattform gleich dargestellt, so wie Browser ihn unter macOS mit `-webkit-font-smoothing: antialiased` darstellen. Diese Einstellung verwenden auch VS Code und viele Web-Apps. Füge für die kräftigeren Striche der macOS-eigenen Schriftglättung, die standardmäßig in nativen Mac-Apps, Safari und Chrome verwendet wird, `window.FontSmoothing` hinzu:

```go
Content: window.Content(notes, window.FontSmoothing(fluidui.FontSmoothingMacOS)),
```

Dadurch wird heller Text auf dunklem Hintergrund am stärksten verdickt, größerer Text etwas stärker als kleiner – genau wie unter macOS. Nur die Strichstärke ändert sich: Schriftart, Schriftgröße und Position der einzelnen Glyphen bleiben gleich, sodass sich das Layout nicht verschiebt. Die Anpassung ist auf die Darstellung der mitgelieferten Schriftart Inter unter macOS abgestimmt. Ein Fenster liest die Einstellung beim Öffnen einmalig ein.

## Elemente animieren

Animationen sind in jedem Element und jedem Skin enthalten und müssen nicht eingerichtet werden. Am schnellsten kannst du alle Animationen in einer Tour kennenlernen, aus der du lesen und kopieren kannst. Sie besteht aus einem einzigen `main.go`:

```sh
wails3 init -n tour -t fluid-motion
```

### Ein vollständiges Beispiel

Die Tour behandelt die 97-Voreinstellungen, Ein- und Ausblenden, Komponentenübergänge und Shader, Morphing, Text, Partikel und Glas. Dies ist ein vollständiges Programm. Die Kachel erscheint mit einer Voreinstellung, wird beim Darüberfahren angehoben und lässt sich über die Schaltflächen mit ihrer Ausgangsanimation ausblenden oder durch Morphing auf eine andere Größe bringen:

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

@image{light="/assets/fluidui/motion-light.webp" dark="/assets/fluidui/motion-dark.webp" alt="Das Animationsbeispiel: eine Kachel mit „Ein- oder ausblenden“ und „Morphing“" expand}

### Was Animationen verändern

Animationen verändern die Darstellung. Daher bleiben Layout und Klickbereiche unverändert, bis eine Ausgangsanimation endet. Beim Morphing ändert sich die Komponente selbst, und ihre Steuerelemente funktionieren während der Bewegung weiter. Ein Fenster übernimmt die Systemeinstellung **Bewegung reduzieren**. Ist sie aktiviert, springt alles direkt in seinen Endzustand.

`wails3 shot` zeigt, wo eine Animation endet. JSON-Views definieren dieselbe Animation in einem [`motion`-Schlüssel](/experimental/constructor/more/#make-it-move-in-a-view). Eine vollständige Beschreibung findest du im [Animationsleitfaden](/experimental/fluidui/motion/). Die Datei `AGENTS.md` jedes Projekts erklärt einem Agenten, wie er sie verwendet.

Weiter: [Screenshots und KI-Agenten](/experimental/fluidui/agents/).
