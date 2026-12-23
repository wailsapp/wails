---
title: "Hintergründe"
description: "Versehen Sie beliebige Container in Go und in einer JSON-View mit einer Farbe, einem Farbverlauf oder einem Bild und verwenden Sie dabei Theme-Farben, die dem hellen und dunklen Modus folgen"
slug: "experimental/fluidui/backgrounds"
sourcePath: "experimental/fluidui/backgrounds.md"
---

Jedes Element kann mit nur einer Zeile eine Farbe, einen Farbverlauf oder ein Bild als Hintergrund erhalten:

<!-- compile: note -->
```go
func note() fluidui.Element {
	return fluidui.Card(fluidui.Text("Notes")).Background(fluidui.Solid(fluidui.ColorMuted)).Radius(12)
}
```

@image{light="/assets/fluidui/bg-note-light.webp" dark="/assets/fluidui/bg-note-dark.webp" alt="Eine Karte mit der gedämpften Farbe als Hintergrund" expand}

@note{type="caution" title="Experimentell"}
FluidUI ist ein optionales Experiment. [Aktivieren Sie es](/experimental/fluidui/#turn-it-on), bevor Sie dieser Seite folgen.
@end

`Background` dient der Darstellung, nicht dem Layout: Es ändert nicht die Größe eines Elements. `Fill` ist der Layout-Modifikator und hat damit nichts zu tun.

Bei einem `Card`, `Dialog`, `Sheet`, `Popover` oder `HoverCard` ersetzt `Background` nur die Füllung. Rahmen, Schatten und Ecken des Skins bleiben erhalten und passen sich einem Wechsel des Skins oder Themes an.

## Ein vollständiges Programm

Dies ist eine vollständige Anwendung mit zwei Hintergründen, einer Theme-Farbe auf einer Karte und einem Farbverlauf auf einem Banner:

<!-- compile: background -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Card(fluidui.Text("A note").Weight(600)).Background(fluidui.Solid(fluidui.ColorMuted)).Radius(12),
			fluidui.FlexColumn().Height(fluidui.Px(120)).Fluid().Radius(16).
				Background(fluidui.LinearFill(135, fluidui.ColorPrimary, fluidui.RGB(0x7c3aed))).Shadow(fluidui.Elevation(2)...),
		).Padding(24).Gap(16)
	}

	app := application.New(application.Options{
		Name: "background",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "background", Width: 420, Height: 320,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/bg-background-light.webp" dark="/assets/fluidui/bg-background-dark.webp" alt="Das ausgeführte vollständige Programm: eine Karte in der gedämpften Theme-Farbe und ein Banner mit einem Farbverlauf von der Primärfarbe zu Violett sowie einem Schatten" expand}

### Die Füllfunktionen

`fluidui.Solid` ist eine einzelne Farbe, `fluidui.LinearFill` ein Farbverlauf mit einem CSS-Winkel und `fluidui.RadialFill` ein Farbverlauf vom Mittelpunkt aus. `fluidui.BitmapFill` bedeckt das Rechteck mit einem Bild, während `fluidui.TileFill` ein Bild wiederholt. Beide können mit `Over` über einer Farbe liegen. `Background`, `Radius`, `Border` und `Shadow` funktionieren in beliebiger Reihenfolge; keine dieser Funktionen ändert das Layout. `fluidui.ColorPrimary` und die anderen Theme-Farben folgen dem hellen und dunklen Modus, auch als Stopps in einem Farbverlauf. Ein `Background` auf einem `Card` oder `Dialog` ersetzt dessen Füllung. Der Skin behält seinen Rahmen, Schatten und seine Ecken, sofern Sie diese nicht ebenfalls festlegen. Untergeordnete Elemente werden nur dann an abgerundeten Ecken abgeschnitten, wenn Sie `ClipContent` aufrufen.

### Alle Beispiele ausführen

Um alles auf dieser Seite in einem einzigen Fenster anzuzeigen, führen Sie Folgendes aus `v3`:

```sh
go run ./internal/fluidui/examples/backgrounds
```

## Farben

`fluidui.Solid` akzeptiert einen beliebigen `color.Color` oder eine Theme-Farbe, die dem Theme folgt:

<!-- compile: solid -->
```go
func solid() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(80, 80).Background(fluidui.Solid(fluidui.RGB(0x1e3a8a))),
		fluidui.FlexColumn().Size(80, 80).Background(fluidui.Solid(fluidui.ColorPrimary)),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-solid-light.webp" dark="/assets/fluidui/bg-solid-dark.webp" alt="Zwei Rechtecke, eines in einer eigenen Farbe und eines in der Primärfarbe des Themes" expand}

Eine Theme-Farbe wird bei jedem Zeichnen neu ermittelt, sodass für den hellen und dunklen Modus kein eigener Code erforderlich ist. Es gibt jeweils eine für `ColorBackground`, `ColorForeground`, `ColorCard`, `ColorPopover`, `ColorPrimary`, `ColorSecondary`, `ColorMuted`, `ColorMutedForeground`, `ColorAccent`, `ColorDestructive`, `ColorBorder` und `ColorSidebar`. Ein in Go aus einem Theme entnommener Wert wie `theme.Primary` ist eine gewöhnliche Farbe und bleibt unverändert.

## Farbverläufe

`fluidui.LinearFill` akzeptiert einen Winkel in CSS-Grad: 0 verläuft nach oben, 90 nach rechts und 180 nach unten. `fluidui.RadialFill` ist die standardmäßige CSS-Ellipse vom Mittelpunkt aus. Beide akzeptieren zwei bis acht gleichmäßig verteilte Farben; auch Theme-Farben können als Stopps dienen:

<!-- compile: gradients -->
```go
func gradients() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(160, 80).Background(fluidui.LinearFill(135, fluidui.ColorPrimary, fluidui.RGB(0x7c3aed))),
		fluidui.FlexColumn().Size(160, 80).Background(fluidui.RadialFill(fluidui.RGB(0xfde68a), fluidui.RGB(0xf97316))),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-gradients-light.webp" dark="/assets/fluidui/bg-gradients-dark.webp" alt="Ein linearer Farbverlauf von der Primärfarbe zu Violett und ein radialer Farbverlauf von Bernstein aus" expand}

### Farbverlaufsstopps

`fluidui.Stop` platziert eine Farbe zwischen 0 und 1; die umgebenden Farben werden wie in CSS verteilt. Zwei Stopps an derselben Position erzeugen eine harte Kante:

<!-- compile: stops -->
```go
func stops() fluidui.Element {
	return fluidui.FlexColumn().Size(240, 40).Background(fluidui.LinearFill(90,
		fluidui.RGB(0x0ea5e9), fluidui.Stop(.4, fluidui.RGB(0x0ea5e9)), fluidui.Stop(.4, fluidui.ColorAccent), fluidui.ColorAccent))
}
```

@image{light="/assets/fluidui/bg-stops-light.webp" dark="/assets/fluidui/bg-stops-dark.webp" alt="Eine mit Farbverlaufsstopps gezeichnete Fortschrittsanzeige" expand}

Für alle anderen Fälle legen Sie `fluidui.Paint{Gradient: &fluidui.Gradient{...}}` selbst fest. `fluidui.Gradient` kann an beliebigen Stellen im Rechteck beginnen und enden; die Variante `CircleGradient` ist unabhängig von der Form des Rechtecks ein echter Kreis.

## Bilder

`fluidui.BitmapFill` bedeckt das Rechteck mit einem zentrierten Bild, das unter Beibehaltung seines Seitenverhältnisses zugeschnitten wird – passend für Fotos. `fluidui.TileFill` wiederholt ein Bild in seiner natürlichen Größe – passend für Muster. Laden Sie eine Bitmap einmal und verwenden Sie sie gemeinsam:

<!-- compile: setup -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

var photo, paper *fluidui.Bitmap

func main() {
	var err error
	if photo, err = fluidui.LoadBitmap("photo.jpg"); err != nil {
		log.Fatal(err)
	}
	if paper, err = fluidui.LoadBitmap("paper.png"); err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Backgrounds",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Backgrounds", Width: 720, Height: 480,
		Content: window.Content(images),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

<!-- compile: images -->
```go
func images() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(240, 160).Background(fluidui.BitmapFill(photo)).Radius(16),
		fluidui.FlexColumn().Size(240, 160).Background(fluidui.TileFill(paper)),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-images-light.webp" dark="/assets/fluidui/bg-images-dark.webp" alt="Ein Foto, das ein Rechteck mit abgerundeten Ecken bedeckt, und ein über ein anderes Rechteck gekacheltes Papiermuster" expand}

### Anpassung, Wiederholung und Position

`Fit` akzeptiert denselben `fluidui.ImageFit` wie ein Bild. `Repeat` akzeptiert `fluidui.Repeat`, `fluidui.RepeatX`, `fluidui.RepeatY` oder `fluidui.NoRepeat`. `Position` positioniert das Bild wie CSS-Prozentwerte, von 0,0 oben links bis 1,1 unten rechts. Jede Funktion gibt eine neue Darstellung zurück, sodass sich eine Bitmap auf vielfältige Weise verwenden lässt:

<!-- compile: placed -->
```go
func placed() fluidui.Element {
	return fluidui.FlexColumn().Size(320, 80).Background(fluidui.BitmapFill(photo).Position(.5, 0))
}
```

@image{light="/assets/fluidui/bg-placed-light.webp" dark="/assets/fluidui/bg-placed-dark.webp" alt="Ein Banner, das den oberen Teil des Fotos zeigt" expand}

<!-- compile: band -->
```go
func band() fluidui.Element {
	return fluidui.FlexColumn().Size(320, 80).Background(fluidui.TileFill(paper).Repeat(fluidui.RepeatX))
}
```

@image{light="/assets/fluidui/bg-band-light.webp" dark="/assets/fluidui/bg-band-dark.webp" alt="Das nur über einen Streifen wiederholte Papiermuster" expand}

### In die Anwendung eingebettete Bilder

`fluidui.LoadBitmap` liest eine Datei zur Laufzeit der Anwendung ein. Die Datei muss daher zusammen mit der Anwendung ausgeliefert werden. Um Bilder stattdessen in die Anwendung einzubetten, verwenden Sie das Go-Paket `embed` und decodieren Sie sie mit `fluidui.DecodeBitmap`, das jeden Reader akzeptiert. Die Bilder befinden sich dann unabhängig vom Speicherort der Anwendung in der Binärdatei:

<!-- compile: embedded -->
```go
package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// pictures is the images folder beside this file, built into the application.
//
//go:embed images
var pictures embed.FS

// picture decodes one of them. PNG, JPEG and GIF need nothing more.
func picture(name string) *fluidui.Bitmap {
	file, err := pictures.Open("images/" + name)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	bitmap, err := fluidui.DecodeBitmap(file)
	if err != nil {
		log.Fatalf("%s: %v", name, err)
	}
	return bitmap
}

func main() {
	photo, paper := picture("photo.jpg"), picture("paper.png")
	content := func() fluidui.Element {
		return fluidui.FlexRow(
			fluidui.FlexColumn().Size(240, 160).Background(fluidui.BitmapFill(photo)).Radius(16),
			fluidui.FlexColumn().Size(240, 160).Background(fluidui.TileFill(paper)),
		).Gap(8).Padding(24)
	}
	app := application.New(application.Options{
		Name: "Embedded",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Embedded", Width: 560, Height: 240,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Decodieren Sie jedes Bild wie hier nur einmal und verwenden Sie die Bitmap gemeinsam. Ein `Background`, das sie benennt, verursacht keine zusätzlichen Kosten. Die Bilder einer View werden automatisch eingebettet. Siehe [In einer View](#in-einer-view).

### Wie Bilder gezeichnet werden

Mit `fluidui.ImageNone` entspricht ein logisches Pixel einem Bildpixel; dies verwendet auch `TileFill`. Bei einem großen Bild in einem kleinen Rechteck wird einmalig nur die für das Rechteck erforderliche Verkleinerung hochgeladen. Dadurch bleibt das Bild unverändert und verursacht nur den Aufwand des Rechtecks. Eine Bitmap wird in der vom Rechteck angezeigten Größe gezeichnet. Verkleinerungen werden bei der ersten Verwendung erzeugt und aufbewahrt.

## Ebenen

Wie in CSS enthält eine Darstellung eine Farbe, darüber einen Farbverlauf und über beiden ein Bild. `Over` legt eine Darstellung über eine andere, sodass durch ein transparentes Bild oder einen transparenten Stopp die darunterliegende Darstellung sichtbar ist:

<!-- compile: layers -->
```go
func layers() fluidui.Element {
	scrim := fluidui.LinearFill(180, color.NRGBA{}, color.NRGBA{A: 180})
	return fluidui.FlexColumn(fluidui.Text("Welcome")).Size(320, 120).Padding(16).
		Background(fluidui.BitmapFill(paper).Over(scrim.Over(fluidui.Solid(fluidui.ColorCard)))).Radius(16)
}
```

@image{light="/assets/fluidui/bg-layers-light.webp" dark="/assets/fluidui/bg-layers-dark.webp" alt="Ein Bild als Ebene über einer Farbe" expand}

## Rahmen, Schatten und Radius

`Border` und `Shadow` können in beliebiger Reihenfolge mit `Background` und `Radius` kombiniert werden. Ein Rahmen akzeptiert eine Darstellung und kann daher einen Farbverlauf, aber kein Bild verwenden. Ein Bild führt bei `AddTree` zu einer entsprechenden Fehlermeldung. `fluidui.Elevation` erzeugt einen Schatten anhand einer Stufe. Bei einem Widget, das ein Panel zeichnet, ersetzt jede dieser Funktionen den jeweiligen Teil des Panels und überlässt den Rest dem Skin.

<!-- compile: framed -->
```go
func framed() fluidui.Element {
	return fluidui.FlexColumn().Size(200, 120).
		Radius(14).
		Background(fluidui.Solid(fluidui.ColorCard)).
		Border(1, fluidui.Solid(fluidui.ColorBorder)).
		Shadow(fluidui.Elevation(2)...)
}
```

@image{light="/assets/fluidui/bg-framed-light.webp" dark="/assets/fluidui/bg-framed-dark.webp" alt="Eine Karte mit eigenem Rahmen, Schatten und abgerundeten Ecken" expand}

`WithSurface` legt einen vollständigen `fluidui.SurfaceStyle` auf einmal fest und ersetzt den bisherigen Inhalt einschließlich des Panels des Skins.

## Untergeordnete Elemente an den Ecken abschneiden

Ohne ausdrückliche Anforderung wird nichts abgeschnitten. `ClipContent` hält die untergeordneten Elemente eines Elements innerhalb seines abgerundeten Rechtecks, sodass ein Bild oder ein randloses untergeordnetes Element an den Ecken endet:

<!-- compile: clipped -->
```go
func clipped() fluidui.Element {
	return fluidui.Card(
		fluidui.Image(photo).Fit(fluidui.ImageCover).Fluid().Height(fluidui.Px(120)),
		fluidui.Text("A long way down"),
	).Padding(0).ClipContent()
}
```

@image{light="/assets/fluidui/bg-clipped-light.webp" dark="/assets/fluidui/bg-clipped-dark.webp" alt="Ein über einer Beschriftung angeordnetes Foto, das an den abgerundeten Ecken seiner Karte abgeschnitten ist" expand}

Die Ecken entsprechen dem `Radius` des Elements oder denen des vom Skin gezeichneten Panels. Untergeordnete Elemente enden innerhalb des Rahmens, sodass dieser vollständig erhalten bleibt; der eigene Schatten des Elements liegt außerhalb des Ausschnitts. Ein Klick auf den abgeschnittenen Bereich erreicht das untergeordnete Element nicht. Das Layout ändert sich nicht, und ein untergeordnetes Element, das ein Overlay öffnet, öffnet es weiterhin über allem anderen.

## In einer View

`background` akzeptiert in einer JSON-View für Farben, `linear-gradient(...)`, `radial-gradient(...)` und `url(file)` dieselben Werte wie in CSS:

<!-- view: gradient -->
```json
{ "id": "banner", "type": "column", "style": {
  "height": "120px", "border-radius": "12px",
  "background": "linear-gradient(135deg, var(--w-accent), #7c3aed)"
} }
```

### Bilder in einer View

`url(file)` bezeichnet eine Datei aus dem Ordner der View. Speichern Sie Bilder im Ordner
`views/assets` des Projekts und referenzieren Sie sie als `url(assets/photo.jpg)`. Dieser Ordner wird zusammen mit
den Views eingebettet, sodass die Bilder auch in der erstellten Anwendung enthalten sind. PNG-, JPEG- und GIF-Dateien, die direkt neben den
Views liegen, werden ebenfalls gebündelt. Ein Bild an einem anderen Speicherort wird möglicherweise angezeigt, während Sie an der View arbeiten,
aber nicht in die Binärdatei aufgenommen.

### Größe, Wiederholung und Position

Ein Bild wird wie in CSS in seiner natürlichen Größe oben links platziert und wiederholt. Für ein Foto empfiehlt sich daher `background-size`:

<!-- view: photo -->
```json
{ "id": "hero", "type": "column", "style": {
  "height": "200px",
  "background": "url(assets/photo.jpg)",
  "background-size": "cover",
  "background-repeat": "no-repeat",
  "background-position": "center"
} }
```

| Eigenschaft | Werte |
| --- | --- |
| `background` | Eine Farbe, ein Verlauf, `url(file)` oder mehrere Ebenen daraus |
| `background-color` | Eine Farbe unter dem Inhalt von `background` |
| `background-size` | `auto`, `cover`, `contain` oder `100% 100%` |
| `background-repeat` | `repeat`, `no-repeat`, `repeat-x` oder `repeat-y` |
| `background-position` | Schlüsselwörter oder Prozentwerte wie `center`, `top left` oder `50% 25%` |
| `overflow` | `hidden` oder `clip` hält die untergeordneten Elemente wie `ClipContent` innerhalb des abgerundeten Rahmens. Standardwert ist `visible` |

### Ebenen und Verläufe

Ebenen werden wie in CSS gelesen, wobei die letzte eine Farbe enthält. Ein Bild liegt über einem Verlauf:

<!-- view: layers -->
```json
{ "id": "layered", "type": "column", "style": {
  "height": "120px",
  "background": "url(assets/leaf.png), var(--w-surface) linear-gradient(90deg, #7c3aed88, #7c3aed00)"
} }
```

Für Verlaufswinkel sind `deg`, `grad`, `rad` oder `turn` sowie `to right`, `to top left` und Ähnliches zulässig. Die Positionen der Farbstopps sind Prozentwerte von 0 % bis 100 %. Radiale Verläufe akzeptieren `circle` oder `ellipse` sowie `at` mit einer Position. `conic-gradient`, `repeating-linear-gradient`, Stopps in Pixeln und Größen wie `closest-side` werden nicht gezeichnet; eine Ansicht, die eines davon verwendet, weist darauf hin.

### Theme-Token

Theme-Token können überall dort verwendet werden, wo eine Farbe zulässig ist, und übernehmen Theme-Änderungen – auch in Verlaufsstopps sowie in einer Listenzeile oder einem Binding ebenso wie aus der Datei:

| Token | Farben |
| --- | --- |
| `--w-bg` | der Seitenhintergrund |
| `--w-surface` | der Hintergrund einer Karte oder eines Panels |
| `--w-surface-2` | der zurückhaltendere Hintergrund eines Panels, der gedämpfte Hintergrund |
| `--w-text` | Text |
| `--w-muted`, `--w-muted-foreground` | zurückhaltenderer Text, wie ihn die Eigenschaft `muted` eines Textes zeichnet |
| `--w-accent` | die Markenfarbe |
| `--w-border` | Rahmen und Trennlinien |
| `--w-danger` | Fehler und nicht rückgängig zu machende Aktionen |

`--w-muted` ist eine Textfarbe. Als Hintergrund hebt sie sich daher nicht vom darauf liegenden Text ab. Verwenden Sie deshalb `--w-surface-2`, wie von `wails3 edit check` empfohlen.

### Karten und Bilddateien

Für `card`, `dialog` oder `sheet` folgt eine Ansicht derselben Regel: `background` ersetzt die Füllung; Rahmen, Schatten und Ecken stammen aus dem Skin, sofern `border`, `box-shadow` oder `border-radius` nichts anderes festlegen. Verwenden Sie zum Scrollen überlaufender Inhalte eine `scroll`-Komponente: `overflow` beschneidet den Inhalt lediglich.

Eine `url` findet ihre Datei genauso wie `src` einer Bildkomponente: neben der Ansicht oder in `assets/`. Sie wird auf dieselbe Weise in die Anwendung eingebunden. Eine laufende `wails3 dev` zeigt Änderungen an der gespeicherten Datei sofort an; eine nicht auffindbare Datei wird auf `background` mit derselben Meldung gemeldet. Unter einem fehlenden Bild liegende Inhalte werden weiterhin gezeichnet.

## Was ein Hintergrund nicht bewirkt

- **Untergeordnete Elemente werden nicht beschnitten.** Ein untergeordnetes Element, das bis in eine abgerundete Ecke reicht, wird darüber gezeichnet, sofern das Element nicht über `ClipContent` verfügt.
- **Steuerelemente verwenden Farben.** Schaltflächen, Eingabefelder und ähnliche Elemente füllen sich selbst. Daher meldet eine Ansicht einen Verlauf oder ein Bild auf einem solchen Element und fordert einen umgebenden Container an. In Go liegt ein `Background` auf einem solchen Element unter der von ihm gezeichneten Füllung.
- **Ein Bild pro Zeichenvorgang.** Bei einem Morph zwischen zwei Bildern wird das erste ausgeblendet, am Mittelpunkt werden die darunterliegende Farbe und der Verlauf sichtbar und anschließend wird das nächste Bild eingeblendet. Ein gespeicherter Morph-Snapshot bewahrt die Einpassung und Position eines Bildes, nicht dessen Pixel.
- **FluidUI-Fenster zeichnen alles davon.** Im CPU-Renderer von FluidUI wird ein Verlauf vollständig gezeichnet, ein Bild jedoch nur einmal und ohne Kachelung.

Weiter: [Bewegung](/experimental/fluidui/motion/).
