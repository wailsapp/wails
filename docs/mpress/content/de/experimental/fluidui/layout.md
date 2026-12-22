---
title: "Layout"
description: "Ein FluidUI-Fenster anordnen: Zeilen und Spalten, Abstände, Größen, Umbruch, Raster, Bildlauf und schmale Bildschirme."
slug: "experimental/fluidui/layout"
sourcePath: "experimental/fluidui/layout.md"
---

Das Layout in FluidUI basiert wie in CSS auf Flexbox, kommt jedoch ohne Stylesheet aus. Sie ordnen Elemente in Zeilen und Spalten an und rufen Methoden auf ihnen auf, um Abstände und Größen festzulegen. Wenn Sie noch kein Fenster erstellt haben, beginnen Sie mit dem [Schnellstart](/experimental/fluidui/first-app/).

## Zeilen und Spalten

`fluidui.FlexRow` ordnet seine Kindelemente von links nach rechts an, `fluidui.FlexColumn` von oben nach unten. Beide akzeptieren eine beliebige Anzahl von Elementen, einschließlich weiterer Zeilen und Spalten:

```go
fluidui.FlexColumn(
	fluidui.Text("Delete this file?"),
	fluidui.FlexRow(
		fluidui.Button("Cancel").Variant(fluidui.Outline),
		fluidui.Button("Delete").Variant(fluidui.Destructive),
	).Gap(8),
).Gap(12).Padding(24)
```

Das äußerste Element füllt das Fenster aus, sofern Sie ihm keine eigene Breite oder Höhe zuweisen.

@image{light="/assets/fluidui/guides/layout-rows-columns-light.webp" dark="/assets/fluidui/guides/layout-rows-columns-dark.webp" alt="Links eine FlexRow mit den Kästen 1, 2 und 3 nebeneinander; rechts eine FlexColumn mit denselben Kästen untereinander"}

## Zwischenraum und Innenabstand

`Gap` ist der Abstand zwischen Kindelementen. `Padding` ist der Abstand innerhalb der Kanten eines Elements und `Margin` der Abstand außerhalb davon. Größen werden in logischen Pixeln angegeben und sehen daher auf einem hochauflösenden Bildschirm gleich aus.

`Padding` und `Margin` akzeptieren einen Wert für alle Seiten, zwei Werte zuerst für oben und unten und dann für links und rechts oder vier Werte für oben, rechts, unten und links. Jede andere Anzahl von Werten wird ignoriert. Mit `GapXY(row, column)` erhalten Zeilen und Spalten unterschiedliche Zwischenräume.

@image{light="/assets/fluidui/guides/layout-gap-padding-light.webp" dark="/assets/fluidui/guides/layout-gap-padding-dark.webp" alt="Eine Zeile mit drei Kästen in einem schattierten Container: Der 24 Pixel breite Rand um sie herum ist als Padding(24) und die 12 Pixel breiten Abstände zwischen ihnen sind als Gap(12) gekennzeichnet"}

## Methodenverkettung und FlexStyle

In den Anleitungen werden Methoden verkettet. Die [Komponentenseiten](/experimental/fluidui/reference/components/) verwenden stattdessen häufig `fluidui.NewFlex` mit einem `fluidui.FlexStyle`. Beide erzeugen dasselbe:

```go
fluidui.FlexColumn(title).Gap(12).Padding(24).Align(fluidui.AlignCenter)

fluidui.NewFlex(fluidui.FlexStyle{
	Direction:  fluidui.Column,
	Gap:        12,
	Padding:    fluidui.AllEdges(24),
	AlignItems: fluidui.AlignCenter,
}, title)
```

| Methode | Feld von `FlexStyle` |
| --- | --- |
| `FlexRow`, `FlexColumn` | `Direction: fluidui.Row` oder `fluidui.Column` |
| `Gap(12)` | `Gap: 12` |
| `Padding(24)` | `Padding: fluidui.AllEdges(24)` |
| `Align(a)` | `AlignItems: a` |
| `AlignSelf(a)` | `AlignSelf: a` |
| `Justify(j)` | `Justify: j` |
| `Wrap()` | `Wrap: fluidui.Wrap` |
| `Grow(1)` | `Grow: 1` |
| `NoShrink()` | `NoShrink: true` |
| `Basis(l)`, `Width(l)`, `Height(l)` | `Basis: l`, `Width: l`, `Height: l` |

Ein leer gelassenes `FlexStyle` ist eine Zeile. `WithFlex(style)` ersetzt den gesamten Layoutstil eines Elements, sodass nicht angegebene Felder zurückgesetzt werden. Wenn Sie nur eine Eigenschaft ändern möchten, verwenden Sie stattdessen deren Methode.

## Größen

Ein Element ist so groß, wie es sein Inhalt erfordert, sofern Sie nichts anderes festlegen. Eine Größe ist ein `fluidui.Length`:

- `fluidui.Px(280)` ist eine feste Anzahl logischer Pixel.
- `fluidui.Percent(50)` entspricht der Hälfte des Elternelements. Schreiben Sie `50`, nicht `0.5`.
- `fluidui.TextPx(32)` funktioniert wie `Px`, wächst jedoch mit der Textgröße des Systems. Verwenden Sie es für die Höhe eines Steuerelements, das Text enthält.

Übergeben Sie einen solchen Wert an `Width`, `Height`, `MinWidth`, `MaxWidth`, `MinHeight` oder `MaxHeight`. Es gibt außerdem Kurzformen:

| Methode | Funktion |
| --- | --- |
| `Size(48, 48)` | Legt Breite und Höhe in Pixeln fest |
| `Fluid()` | Breite von 100 % |
| `Fill()` | Breite und Höhe von 100 % |

@image{light="/assets/fluidui/guides/layout-sizing-light.webp" dark="/assets/fluidui/guides/layout-sizing-dark.webp" alt="Vier Balken im selben Container: einer nur so breit wie seine Beschriftung, einer 280 Pixel breit, einer halb so breit wie der Container und einer, der ihn mit Fluid() vollständig ausfüllt"}

## Vergrößern und Verkleinern

In einer Zeile oder Spalte verteilt `Grow` den verbleibenden Platz. Ein Element mit `Grow(2)` erhält davon doppelt so viel wie eines mit `Grow(1)`. `Basis` ist die Ausgangsgröße eines Elements entlang der Zeile oder Spalte, bevor der Platz verteilt wird.

Damit Spalten unabhängig von ihrem Inhalt gleich breit sind, lassen Sie jede bei null beginnen:

```go
fluidui.FlexRow(
	fluidui.Card(fluidui.Text("One")).Grow(1).Basis(fluidui.Px(0)),
	fluidui.Card(fluidui.Text("A much longer second card")).Grow(1).Basis(fluidui.Px(0)),
).Gap(12)
```

Wenn nicht genügend Platz vorhanden ist, werden Elemente verkleinert. Sie können bis auf null schrumpfen. Legen Sie daher, wo dies relevant ist, `MinWidth` oder `MinHeight` fest, oder rufen Sie `NoShrink` auf, um die Größe eines Elements beizubehalten:

```go
fluidui.FlexRow(
	fluidui.Card(fluidui.Text("Fixed")).Width(fluidui.Px(120)).NoShrink(),
	fluidui.Card(fluidui.Text("The rest")).Grow(1),
).Gap(12)
```

@image{light="/assets/fluidui/guides/layout-grow-light.webp" dark="/assets/fluidui/guides/layout-grow-dark.webp" alt="Drei Zeilen: zwei Boxen, die ausgehend von einer Basis von null gleichmäßig wachsen; eine Box neben einer anderen, die doppelt so schnell wächst und schließlich breiter ist; sowie eine feste, 120 Pixel breite Box, die nicht schrumpft, neben einer Box, die in den verbleibenden Platz hineinwächst"}

## Ausrichtung

`Justify` platziert Kindelemente entlang der Zeile oder Spalte. `Align` platziert sie quer dazu. Beide werden am Elternelement festgelegt.

- `Justify`: `JustifyStart`, `JustifyCenter`, `JustifyEnd`, `SpaceBetween`, `SpaceAround` und `SpaceEvenly`.
- `Align`: `AlignStretch`, `AlignStart`, `AlignCenter`, `AlignEnd` und `AlignBaseline`. Wenn Sie keinen Wert festlegen, werden die Kindelemente quer zur Achse gestreckt.

Jeder Name befindet sich im Paket `fluidui`, wie in `fluidui.SpaceBetween`. Mit `AlignSelf` kann sich ein Kindelement von den anderen unterscheiden, und `Center()` zentriert die Kindelemente in beiden Richtungen.

@image{light="/assets/fluidui/guides/layout-justify-light.webp" dark="/assets/fluidui/guides/layout-justify-dark.webp" alt="Sechs Zeilen mit jeweils drei Kästen, die durch JustifyStart, JustifyCenter, JustifyEnd, SpaceBetween, SpaceAround und SpaceEvenly entlang der Zeile angeordnet sind"}

@image{light="/assets/fluidui/guides/layout-align-light.webp" dark="/assets/fluidui/guides/layout-align-dark.webp" alt="Vier Zeilen mit jeweils drei unterschiedlich hohen Kästen, die quer zur Zeile durch AlignStretch, wobei sie deren Höhe ausfüllen, AlignStart, AlignCenter und AlignEnd angeordnet sind"}

## Umbruch

Mit `Wrap()` wird eine Zeile in einer neuen Zeile fortgesetzt, wenn ihre Kindelemente nicht hineinpassen. Weisen Sie jedem Kindelement mit `Basis` seine gewünschte Breite zu und verwenden Sie `Grow(1)`, damit es seine Zeile ausfüllt.

@image{light="/assets/fluidui/guides/layout-wrap-light.webp" dark="/assets/fluidui/guides/layout-wrap-dark.webp" alt="Sieben Kästen in einer Zeile mit Wrap(): Vier passen in die erste Zeile, drei werden in einer zweiten fortgesetzt; die Kästen wachsen in jeder Zeile so, dass sie diese ausfüllen"}

## Raster

Verwenden Sie `fluidui.NewGrid` für Zeilen und Spalten, die aufeinander ausgerichtet sein sollen. Sie geben die Breite jeder Spalte an, und die Kindelemente füllen die Zellen der Reihe nach:

```go
fluidui.NewGrid(fluidui.GridStyle{
	Columns: []fluidui.GridTrack{fluidui.FixedTrack(120), fluidui.FractionTrack(1)},
},
	fluidui.Text("Name"),
	fluidui.Input().Fluid(),
	fluidui.Text("Email"),
	fluidui.Input().Fluid(),
	fluidui.Button("Save").InGrid(fluidui.GridCell{Column: 1, ColumnSpan: -1}),
).Gap(12)
```

@image{light="/assets/fluidui/guides/layout-grid-light.webp" dark="/assets/fluidui/guides/layout-grid-dark.webp" alt="Ein durch das Rasterbeispiel dargestelltes Formular: die Beschriftungen Name und Email in einer 120 Pixel breiten Spalte neben Eingabefeldern, die den verbleibenden Platz ausfüllen, und darunter eine Schaltfläche Save über beide Spalten"}

`FixedTrack` ist eine Breite in Pixeln, `FractionTrack` ein Anteil des verbleibenden Platzes und
`ContentTrack` so breit wie sein Inhalt. `InGrid` platziert ein untergeordnetes Element. Die Spaltenzählung beginnt bei eins, und
ein `ColumnSpan` von `-1` reicht bis zur letzten Spalte.

## Bildlauf

Ein Fenster kann nicht von selbst scrollen. Platzieren Sie Inhalte, die möglicherweise nicht hineinpassen, in einem `fluidui.ScrollArea`:

```go
fluidui.ScrollArea(
	fluidui.FlexColumn(rows...).Gap(8).Fluid(),
).Fill()
```

- Ein Bildlaufbereich beginnt mit 300 mal 200. Weisen Sie ihm mit `Fill`, `Size` oder `Height` eine Größe zu.
- Platzieren Sie darin eine Zeile oder Spalte und fügen Sie alle weiteren Elemente dieser hinzu.
- Der Inhalt ist nur so breit, wie er es anfordert. Fügen Sie daher `Fluid()` hinzu, um den Bereich auszufüllen.

Verwenden Sie für eine lange Liste von Datensätzen `fluidui.List`. Es scrollt selbstständig und erstellt nur die sichtbaren Zeilen: siehe die [Notizen-App](/experimental/fluidui/notes-app/).

## Schmale Fenster und Smartphones

Dasselbe Layout läuft auf einem Desktop und einem Smartphone; lassen Sie es daher umbrechen. Dieses Programm zeigt eine Seitenleiste neben mehreren Karten. In einem breiten Fenster stehen beide nebeneinander. Wenn der Platz für beide nicht ausreicht, wird der Inhalt unter die Seitenleiste verschoben:

<!-- compile: layout -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// bookCard is one book in the list.
func bookCard(title, author string) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(title).Weight(600),
		fluidui.Text(author).FontSize(12).Muted(),
	).Gap(4).Padding(16).Basis(fluidui.Px(180)).Grow(1)
}

func library() fluidui.Element {
	sidebar := fluidui.FlexColumn(
		fluidui.Text("Library").FontSize(20).Weight(700),
		fluidui.Button("All books").Variant(fluidui.Secondary),
		fluidui.Button("Reading now").Variant(fluidui.Ghost),
		fluidui.Button("Finished").Variant(fluidui.Ghost),
	).Gap(8).Padding(16).Basis(fluidui.Px(200)).Grow(1).
		Background(fluidui.Solid(fluidui.ColorMuted))

	content := fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.Text("All books").FontSize(24).Weight(600),
			fluidui.Button("Add book"),
		).Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(12),
		fluidui.FlexRow(
			bookCard("Middlemarch", "George Eliot"),
			bookCard("Kindred", "Octavia E. Butler"),
			bookCard("Stoner", "John Williams"),
			bookCard("Beloved", "Toni Morrison"),
			bookCard("Orlando", "Virginia Woolf"),
		).Wrap().Gap(12),
	).Gap(16).Padding(24).Basis(fluidui.Px(400)).Grow(4)

	return fluidui.ScrollArea(
		fluidui.FlexRow(sidebar, content).Wrap().Fluid().MinHeight(fluidui.Percent(100)),
	).Fill()
}

func main() {
	app := application.New(application.Options{
		Name: "Library",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Library", Width: 900, Height: 560,
		Content: window.Content(library),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- Die Seitenleiste fordert 200 Pixel und der Inhalt 400 an. Wenn das Fenster schmaler als 600 ist, verteilt `Wrap` beide auf zwei Zeilen. `Grow` streckt anschließend beide über die gesamte Fensterbreite.
- In einem breiten Fenster wächst der Inhalt viermal so stark wie die Seitenleiste.
- Die Karten werden auf dieselbe Weise umgebrochen, sodass drei, zwei oder eine Karte pro Zeile angezeigt werden.
- `MinHeight(fluidui.Percent(100))` sorgt dafür, dass die Seite mindestens so hoch wie das Fenster ist.

Um das schmale Layout zu sehen, ohne die Größe eines Fensters zu ändern, erstellen Sie ein Bild davon:

```sh
wails3 shot --width 390 --height 800
```

[Smartphones und Tablets](/experimental/fluidui/mobile/) erläutert, wie Sie es auf einem Gerät ausführen.

Weiter: [Zustand und Bindung](/experimental/fluidui/state/).
