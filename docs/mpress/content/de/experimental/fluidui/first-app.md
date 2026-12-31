---
title: "Schnellstart"
description: "Erstellen Sie die fluid-starter-Anwendung Schritt für Schritt: eine Wails-Anwendung, ein FluidUI-Fenster, ein Layout, Zustand und eine Aktion."
slug: "experimental/fluidui/first-app"
sourcePath: "experimental/fluidui/first-app.md"
---

Wenn Sie bereits eine Wails-Anwendung geschrieben haben, kennen Sie das meiste schon. FluidUI ändert den Inhalt des Fensters, nicht die umgebende Anwendung. Auf dieser Seite wird die Anwendung `fluid-starter` Schritt für Schritt erstellt und jede Zeile erklärt.

`wails3 init -n hello -t fluid-starter` liefert Ihnen die fertige Version von `main.go`. Um die Schritte nachzuvollziehen, leeren Sie `main` und fügen Sie beim Lesen jeden Teil hinzu.

## Die Anwendung

```go
app := application.New(application.Options{
	Name: "hello",
	Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
})
if err := app.Run(); err != nil {
	log.Fatal(err)
}
```

- `application.New` und `app.Run` sind dieselben wie in jeder Wails-Anwendung. Menüs, Dialoge, Dienste und Ereignisse funktionieren wie gewohnt.
- `Assets` ist nicht festgelegt. Ein FluidUI-Fenster zeichnet seine Widgets selbst, daher muss kein Web-Frontend bereitgestellt werden.
- Die Zeile `Mac` weist macOS an, die Anwendung beim Schließen des letzten Fensters zu beenden. Unter Windows und Linux geschieht das ohnehin.

## Ein Fenster

Fordern Sie vor `app.Run` ein Fenster an:

```go
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "hello", Width: 420, Height: 220,
	Content: window.Content(func() fluidui.Element {
		return fluidui.Text("Who are you?")
	}),
})
```

- `NewFluidUIWindow` tritt an die Stelle von `NewWithOptions`. Die Optionen entsprechen den von `WebviewWindowOptions` bekannten Optionen, abzüglich derjenigen, die nur für eine Webseite sinnvoll sind.
- `Content` ersetzt `URL`. Diese Funktion gibt zurück, was im Fenster angezeigt wird. `window.Content` führt sie für jedes Fenster einmal vor dem ersten Frame aus.
- `fluidui.Text` ist ein Element: ein einzelnes Widget, hier eine Textzeile.

Führen Sie `wails3 dev` aus. Das Fenster öffnet sich und zeigt die Frage an.

## Ein Layout

Ersetzen Sie `Text` durch eine Spalte mit drei Widgets:

```go
return fluidui.FlexColumn(
	fluidui.Text("Who are you?").FontSize(24).Weight(600),
	fluidui.Input().Placeholder("Your name").Fluid(),
	fluidui.Button("Greet"),
).Padding(24).Gap(12)
```

- Jeder Konstruktor übernimmt den Inhalt, den das Widget anzeigt, und gibt ein `Element` zurück.
- Methoden eines Elements legen sein Aussehen und Verhalten fest und geben es wieder zurück, sodass sie verkettet werden können. `FontSize` und `Weight` formatieren den Text, `Placeholder` ist der Hinweis des leeren Felds und `Fluid` macht das Feld so breit wie die Spalte.
- Das Layout verwendet Flexbox. `FlexColumn` stapelt seine Kindelemente, `Padding` hält sie von den Rändern entfernt und `Gap` fügt Abstände zwischen ihnen ein.

Speichern Sie. `wails3 dev` erstellt die Anwendung mit dem Feld und der Schaltfläche neu.

## Zustand

Das Feld bewirkt noch nichts. Erstellen Sie am Anfang von `main` zwei Properties:

```go
name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?")
```

Binden Sie dann die Überschrift und das Feld an diese Properties:

```go
fluidui.Text("").BindText(greeting).FontSize(24).Weight(600),
fluidui.Input().Placeholder("Your name").BindValue(name).Fluid(),
```

- Ein `fluidui.Property` enthält einen Wert, und alles daran Gebundene übernimmt dessen Änderungen. Es kann sicher aus jeder Goroutine verwendet werden. Ihr Zustand verbleibt in Go: Es gibt weder generierte Bindings noch JavaScript, die synchron gehalten werden müssen.
- `BindText` ist unidirektional: Wenn sich `greeting` ändert, ändert sich auch die Überschrift. Der eigene Text der Überschrift ist jetzt leer, weil die Property ihr einen Text liefert.
- `BindValue` ist bidirektional: Eine Eingabe ändert `name`, und das Setzen von `name` ändert das Feld.

## Eine Aktion

Weisen Sie der Schaltfläche eine Aktion zu:

```go
fluidui.Button("Greet").Do(func() error {
	greeting.Set("Hello, " + name.Get())
	return nil
}),
```

- `Do` führt seine Funktion aus, wenn die Schaltfläche gedrückt wird. Die Ausführung erfolgt außerhalb des UI-Threads, jeweils eine Aktion in der Reihenfolge ihres Auftretens. Daher darf sie langsam sein, ohne das Fenster zu blockieren.
- Das Setzen einer Property aktualisiert alles daran Gebundene, unabhängig davon, ob dies in einer Aktion oder an anderer Stelle geschieht.
- Ein zurückgegebener Fehler wird dem Benutzer angezeigt.

Geben Sie einen Namen ein und drücken Sie **Begrüßen**.

## Die vollständige Datei

So sieht `main.go` aus, wenn es von `wails3 init` erstellt wurde. Die Funktion, die den Inhalt erstellt, trägt den Namen `hello` und wird an `window.Content` übergeben:

<!-- compile: hello -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?")
	hello := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(greeting).FontSize(24).Weight(600),
			fluidui.Input().Placeholder("Your name").BindValue(name).Fluid(),
			fluidui.Button("Greet").Do(func() error {
				greeting.Set("Hello, " + name.Get())
				return nil
			}),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "hello",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "hello", Width: 420, Height: 220,
		Content: window.Content(hello),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/greeted-light.webp" dark="/assets/fluidui/greeted-dark.webp" alt="Die Starter-Anwendung nach der Eingabe von Ada Lovelace und dem Drücken von „Begrüßen“: In der Überschrift steht „Hallo, Ada Lovelace“" expand}

## Ändern und neu erstellen

Geben Sie Ihren Namen ein, ändern Sie dann `"Greet"` in `"Say hello"` und speichern Sie. `wails3 dev` erstellt die Anwendung neu und startet sie neu. Ihr Name steht weiterhin im Feld: Der laufende Build übergibt seinen Zustand an den Build, der ihn ersetzt. Wenn der Code nicht kompiliert werden kann, erscheint der Fehler im Terminal und die Anwendung bleibt geöffnet, bis Sie ihn beheben.

Ihr Name wurde wiederhergestellt, weil die Bindung des Felds seiner Property einen Namen gab und eine benannte Property beibehalten wird. Benennen Sie eine Property, an die nichts gebunden ist, mit `Named`, wie in `fluidui.NewProperty(0).Named("count")`, dann wird auch sie wiederhergestellt. Ändern Sie den Startwert einer Property im Code, beispielsweise `""` in `fluidui.NewProperty("")`, wird stattdessen der neue Wert angezeigt. Um ohne beibehaltenen Zustand zu starten, geben Sie `n` im Terminal von `wails3 dev` ein und drücken Sie die Eingabetaste. Weitere Informationen finden Sie unter [Zustand über einen erneuten Build hinweg beibehalten](/experimental/fluidui/rebuild-state/).

## Einem Element eine ID zuweisen

Nichts in dieser Anwendung hat eine ID, und es wird auch keine benötigt. Ein Fenster benennt jedes Widget anhand seiner Position, beispielsweise `@flex1/input1` für das erste Feld in der ersten Spalte. Weisen Sie einem Element mit `ID` eine ID zu, wenn es später wiedergefunden werden muss:

- Ihr Code über `Focus`, `Lookup`, `ScrollTo` und die anderen Methoden von `UI`;
- ein anderes Element: `Trigger`, `CloseTarget` und `For` benennen, was sie öffnen, schließen oder beschriften;
- ein KI-Agent oder ein Test, der Widgets anhand ihrer ID bedient;
- ein erneuter Build, nachdem Sie das Element verschoben haben. Die Position eines Felds ändert sich, wenn Sie darüber ein weiteres Feld hinzufügen, und sein Text wird nur wiederhergestellt, wenn es eine ID hat.

Deklarieren Sie IDs als Konstanten, damit ein Tippfehler zu einem Kompilierungsfehler führt, statt nichts zu finden:

```go
const nameField = "name"

fluidui.Input().ID(nameField).Placeholder("Your name").BindValue(name).Fluid()
```

Eine ID ist innerhalb ihres Fensters eindeutig und darf weder leer sein noch mit `@` beginnen.

## Weitere Möglichkeiten entdecken

Fragen Sie Go:

```sh
go doc github.com/wailsapp/wails/v3/pkg/fluidui
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element.BindValue
go doc github.com/wailsapp/wails/v3/pkg/fluidui/window
```

Weiter: [Tutorial: eine Notizen-App](/tutorials/05-notes-fluidui/). Oder lies zunächst [So funktioniert FluidUI](/experimental/fluidui/how-it-works/), um die Konzepte kennenzulernen.
