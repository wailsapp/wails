---
title: "Animationen"
description: "Eine native Go-Oberfläche animieren: Voreinstellungen, Ein- und Ausblenden, Übergänge und Shader, Morphing, Text, Partikel und Glas"
slug: "experimental/fluidui/motion"
sourcePath: "experimental/fluidui/motion/index.md"
---

FluidUI zeichnet jedes Widget auf der GPU, sodass sich alles auf dem Bildschirm bewegen kann: Eine Karte kann mit einer benannten Voreinstellung eingeblendet werden, ein Panel kann sich in ein größeres verwandeln, während seine Steuerelemente weiterhin funktionieren, und eine Komponente kann mit einem Welleneffekt oder einem eigenen Shader ausgeblendet werden. Alles wird in Go umgesetzt, mit denselben Widgets und in jedem Skin. Für Ansichten muss kein zweites Animationssystem erlernt werden, und CSS ist nicht erforderlich.

@image{src="/assets/guides/motion/glass.webp" alt="Eine Milchglasscheibe über einer Partikelwelle, die sich in 3D dreht und ihre Farbe von Gold zu Türkis ändert; die Scheibe zeichnet die hinter ihr vorbeiziehende Welle unscharf" expand}

@note{type="caution" title="Experimentell"}
FluidUI ist ein optionales Experiment. [Aktivieren Sie es](/experimental/fluidui/#turn-it-on), bevor Sie dieser Seite folgen.

@end

## Zuerst ansehen

Am schnellsten sehen Sie all dies in der Tour. Sie besteht aus einem einzigen `main.go`, den Sie lesen und aus dem Sie kopieren können:

```sh
wails3 init -n tour -t fluid-motion
cd tour
wails3 dev
```

@image{src="/assets/guides/motion/tour.png" alt="Die Animationstour" expand}

## Das Passende auswählen

| Gewünschtes Ergebnis | Verwenden Sie | Layout |
| --- | --- | --- |
| Eine benannte Animation | [Voreinstellungen](/experimental/fluidui/motion/enter-and-exit/#presets) | Bleibt unverändert |
| Einblenden, Ausblenden oder auf Daraufzeigen und Drücken reagieren | [`MotionSpec`](/experimental/fluidui/motion/enter-and-exit/) | Bleibt bis zum Ende unverändert |
| Ein Wisch-, Irisblenden-, Auflösungs- oder Welleneffekt oder ein eigener Shader | [Komponentenübergänge](/experimental/fluidui/motion/transitions/) | Behält seine Position |
| Größe, Farbe und Radius gemeinsam ändern | [Morph-Zustände](/experimental/fluidui/motion/morphing/) | Bewegt sich mit |
| Ein Steuerelement zu einem anderen übergeordneten Element verschieben | [Gemeinsame Elemente](/experimental/fluidui/motion/morphing/#shared-elements) | Bewegt sich mit |
| Zwei Steuerelemente zu einem zusammenführen | [Strukturelle Morphs](/experimental/fluidui/motion/morphing/#structural-morphs) | Bewegt sich mit |
| Zwischen Bildschirmen wechseln, wobei übereinstimmende Elemente hinüberfliegen | [Szenenübergänge](/experimental/fluidui/motion/scenes/) | Die neue Seite nimmt seinen Platz ein |
| Text Buchstabe für Buchstabe bewegen | [Textanimation](/experimental/fluidui/motion/text-and-effects/#text) | Bleibt unverändert |
| Partikel, Glas, Wischeffekte und Filter | [Effekte](/experimental/fluidui/motion/text-and-effects/) | Bleibt unverändert |
| Beliebige dieser Funktionen ohne Go-Code | [Animationen in Ansichten](/experimental/fluidui/motion/views/) | |

Der Unterschied in der letzten Spalte ist wichtig. Die meisten Animationen ändern, was gezeichnet wird, nicht die Position der Elemente: Ein eingeblendetes Widget befindet sich bereits an seiner Position im Layout und nimmt dort Klicks an. Ein Morph ändert das Layout selbst, und die umgebenden Widgets folgen dieser Änderung.

## Die Benutzeroberfläche des Fensters

Für deklarative Animationen ist nur das Element erforderlich. Alles, was anhand seiner ID auf ein Widget einwirkt, läuft über `fluidui.UI` des Fensters, das Ihnen `window.WithView` beim Öffnen des Fensters bereitstellt:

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

Eine Aktion aus `Do` wird außerhalb des UI-Threads ausgeführt und erreicht diese Aufrufe daher über `screen.Post(func() { ... })`. Ein `fluidui.Property` kann sicher von überall gesetzt werden. Deshalb sind `BindVisible` und `BindMorphState` normalerweise die einfachere Möglichkeit, etwas aus einer Aktion heraus zu starten.

## Reduzierte Bewegung

Personen, die in ihren Systemeinstellungen **Bewegung reduzieren** aktivieren, sollten dies nicht für jede Anwendung erneut anfordern müssen. Ein Fenster liest die Einstellung beim Öffnen ein und übernimmt Änderungen in `UI.ReducedMotion`. Setzen Sie dieses Feld selbst, um die Auswahl in Ihren eigenen Einstellungen anzubieten. Die nächste Änderung der Systemeinstellung ersetzt den von Ihnen gesetzten Wert.

Bei aktivierter Bewegungsreduzierung bewegt sich nichts, und alles endet dennoch sofort dort, wo es sonst geendet hätte:

| Funktion | Bei reduzierter Bewegung |
| --- | --- |
| Voreinstellungen und `MotionSpec` Einblendungen | Sofort der Endzustand. Endlosschleifen-Animationen bleiben stehen |
| `RemoveAnimated` | Wird sofort entfernt |
| `BindVisible` mit einem Ausblendeffekt | Wird sofort ausgeblendet |
| Komponentenübergänge | Sofort ein- oder ausblenden |
| `MorphComponent`, Morph-Zustände, gemeinsame Elemente, strukturelle Morphs | Sofort das Ziel |
| Szenenübergänge | Sofort die neue Seite |
| Textanimation | Gewöhnlicher Text |
| Übergänge von Steuerelementen, Registerkartenindikatoren, Pop-ups | Sofort |
| `OnFrame` | Wird nicht mehr aufgerufen, sodass eine Uhr anhält und das Fenster in den Ruhezustand wechselt |
| Ziehen mit `MotionSpec.Drag` | Funktioniert weiterhin, weil der Benutzer die Bewegung ausführt |

Eine Zeichenfunktion, die eine Uhr liest, muss selbst prüfen, ob die Bewegungsreduzierung aktiviert ist. `OnFrame` übernimmt dies für Sie. Wenn Sie `Widget.OnStep` verwenden, prüfen Sie `UI.ReducedMotion`, wie es ein benutzerdefiniertes Element mit `CustomElementContext.ReducedMotion` tun kann.

## Ergebnis prüfen

`wails3 shot` zeichnet mit aktivierter Bewegungsreduzierung und zeigt daher das Ende der Bewegung, nicht die Bewegung selbst. Um die Bewegung anzusehen, führen Sie die Anwendung mit einer Adresse aus und zeichnen Sie sie auf:

```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

Die Werkzeuge `start_video` und `stop_video` zeichnen Frames während des Zeichnens auf, und `input` drückt Schaltflächen. Aktivieren Sie zuerst `show_input`, damit die Aufzeichnung zeigt, was ausgeführt wurde: einen Zeiger, der sich entsprechend den `move`-Ereignissen bewegt (mit `duration_ms` gleitet er), die darunterliegenden Daraufzeige- und Gedrückt-Zustände der Anwendung, einen Ring für jeden Klick und die eingegebenen Tasten. So wurden die Bilder in diesem Leitfaden auf einer echten GPU mit `v3/internal/fluidui/scripts/motion-gifs.py` erstellt.

## Nächste Schritte

- [Voreinstellungen sowie Ein- und Ausblendungen](/experimental/fluidui/motion/enter-and-exit/)
- [Übergänge und Shader](/experimental/fluidui/motion/transitions/)
- [Morphing zwischen Zuständen](/experimental/fluidui/motion/morphing/)
- [Zwischen Bildschirmen wechseln](/experimental/fluidui/motion/scenes/)
- [Textanimation, Partikel und Glas](/experimental/fluidui/motion/text-and-effects/)
- [Animationen in Ansichten](/experimental/fluidui/motion/views/)
