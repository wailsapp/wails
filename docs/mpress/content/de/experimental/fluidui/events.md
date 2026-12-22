---
title: "Ereignisse und Aktionen"
description: "Auf Klicks, Änderungen und Tasten reagieren, langsame Arbeit außerhalb des UI-Threads ausführen und Fehler melden."
slug: "experimental/fluidui/events"
sourcePath: "experimental/fluidui/events.md"
---

Es gibt zwei Möglichkeiten, auf den Benutzer zu reagieren. Ein Handler wie `OnClick` wird sofort im UI-Thread ausgeführt. Eine an `Do` übergebene Aktion wartet, bis sie an der Reihe ist, und wird außerhalb des UI-Threads ausgeführt.

| | Ausführung in | Verwendung für |
| --- | --- | --- |
| `OnClick`, `OnChange`, `OnCommit` | dem UI-Thread | schnelle Änderungen: eine Eigenschaft setzen, etwas öffnen |
| `Do`, `DoWith` | der Aktionswarteschlange des Fensters | Arbeit, die blockieren kann: eine Datei speichern, einen Dienst aufrufen |

Der UI-Thread zeichnet das Fenster und verarbeitet Eingaben. Ein blockierender Handler lässt das Fenster einfrieren.

## Handler

```go
fluidui.Button("Add one").OnClick(func() { count.Set(count.Get() + 1) })

fluidui.Input().OnChange(func(text string) { log.Println("typing:", text) })
fluidui.Input().OnCommit(func(text string) { log.Println("Enter:", text) })
fluidui.Checkbox().OnChange(func(on bool) { log.Println("ticked:", on) })
```

- `OnClick` akzeptiert einen `func()`.
- `OnChange` wird bei jeder Wertänderung ausgeführt. Passend zum Steuerelement akzeptiert es einen `func(string)`, `func(bool)` oder `func(float64)`. Tabs akzeptieren einen `func(string)` und ein Akkordeon einen `func([]string)`. Eine Funktion eines anderen Typs verursacht bei den meisten Steuerelementen eine Panic.
- `OnCommit` wird ausgeführt, wenn die Bearbeitung endet: beim Drücken der Eingabetaste in einem einzeiligen Feld oder beim Loslassen eines Schiebereglers.
- Einige Elemente haben eigene Handler, beispielsweise `OnScroll`, `OnOpenChange` und `OnFileDrop`. Eine Liste hat `OnRow`. `OnFileDrop` und `OnRow` werden in der Aktionswarteschlange ausgeführt.

Ein Handler wird ausgeführt, **bevor** Bindungen den neuen Wert schreiben. Verwende in `OnChange` das Argument. Eine an dasselbe Steuerelement gebundene Eigenschaft enthält noch den alten Wert. Eine Aktion wird nach dem Schreibvorgang ausgeführt und liest daher den neuen Wert.

## Aktionen

```go
fluidui.Button("Save").Do(func() error {
	return saveFile(document.Get())
})
```

`Do` führt seine Funktion aus, wenn das Steuerelement verwendet wird: bei einem Klick auf eine Schaltfläche, beim Drücken der Eingabetaste in einem einzeiligen Feld, beim Loslassen eines Schiebereglers oder bei einer Änderung an einem Kontrollkästchen, Schalter, Auswahlfeld oder Ähnlichem. Ein Element ohne ausführbare Aktion, beispielsweise eine Textzeile, verursacht einen Fehler.

- Jedes Fenster hat eine Warteschlange. Aktionen werden nacheinander in der Reihenfolge ihres Auftretens ausgeführt. Eine langsame Aktion lässt das Fenster nicht einfrieren, aber die nachfolgenden Aktionen müssen warten.
- Bei einer Aktion, die nach 10 Sekunden noch läuft, wird eine Toastmeldung mit dem Titel „Wird noch ausgeführt“ angezeigt. Die Aktion wird fortgesetzt.
- Wenn 256 Aktionen warten, werden neue abgelehnt.

Eine Aktion liest ihre Werte erst bei ihrer Ausführung. Zu diesem Zeitpunkt hat der Benutzer möglicherweise bereits etwas anderes eingegeben. `DoWith` übernimmt den Wert, den er beim Drücken der Schaltfläche hatte:

```go
fluidui.Button("Save").DoWith(fluidui.With(title, func(text string) error {
	return saveFile(text)
}))
```

## Zurück zur UI

Um die Bildschirmanzeige aus einer Aktion oder einer beliebigen Goroutine heraus zu ändern, setze eine Eigenschaft. Die Bindungen erledigen den Rest.

Verwende `Post` für Vorgänge, die sich nicht durch eine Eigenschaft ausdrücken lassen, beispielsweise das Verschieben des Fokus. Es führt eine Funktion im UI-Thread aus und kann aus jeder Goroutine aufgerufen werden:

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

`Post` gibt nach dem Schließen des Fensters `false` zurück.

### Aus deinem Code auf das Fenster zugreifen

`ui` ist das `*fluidui.UI` des Fensters. `window.WithView` übergibt es dir, bevor das Fenster angezeigt wird:

```go
var ui *fluidui.UI

content := window.Content(form, window.WithView(func(v *window.View) {
	ui = v.UI
}))
```

Jedes Fenster hat ein eigenes. Verwende daher für jedes Fenster eine eigene Variable.

## Fehler

Gib aus einer Aktion einen Fehler zurück, damit der Benutzer eine Toastmeldung mit dem Titel „Das hat nicht funktioniert“ und dem Fehlertext sieht. Nachfolgende Aktionen werden weiterhin ausgeführt. Eine Aktion, die eine Panic auslöst, wird auf dieselbe Weise gemeldet.

Um Fehler selbst zu behandeln, setze `OnActionError` und gib `true` zurück, um anzugeben, dass du den Benutzer informiert hast. Gib `false` zurück, um die Toastmeldung beizubehalten. Setze es, bevor das Fenster angezeigt wird:

```go
window.Content(form, window.WithView(func(v *window.View) {
	v.UI.OnActionError = func(failure *fluidui.ActionError) bool {
		log.Print(failure)
		status.Set("Could not save: " + failure.Err.Error())
		return true
	}
}))
```

Es kann in jeder Goroutine ausgeführt werden. Setze darin daher nur Eigenschaften oder verwende `Post`. Es empfängt auch die Meldung nach 10 Sekunden: `errors.Is(failure, fluidui.ErrActionStalled)` gibt an, um welche Meldung es sich handelt.

Handler wie `OnClick` geben nichts zurück. Zeige ihre Fehler über eine Eigenschaft an.

Arbeit, die keine Aktion ist, beispielsweise eine eigene Goroutine, kann ihre Fehler auf dieselbe Weise mit `ReportError` melden. Dies ist aus jeder Goroutine sicher. `ui` ist die UI des Fensters aus [Aus deinem Code auf das Fenster zugreifen](#aus-deinem-code-auf-das-fenster-zugreifen):

```go
go func() {
	if err := syncNow(); err != nil {
		ui.ReportError("sync", err) // OnActionError hears it, or a toast shows it
	}
}()
```

## Tastenkombinationen

Füge für eine Tastenkombination, die deinen eigenen Code ausführt, `KeyBindings` zu den Optionen des Fensters hinzu:

```go
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "form", Width: 420, Height: 220,
	Content: content,
	KeyBindings: map[string]func(application.Window){
		"CmdOrCtrl+S": func(application.Window) {
			ui.Post(func() {
				ui.Enqueue(fluidui.Action{Name: "save", Run: save})
			})
		},
	},
})
```

Eine Tastenbindung wird in einer eigenen Goroutine und nicht im UI-Thread ausgeführt. `Enqueue` stellt Arbeit in dieselbe Warteschlange wie `Do` und muss im UI-Thread aufgerufen werden, daher `Post`. `app.KeyBinding` und Menü-Tastenkürzel funktionieren ebenfalls. Eine Taste, die zur Eingabe in ein Feld verwendet wird, bleibt dem Feld überlassen.

`UI.OnKey` erfasst Tasten im UI-Thread vor den Tastenbindungen des Fensters. Gib `true` zurück, wenn du eine Taste verarbeitet hast. Setze es in `window.WithView`:

```go
v.UI.OnKey = func(key fluidui.Key, mods fluidui.Modifiers) bool {
	if key == fluidui.KeyF5 {
		refresh.Set(true)
		return true
	}
	return false
}
```

Ein geöffnetes Menü oder Dialogfeld erhält die Taste zuerst, ebenso ein fokussiertes Widget, das sie verarbeitet. Wenn für eine Taste wie die Eingabe- oder Rücktaste `true` zurückgegeben wird, erhält das fokussierte Feld sie nicht.

## Wails-Ereignisse

Ein FluidUI-Fenster benötigt keine Ereignisse, um seine Anzeige zu ändern: Das übernimmt eine Eigenschaft. Wails-Ereignisse stehen weiterhin für Vorgänge außerhalb des Fensters zur Verfügung, wie in jeder Wails-Anwendung. `app.Event.On` empfängt ein benutzerdefiniertes Ereignis von einem Dienst, einem anderen Fenster oder einer Webseite, und `OnWindowEvent` empfängt die eigenen Ereignisse eines Fensters, beispielsweise Fokusereignisse:

```go
status := fluidui.NewProperty("Waiting")

app.Event.On("sync-finished", func(e *application.CustomEvent) {
	status.Set("Synced")
})

w := app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title:   "events",
	Content: window.Content(func() fluidui.Element { return fluidui.Text("").BindText(status) }),
})
w.OnWindowEvent(events.Common.WindowFocus, func(*application.WindowEvent) {
	status.Set("Focused")
})
```

Ein Callback wird in einer eigenen Goroutine und nicht im UI-Thread ausgeführt. Setze darin daher wie hier eine Eigenschaft oder verwende `Post`. Um andere zu benachrichtigen, rufe `app.Event.Emit("name", data)` aus einer Aktion oder einem Handler auf. Auch ein Webfenster in derselben Anwendung empfängt das Ereignis: siehe [Web- und FluidUI-Fenster gemeinsam verwenden](/experimental/fluidui/windows/#web-and-fluidui-windows-together).

## Lange Vorgänge, Fortschritt und Abbruch

Ein `fluidui.Job` führt einen langen Vorgang als abbrechbare Aktion aus und zeigt dessen Fortschritt an. `job.Run` erstellt die Aktion für `Do`. Dein Vorgang erhält einen `context.Context`, den `job.Cancel` beendet, sowie eine Funktion, die `job.Progress` auf einen Wert zwischen 0 und 1 setzt. Während der Ausführung ist `job.Running` wahr. Binde beide.

Die Schaltfläche zum Abbrechen muss `OnClick` verwenden. Eine Aktion würde in der Warteschlange hinter dem Vorgang warten, den sie beenden soll. Ein Vorgang, der aufgrund eines Abbruchs durch Rückgabe des Kontextfehlers beendet wird, gilt nicht als fehlgeschlagen. Daher wird keine Toastmeldung angezeigt.

Dieses Programm simuliert den Export einer Datei. Aktiviere zuerst das Kontrollkästchen, um einen Fehler zu sehen.

<!-- compile: events -->
```go
package main

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const failBox = "fail"

func main() {
	job := fluidui.NewJob()
	fail := fluidui.NewProperty(false)
	status := fluidui.NewProperty("Ready")
	idle := fluidui.Computed(job.Running, func(b bool) bool { return !b })

	export := job.Run(func(ctx context.Context, progress func(float64)) error {
		status.Set("Exporting")
		const steps = 20
		for step := 1; step <= steps; step++ {
			select {
			case <-ctx.Done():
				status.Set("Cancelled")
				return ctx.Err()
			case <-time.After(200 * time.Millisecond): // the slow part
			}
			if step == steps/2 && fail.Get() {
				status.Set("Failed")
				return errors.New("the disk is full")
			}
			progress(float64(step) / steps)
		}
		status.Set("Exported")
		return nil
	})

	exporter := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(status).FontSize(24),
			fluidui.NewProgress(0).BindNumber(job.Progress).Fluid(),
			fluidui.FlexRow(
				fluidui.Button("Export").BindEnabled(idle).Do(export),
				fluidui.Button("Cancel").Variant(fluidui.Outline).BindEnabled(job.Running).
					OnClick(job.Cancel),
			).Gap(8),
			fluidui.FlexRow(
				fluidui.Checkbox().ID(failBox).BindChecked(fail),
				fluidui.NewLabel("Make it fail").For(failBox),
			).Gap(8),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "export",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "export", Width: 420, Height: 260,
		Content: window.Content(exporter),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- Der Vorgang wird außerhalb des UI-Threads ausgeführt. Daher kann er warten, während das Fenster weiter reagiert.
- `job.Running` aktiviert während der Ausführung **Abbrechen**, und `idle` deaktiviert **Exportieren**.
- Der Vorgang wartet mit `select` und erkennt einen Abbruch daher sofort statt erst nach dem nächsten Schritt.
- Der zurückgegebene Fehler wird als Toastmeldung angezeigt. Ein Abbruch nicht.

Ein Auftrag ist eine Aktion. Daher warten die nachfolgenden Aktionen des Fensters während seiner Ausführung, und nach zehn Sekunden weist eine Toastmeldung mit dem Titel „Wird noch ausgeführt“ darauf hin. Deshalb deaktiviert `idle` die Option **Exportieren**: Ein zweites Drücken würde in der Warteschlange warten und nach Abschluss des ersten Exports erneut exportieren. Das Schließen des Fensters bricht den Vorgang nicht ab. Rufe beim Schließen des Fensters `job.Cancel` auf, wenn er beendet werden soll.

Arbeit, die andere Aktionen nicht aufhalten soll, kann in einer eigenen, von `OnClick` gestarteten Goroutine ausgeführt werden. Melde ihre Fehler wie oben mit `ReportError`.

Weiter: [Listen, Formulare und Daten](/experimental/fluidui/notes-app/)
