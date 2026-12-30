---
title: "Eigene Komponenten"
description: "Teile einer FluidUI-Oberfläche wiederverwenden, indem Sie Go-Funktionen schreiben, die ein Element zurückgeben."
slug: "experimental/fluidui/components-in-go"
sourcePath: "experimental/fluidui/components-in-go.md"
---

Eine eigene Komponente ist eine Go-Funktion, die ein `fluidui.Element` zurückgibt. Sie müssen nichts registrieren und nichts generieren.

## Eine Funktion, die ein Element zurückgibt

```go
// statTile is a caption over a large number.
func statTile(caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).FontSize(12).Muted(),
		fluidui.Text("").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}
```

Die Parameter unterscheiden sich von Verwendung zu Verwendung. `caption` ist unveränderlicher Text. `value` ist ein `fluidui.Ref`, ebenso wie ein `fluidui.Property`. Daher wird die Zahl bei Änderungen automatisch aktualisiert. `Grow(1).Basis(fluidui.Px(0))` weist den Kacheln in einer Zeile [gleiche Breiten](/experimental/fluidui/layout/#growing-and-shrinking) zu.

Die Funktion gibt ein gewöhnliches Element zurück. Aufrufender Code kann daher wie in `statTile("Visits", visits).Width(fluidui.Px(200))` weitere Methoden daran verketten. Verwenden Sie bei vielen Parametern stattdessen eine Struktur.

Rufen Sie die Funktion jedes Mal auf, wenn Sie eine Komponente benötigen. Ein `Element` kann in einem Fenster nur einmal vorkommen. Speichern Sie es daher nicht in einer Variablen, um es zweimal zu verwenden.

## Zustand

Wo Sie eine Eigenschaft erstellen, bestimmt, wer sie gemeinsam nutzt.

- **Übergeben**, wie `value` oben: Sie gehört dem aufrufenden Code, der sie lesen und ändern kann. Verwenden Sie dies, wenn der Wert außerhalb der Komponente relevant ist.
- **Innerhalb** der Funktion erstellt: Jeder Aufruf erhält eine eigene Eigenschaft, auf die sonst nichts zugreifen kann. Verwenden Sie dies für Zustand, der nur die Komponente selbst betrifft.

```go
// tally counts presses. Each tally has a count of its own.
func tally(label string) fluidui.Element {
	count := fluidui.NewProperty(0)
	shown := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("%s: %d", label, n)
	})
	return fluidui.Button("").BindText(shown).Variant(fluidui.Outline).OnClick(func() {
		count.Set(count.Get() + 1)
	})
}
```

Die Inhaltsfunktion des Fensters wird einmal ausgeführt. Daher wird `tally` bei einer Änderung des Zählerstands nicht erneut aufgerufen und der Zählerstand nicht zurückgesetzt.

## Das vollständige Programm

Eine dreimal verwendete Kachel und zwei Zähler:

<!-- compile: components -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// statTile is a caption over a large number.
func statTile(caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).FontSize(12).Muted(),
		fluidui.Text("").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}

// tally counts presses. Each tally has a count of its own.
func tally(label string) fluidui.Element {
	count := fluidui.NewProperty(0)
	shown := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("%s: %d", label, n)
	})
	return fluidui.Button("").BindText(shown).Variant(fluidui.Outline).OnClick(func() {
		count.Set(count.Get() + 1)
	})
}

func main() {
	visits := fluidui.NewProperty("1,204")
	signups := fluidui.NewProperty("87")
	revenue := fluidui.NewProperty("£3,420")

	dashboard := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.FlexRow(
				statTile("Visits", visits),
				statTile("Sign-ups", signups),
				statTile("Revenue", revenue),
			).Gap(12),
			fluidui.FlexRow(tally("Coffee"), tally("Tea")).Gap(8),
			fluidui.Button("Refresh").OnClick(func() {
				visits.Set("1,311")
				signups.Set("92")
				revenue.Set("£3,610")
			}),
		).Padding(24).Gap(16)
	}

	app := application.New(application.Options{
		Name: "Dashboard",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Dashboard", Width: 600, Height: 280,
		Content: window.Content(dashboard),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

## IDs in einer Komponente

Eine Komponente benötigt keine eigenen IDs, sodass Sie sie beliebig oft verwenden können. Ein Fenster benennt jedes Widget anhand seiner Position.

Geben Sie einem Widget nur dann eine ID, wenn etwas es finden muss: Ihr Code, ein KI-Agent, ein Test oder ein anderes Element über `Trigger`, `CloseTarget` oder `For`. Eine ID ist innerhalb eines Fensters eindeutig. Schreiben Sie daher niemals eine feste ID in eine Funktion, die Sie zweimal aufrufen. Übergeben Sie sie als Parameter:

```go
// setting is a switch with a caption. Pressing the caption flips the switch.
func setting(id, label string, on fluidui.Ref[bool]) fluidui.Element {
	return fluidui.FlexRow(
		fluidui.Switch().ID(id).BindChecked(on),
		fluidui.NewLabel(label).For(id),
	).Gap(8).Align(fluidui.AlignCenter)
}
```

Um die gesamte Komponente zu benennen, rufen Sie `ID` für den Rückgabewert der Funktion auf.

## Ein Widget später steuern

Einige Widgets, die Daten enthalten, beispielsweise eine Tabelle oder ein Toaster, besitzen einen Controller. `Into` speichert ihn in einer Variablen, und Sie können etwas zurückgeben, das ihn verwendet:

```go
// notices returns a place for toasts, and a function that shows one.
func notices() (fluidui.Element, func()) {
	var toasts *fluidui.Toaster
	element := fluidui.NewToaster(fluidui.ToasterOptions{}).Into(&toasts)
	return element, func() { toasts.Add(fluidui.ToastOptions{Title: "Saved"}) }
}
```

Fügen Sie das Element in den Baum ein und rufen Sie die Funktion aus einem Handler wie `OnClick` auf, der im UI-Thread ausgeführt wird. Bei einem Widget ohne Controller löst `Into` eine Panic aus.

## Selbst etwas zeichnen

Die meisten Komponenten bestehen aus anderen Widgets. Wenn Sie eine Form benötigen, die keines davon zeichnet, übernimmt `fluidui.NewCustom` eine Funktion, die sie zeichnet:

```go
// meter is a bar filled to share, from 0 to 1.
func meter(share float64) fluidui.Element {
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 4, r.Theme.Muted)
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W * share, H: b.H}, 4, r.Theme.Primary)
	}).Height(fluidui.Px(8))
}
```

`b` ist der Bereich, den das Layout dem Element zugewiesen hat. Zeichnen Sie daher von `b.X` bis `b.Y`. Ein benutzerdefiniertes Element besitzt keine eigene Größe; weisen Sie ihm daher eine zu. Beziehen Sie Farben aus `r.Theme`, damit es dem hellen und dunklen Modus folgt. `Renderer` ist öffentlich, aber [noch nicht stabil](/experimental/fluidui/what-to-expect/). Rechnen Sie daher damit, den Zeichencode anpassen zu müssen.

## Erweiterte Erweiterungspunkte

Diese drei sind öffentlich und für Fälle vorgesehen, die oben nicht abgedeckt sind. Die zeichnenden Varianten verwenden `Renderer`, das sich ändern kann.

**Ein benutzerdefiniertes Element.** `fluidui.NewCustomElement` übernimmt einen eigenen Typ mit den Methoden `Measure`, `Layout` und `Paint`, sodass das Element seine eigene Größe anfordern kann. Der Typ kann außerdem optionale Schnittstellen implementieren, um Zeiger- und Tastatureingaben zu empfangen, sich im Zeitverlauf zu aktualisieren und über seine Entfernung benachrichtigt zu werden. Erstellen Sie für jedes Element einen eigenen Wert dieses Typs. Ein Element, das den Fokus annimmt, sollte sich über `CustomElementOptions` auch für Screenreader beschreiben. Siehe `go doc github.com/wailsapp/wails/v3/pkg/fluidui CustomElement`.

**Eine eingebettete Oberfläche.** `fluidui.NewEmbeddedSurface` bettet einen anderen Renderer in ein FluidUI-Layout ein. Sie übergeben Callbacks zum Zeichnen und zum Empfangen von Zeiger-, Mausrad-, Tastatur- und Texteingaben; FluidUI verwaltet Position, Clipping und Fokus. Die Callbacks werden im UI-Thread ausgeführt.

**Eine System-Webview.** `fluidui.NewSystemWebView` platziert den Browser des Betriebssystems im Layout und zeigt entweder eine `URL` oder etwas `HTML` an, jedoch nicht beides. JavaScript ist deaktiviert, sofern Sie es nicht aktivieren, und die Seite erhält keinen Zugriff auf Ihre Dienste oder Dateien. Sie wird getrennt von den anderen Widgets gezeichnet. Daher gelten Glas- und Filtereffekte nicht für sie, und sie wird ausgeblendet, solange sie gedreht, transparent oder gefiltert ist. Auf Smartphones wird sie noch nicht angezeigt.

Weiter: [Fenster](/experimental/fluidui/windows/).
