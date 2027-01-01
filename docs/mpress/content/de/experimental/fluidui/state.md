---
title: "Zustand und Bindung"
description: "Properties, abgeleitete Werte und Bindungen: So bleibt ein FluidUI-Fenster aktuell."
slug: "experimental/fluidui/state"
sourcePath: "experimental/fluidui/state.md"
---

Die an `window.Content` übergebene Funktion wird für jedes Fenster einmal vor dem ersten Frame ausgeführt. FluidUI führt sie bei Änderungen nicht erneut aus. Binden Sie stattdessen ein Widget an einen Wert. Wenn sich der Wert ändert, aktualisiert die Bindung das Widget an seiner aktuellen Position.

Ein beim Aufbau des Baums gelesener Wert bleibt daher unverändert. `fluidui.Text(name.Get())` zeigt den Namen so an, wie er beim Öffnen des Fensters war. `fluidui.Text("").BindText(name)` folgt seinen Änderungen.

## Property

Eine `fluidui.Property` enthält einen einzelnen Wert eines beliebigen Typs:

```go
count := fluidui.NewProperty(0)

count.Set(5)
n := count.Get() // 5
```

- `Set` speichert den Wert und benachrichtigt alle Beobachter. Das Setzen eines Werts, der dem aktuellen Wert entspricht, bewirkt nichts.
- Die Verwendung aus jeder Goroutine ist sicher. Eine Bindung überträgt die Änderung für Sie auf den UI-Thread.
- Ein Slice wird von `NewProperty`, `Set` und `Get` kopiert. Nachträgliche Änderungen an Ihrem Slice ändern die Property nicht.
- Die Kopie ist flach. Eine Map, ein Zeiger und alle Werte, auf die die Elemente eines Slice verweisen, werden mit der Property geteilt.

`Get` gefolgt von `Set` besteht aus zwei Schritten. Wenn zwei Goroutinen auf diese Weise jeweils eins zu einem Zähler addieren, kann eine Addition verloren gehen. `Update` führt das Lesen und Schreiben als einen einzigen Schritt aus und kann sicher aus jeder Goroutine aufgerufen werden:

```go
count.Update(func(n int) int { return n + 1 })
```

Die Funktion wird ausgeführt, während die Property gesperrt ist. Halten Sie sie daher kurz und verwenden Sie darin nicht dieselbe Property.

### Eine Property beobachten

`Watch` ruft Ihre Funktion nach jeder Änderung auf. Die Methode gibt eine Funktion zurück, die die Beobachtung beendet:

```go
cancel := count.Watch(func(n int) {
	log.Println("count is now", n)
})
defer cancel()
```

- Für den Wert, den die Property zu Beginn der Beobachtung hat, wird die Funktion nicht aufgerufen.
- Sie wird auf der Goroutine ausgeführt, die `Set` aufgerufen hat. Wenn ein Steuerelement den Wert geschrieben hat, ist dies der UI-Thread. Halten Sie die Ausführung kurz und greifen Sie darin nicht auf Widgets zu.
- Wenn mehrere Goroutinen die Property setzen, können die Aufrufe in einer anderen Reihenfolge eintreffen. Rufen Sie `Get` auf, wenn Sie den neuesten Wert benötigen.

Um einen Wert auf dem Bildschirm anzuzeigen, benötigen Sie `Watch` nicht. Binden Sie ihn.

## Ref

`fluidui.Ref[T]` ist alles, was gebunden werden kann:

```go
type Ref[T any] interface {
	Get() T
	Set(T)
	Watch(func(T)) (cancel func())
}
```

Üblicherweise wird eine `*fluidui.Property` verwendet. Auch die Rückgabewerte von `Computed`, `Mapped`, `FieldOf` und `Lens` sind eine `Ref`, ebenso wie eine `fluidui.Nav`. Sie können eine eigene Implementierung schreiben, etwa für einen in einer Datenbank gespeicherten Wert. Deren `Set` sollte Beobachter nicht über einen identischen Wert benachrichtigen.

## Abgeleitete Werte

`fluidui.Computed` berechnet einen Wert aus einem anderen. `Computed2` tut dasselbe mit zwei Werten:

```go
summary := fluidui.Computed(count, func(n int) string {
	return fmt.Sprintf("%d items", n)
})
greeting := fluidui.Computed2(first, last, func(a, b string) string {
	return "Hello, " + a + " " + b
})
```

- Das Ergebnis ist eine `Ref`, die Sie lesen, aber nicht schreiben können. Ihr `Set` bewirkt nichts.
- Solange etwas daran gebunden ist oder den Wert beobachtet, wird er bei jeder Änderung einer Quelle neu berechnet und nur weitergegeben, wenn er sich unterscheidet. Wenn ihn nichts beobachtet, wird er beim Aufruf von `Get` berechnet.
- Die Funktion wird auf der Goroutine ausgeführt, die die Quelle gesetzt oder den Wert angefordert hat. Sie sollte ausschließlich Berechnungen durchführen. Setzen Sie darin keine Property und greifen Sie nicht auf Widgets zu.

## Einen Wert als anderen Typ darstellen

`fluidui.Mapped` stellt eine `Ref` ohne Kopie bidirektional als einen anderen Typ dar. So gelangt Ihr eigener Typ zu einem Steuerelement:

```go
type Mode string

mode := fluidui.NewProperty(Mode("light"))
choice := fluidui.Mapped(mode,
	func(m Mode) string { return string(m) },
	func(s string) Mode { return Mode(s) })
```

Binden Sie `choice` an eine `Select`. Die Auswahl eines Eintrags setzt dann `mode`. Übergeben Sie für einen schreibgeschützten Wert `nil` als letztes Argument.

Verwenden Sie `fluidui.FieldOf`, um ein einzelnes Feld einer Struktur zu bearbeiten. `fluidui.Lens` bewirkt dasselbe, wenn Sie die Adresse des Felds nicht ermitteln können: Sie übergeben eine Funktion, die den Teil liest, und eine weitere, die den vollständigen Wert mit dem geänderten Teil zurückgibt.

## An Elemente binden

Jede dieser Methoden gehört zu einem Element. Sie akzeptiert eine `Ref` des angegebenen Typs.

| Methode | Wert | Elemente | Richtung |
| --- | --- | --- | --- |
| `BindText` | `string` | Text und Typografie, Beschriftung, Badge, Schaltfläche, Umschalter, Tastaturtaste, Hinweis, Dropdown-Schaltfläche, Textbereich, Textansicht, Markdown-Ansicht | zeigt an |
| `BindValue` | `string` | Eingabefeld, Textbereich, Aufforderungseingabe, Auswahl, Optionsgruppe, Umschaltgruppe, Tabs, Kombinationsfeld, Befehl, OTP-Eingabe, Seitennavigation, Breadcrumb-Navigation, Baumansicht, Seitenleiste, Datumsauswahl, Kalender, Zeitauswahl, Akkordeon | bidirektional |
| `BindValue` | `string` | Dropdown-Menü, Kontextmenü | schreibt jede Auswahl |
| `BindChecked` | `bool` | Kontrollkästchen, Schalter, Umschalter | bidirektional |
| `BindNumber` | `float64` | Schieberegler, Karussell | bidirektional |
| `BindNumber` | `float64` von 0 bis 1 | Fortschrittsbalken | zeigt an |
| `BindItems` | `[]string` | Auswahl, Dropdown-Menü, Kontextmenü, Kombinationsfeld, Befehl | zeigt an |
| `BindItems` | `[]string` | Tag-Eingabe | bidirektional |
| `BindOptions` | `[]fluidui.SelectOption` | Auswahl, Dropdown-Menü, Kontextmenü | zeigt an |
| `BindEnabled` | `bool` | beliebiges Element | zeigt an |
| `BindVisible` | `bool` | beliebiges Element; ein Dialog oder ein anderes Overlay wird geöffnet und geschlossen | zeigt an |
| `BindOpen` | `bool` | Dialog, Warndialog, Sheet, Drawer, Popover, Hover-Karte, ausklappbarer Bereich, Akkordeon | bidirektional |
| `BindTitle` | `string` | Dialog, Warndialog, Sheet, Popover, Hover-Karte (ein Drawer übernimmt seinen Titel von `DrawerOptions`) | zeigt an |
| `BindDescription` | `string` | Dialog, Warndialog, Sheet, Popover, Hover-Karte | zeigt an |
| `BindError` | `string` | Eingabefeld, Textbereich, Datums- oder Zeitauswahl in einem Formular; ein leerer Wert löscht den Inhalt | zeigt an |
| `BindImage` | `string`, eine Bildquelle | Bild, Avatar | zeigt an |
| `BindMorphState` | `string` | ein Element mit Morph-Zuständen | zeigt an |
| `BindMotionVariant` | `string` | ein Element mit `WithMotion`; rufen Sie die Methode nach `WithMotion` auf | zeigt an |

- Ein Datum ist `YYYY-MM-DD` und eine Uhrzeit `HH:MM:SS`. Mehrere Datumsangaben, Umschalter oder Akkordeonabschnitte werden als eine durch Kommas getrennte Zeichenfolge dargestellt.
- Ein fokussiertes Textfeld behält die aktuelle Eingabe des Benutzers bei. Es übernimmt einen neuen Wert, wenn es den Fokus verliert oder bei der nächsten Bearbeitung.
- Wenn etwas gebunden wird, das ein Element nicht anzeigen kann, tritt ein Fehler auf und das Fenster wird nicht geöffnet.
- Eine Farbauswahl ist kein Element. Sie besitzt eine eigene Methode `BindValue`.

## Nach dem Öffnen des Fensters binden

`fluidui.Bind` verbindet ein Widget, das sich bereits in einem Fenster befindet. Dafür werden `*fluidui.UI` des Fensters, die ID des Widgets, eine `Ref` und eine `Target` benötigt, die angibt, was geändert werden soll. Rufen Sie die Funktion auf dem UI-Thread auf:

```go
_, err := fluidui.Bind(ui, "status", status, fluidui.Target[string]{Name: "text"})
```

Die Funktion gibt eine Funktion zum Aufheben der Bindung sowie einen Fehler zurück, wenn die ID unbekannt ist oder das Widget das Ziel nicht darstellen kann. [Ereignisse und Aktionen](/experimental/fluidui/events/#reach-the-window-from-your-code) zeigt, wie Sie `ui` abrufen.

## Formulare

Um eine Struktur zu bearbeiten, binden Sie jedes Steuerelement an eine `fluidui.FieldOf` einer Eigenschaft und fügen Sie die Steuerelemente in ein `fluidui.FormOf` ein, das den gesamten Wert prüft und übermittelt. Siehe [Listen, Formulare und Daten](/experimental/fluidui/notes-app/).

## Namen und Geheimnisse

`Named` bewahrt den Wert einer Eigenschaft bei einem Neuaufbau unter `wails3 dev`, und `MarkSecret` schließt ihn aus Entwicklungsaufzeichnungen aus. Siehe [Zustand bei einem Neuaufbau beibehalten](/experimental/fluidui/rebuild-state/).

## Ein vollständiges Programm

Drücken Sie die Schaltfläche, um hochzuzählen. Deaktivieren Sie das Kontrollkästchen, um den Zähler auszublenden.

<!-- compile: state -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const showBox = "show"

func main() {
	count, show := fluidui.NewProperty(0), fluidui.NewProperty(true)
	label := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("Pressed %d times", n)
	})
	counter := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(label).BindVisible(show).FontSize(24),
			fluidui.Button("Add one").OnClick(func() {
				count.Set(count.Get() + 1)
			}),
			fluidui.FlexRow(
				fluidui.Checkbox().ID(showBox).BindChecked(show),
				fluidui.NewLabel("Show the count").For(showBox),
			).Gap(8),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "counter",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "counter", Width: 420, Height: 220,
		Content: window.Content(counter),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- `count` und `show` bilden den Zustand. `label` wird aus `count` abgeleitet, sodass nichts die beiden synchron halten muss.
- Die Schaltfläche ändert nur `count`. Der Text wird automatisch aktualisiert.
- Beim Drücken schreibt das Kontrollkästchen in `show`, und `BindVisible` blendet den Text aus oder ein.
- `NewLabel` mit `For` macht die Wörter zu einem Teil des Kontrollkästchens: Wenn Sie darauf drücken, wird es aktiviert.

## Häufige Fehler

- **Einen Wert beim Aufbau des Baums lesen.** `.Disabled(busy.Get())` wird nur einmal festgelegt. Verwenden Sie `BindEnabled` mit einer `Ref`.
- **Den von `Get` zurückgegebenen Wert ändern und es dabei belassen.** Die Eigenschaft wurde nicht benachrichtigt. Rufen Sie `Set` auf.
- **Eine Map oder eine Struktur hinter einem Zeiger direkt ändern und anschließend `Set` damit aufrufen.** Die Eigenschaft enthält bereits diese Map oder diesen Zeiger. Daher sind die beiden Werte gleich, und niemand wird benachrichtigt. Dasselbe gilt für einen Slice aus Zeigern. Erstellen Sie stattdessen einen neuen Wert:

  ```go
  next := maps.Clone(scores.Get())
  next["Ada"] = 10
  scores.Set(next)
  ```

- **Langsame Arbeit in `Watch` oder in einer `Computed`-Funktion ausführen.** Sie werden in der Goroutine ausgeführt, die `Set` aufgerufen hat. Dabei kann es sich um den UI-Thread handeln, wodurch das Fenster nicht mehr reagiert.

Weiter: [Ereignisse und Aktionen](/experimental/fluidui/events/)
