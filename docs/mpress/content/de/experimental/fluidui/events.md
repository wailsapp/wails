---
title: "Ereignisse und Aktionen"
description: "Auf Klicks, Änderungen und Tasten reagieren, langsame Arbeit außerhalb des UI-Threads ausführen und Fehler melden."
slug: "experimental/fluidui/events"
sourcePath: "experimental/fluidui/events.md"
---

Es gibt zwei Möglichkeiten, auf den Benutzer zu reagieren. Ein Handler wie `OnClick` wird sofort im UI-Thread ausgeführt. Eine an `Do` übergebene Aktion wartet, bis sie an der Reihe ist, und wird außerhalb des UI-Threads ausgeführt.

| | Ausführung in | Verwendung für |
| --- | --- | --- |
| `OnClick`, `OnChange`, `OnCommit` | UI-Thread | schnelle Änderungen: eine Eigenschaft setzen, etwas öffnen |
| `Do`, `DoWith` | Aktionswarteschlange des Fensters | Arbeit, die blockieren kann: eine Datei speichern, einen Dienst aufrufen |

Der UI-Thread zeichnet das Fenster und verarbeitet Eingaben. Ein blockierender Handler lässt es einfrieren.

## Handler

```go
fluidui.Button("Add one").OnClick(func() { count.Set(count.Get() + 1) })

fluidui.Input().OnChange(func(text string) { log.Println("typing:", text) })
fluidui.Input().OnCommit(func(text string) { log.Println("Enter:", text) })
fluidui.Checkbox().OnChange(func(on bool) { log.Println("ticked:", on) })
```

- `OnClick` akzeptiert eine `func()`.
- `OnChange` wird bei jeder Änderung eines Werts ausgeführt. Passend zum Steuerelement akzeptiert es eine `func(string)`, `func(bool)` oder `func(float64)`. Tabs akzeptieren eine `func(string)` und ein Akkordeon eine `func([]string)`. Eine Funktion eines anderen Typs löst bei den meisten Steuerelementen eine Panic aus.
- `OnCommit` wird ausgeführt, wenn die Bearbeitung endet: bei Eingabe in einem einzeiligen Feld oder beim Loslassen eines Schiebereglers.
- Einige Elemente haben eigene Handler, etwa `OnScroll`, `OnOpenChange` und `OnFileDrop`. Eine Liste hat `OnRow`. `OnFileDrop` und `OnRow` werden in der Aktionswarteschlange ausgeführt.

Ein Handler wird ausgeführt, **bevor** Bindungen den neuen Wert schreiben. Verwende in `OnChange` das Argument. Eine an dasselbe Steuerelement gebundene Eigenschaft enthält noch den alten Wert. Eine Aktion wird nach dem Schreiben ausgeführt und liest daher den neuen Wert.

## Aktionen

```go
fluidui.Button("Save").Do(func() error {
	return saveFile(document.Get())
})
```

`Do` führt seine Funktion aus, wenn das Steuerelement verwendet wird: beim Klicken auf eine Schaltfläche, bei Eingabe in einem einzeiligen Feld, beim Loslassen eines Schiebereglers oder bei einer Änderung eines Kontrollkästchens, Schalters, Auswahlfelds und Ähnlichem. Ein Element ohne mögliche Aktion, etwa eine Textzeile, verursacht einen Fehler.

- Jedes Fenster hat eine Warteschlange. Aktionen werden einzeln in der Reihenfolge ausgeführt, in der sie ausgelöst wurden. Eine langsame Aktion lässt das Fenster nicht einfrieren, aber nachfolgende Aktionen müssen warten.
- Wenn eine Aktion nach 10 Sekunden noch läuft, erscheint eine Toast-Benachrichtigung mit dem Titel „Wird noch bearbeitet“. Die Aktion wird fortgesetzt.
- Wenn 256 Aktionen warten, werden neue abgelehnt.

Eine Aktion liest ihre Werte erst bei ihrer Ausführung. Bis dahin kann der Benutzer bereits etwas anderes eingegeben haben. `DoWith` übernimmt den Wert so, wie er beim Drücken der Schaltfläche war:

```go
fluidui.Button("Save").DoWith(fluidui.With(title, func(text string) error {
	return saveFile(text)
}))
```

## Zurück zur Benutzeroberfläche

Um aus einer Aktion oder einer beliebigen Goroutine heraus den Bildschirminhalt zu ändern, setze eine Eigenschaft. Die Bindungen erledigen den Rest.

Verwende `Post` für Vorgänge, die sich nicht durch eine Eigenschaft ausdrücken lassen, etwa das Verschieben des Fokus. Es führt eine Funktion im UI-Thread aus und kann aus jeder Goroutine aufgerufen werden:

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

`Post` gibt `false` zurück, sobald das Fenster geschlossen wurde.

### Aus deinem Code auf das Fenster zugreifen

`ui` ist die `*fluidui.UI` des Fensters. `window.WithView` stellt sie dir bereit, bevor das Fenster angezeigt wird:

```go
var ui *fluidui.UI

content := window.Content(form, window.WithView(func(v *window.View) {
	ui = v.UI
}))
```

Jedes Fenster hat eine eigene. Verwende daher für jedes Fenster eine eigene Variable.

## Fehler

Gib aus einer Aktion einen Fehler zurück. Der Benutzer sieht dann eine Toast-Benachrichtigung mit dem Titel „Das hat nicht funktioniert“ und dem Fehlertext. Spätere Aktionen werden weiterhin ausgeführt. Eine Aktion, die eine Panic auslöst, wird auf dieselbe Weise gemeldet.

Um Fehler selbst zu behandeln, setze `OnActionError`. Gib `true` zurück, um anzugeben, dass du den Benutzer informiert hast. Gib `false` zurück, um die Toast-Benachrichtigung beizubehalten. Setze es, bevor das Fenster angezeigt wird:

```go
window.Content(form, window.WithView(func(v *window.View) {
	v.UI.OnActionError = func(failure *fluidui.ActionError) bool {
		log.Print(failure)
		status.Set("Could not save: " + failure.Err.Error())
		return true
	}
}))
```

Es kann in jeder Goroutine ausgeführt werden. Setze darin daher nur Eigenschaften oder verwende `Post`. Es empfängt außerdem die Meldung nach 10 Sekunden: `errors.Is(failure, fluidui.ErrActionStalled)` zeigt dir, um welche Meldung es sich handelt.

Handler wie `OnClick` geben nichts zurück. Zeige ihre Fehler über eine Eigenschaft an.

Arbeit, die keine Aktion ist, etwa eine eigene Goroutine, kann ihre Fehler auf dieselbe Weise mit `ReportError` melden; dies ist aus jeder Goroutine sicher. `ui` ist die Benutzeroberfläche des Fensters aus [Fenster aus dem eigenen Code erreichen](#aus-deinem-code-auf-das-fenster-zugreifen):

```go
go func() {
	if err := syncNow(); err != nil {
		ui.ReportError("sync", err) // OnActionError hears it, or a toast shows it
	}
}()
```

## Tastenkürzel

Füge für ein Tastenkürzel, das deinen eigenen Code ausführt, `KeyBindings` zu den Optionen des Fensters hinzu:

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

Eine Tastenbindung wird in einer eigenen Goroutine und nicht im UI-Thread ausgeführt. `Enqueue` stellt Arbeit in dieselbe Warteschlange wie `Do` und muss im UI-Thread aufgerufen werden, daher `Post`. `app.KeyBinding` und Menü-Tastenkürzel funktionieren ebenfalls. Eine Taste, die gerade in ein Feld eingegeben wird, wird dem Feld überlassen.

`UI.OnKey` verarbeitet Tasten im UI-Thread vor den Tastenbindungen des Fensters. Gib `true` zurück, wenn du eine Taste behandelt hast. Setze es in `window.WithView`:

```go
v.UI.OnKey = func(key fluidui.Key, mods fluidui.Modifiers) bool {
	if key == fluidui.KeyF5 {
		refresh.Set(true)
		return true
	}
	return false
}
```

Ein geöffnetes Menü oder Dialogfeld erhält die Taste zuerst, ebenso ein fokussiertes Widget, das sie verarbeitet. Wenn du für eine Taste wie Eingabe oder Rücktaste `true` zurückgibst, entziehst du sie dem fokussierten Feld.

## Lange Vorgänge, Fortschritt und Abbruch

Ein `fluidui.Job` führt länger dauernde Arbeit als abbrechbare Aktion aus und zeigt ihren Fortschritt an. `job.Run` erstellt die Aktion für `Do`. Ihre Arbeit erhält einen `context.Context`, dessen `job.Cancel` bei einem Abbruch beendet wird, sowie eine Funktion, die `job.Progress` auf einen Wert zwischen 0 und 1 setzt. Während der Ausführung ist `job.Running` wahr. Binden Sie beide.

Die Schaltfläche zum Abbrechen muss `OnClick` verwenden. Eine Aktion würde in der Warteschlange hinter der Arbeit warten, die sie beenden soll. Wird die Arbeit aufgrund eines Abbruchs beendet, indem sie den Fehler des Kontexts zurückgibt, gilt dies nicht als Fehlschlag. Daher wird keine Toast-Benachrichtigung angezeigt.

Dieses Programm simuliert den Export einer Datei. Aktiviere zuerst das Kontrollkästchen, um einen Fehler auszulösen.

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

- Die Arbeit läuft außerhalb des UI-Threads. Daher kann sie warten, während das Fenster reaktionsfähig bleibt.
- Während der Ausführung aktiviert `job.Running` die Schaltfläche **Abbrechen**, und `idle` deaktiviert die Schaltfläche **Exportieren**.
- Die Arbeit wartet mit `select` und erkennt einen Abbruch daher sofort und nicht erst nach dem nächsten Schritt.
- Der zurückgegebene Fehler wird als Toast-Benachrichtigung angezeigt. Bei einem Abbruch geschieht dies nicht.

Ein Auftrag ist eine Aktion. Daher warten spätere Aktionen des Fensters, solange er ausgeführt wird, und nach zehn Sekunden weist eine „Noch in Arbeit“-Benachrichtigung darauf hin. Deshalb deaktiviert `idle` die Option **Exportieren**: Ein zweiter Klick würde in der Warteschlange warten und nach Abschluss des ersten Exports erneut exportieren. Das Schließen des Fensters bricht die Arbeit nicht ab: Rufe beim Schließen des Fensters `job.Cancel` auf, wenn sie beendet werden soll.

Arbeit, die andere Aktionen nicht aufhalten soll, kann in einer eigenen Goroutine ausgeführt werden, die aus `OnClick` gestartet wird. Melden Sie ihre Fehler wie oben mit `ReportError`.

Weiter: [Listen, Formulare und Daten](/experimental/fluidui/notes-app/)
