---
title: "Funktionsweise von FluidUI"
description: "Das mentale Modell: Elemente, die Content-Funktion, Zustand und Bindings, IDs, Threads und was bei einem Rebuild erhalten bleibt."
slug: "experimental/fluidui/how-it-works"
sourcePath: "experimental/fluidui/how-it-works.md"
---

Diese Seite erläutert die Konzepte hinter einer FluidUI-Anwendung. Sie enthält keine schrittweise Anleitung. Lesen Sie sie nach dem
[Schnellstart](/experimental/fluidui/first-app/), wenn Sie verstehen möchten, warum der Code so aufgebaut ist.

## Ein Fenster ist ein Baum aus Elementen

Sie beschreiben ein Fenster als Baum. Jeder Knoten ist ein `fluidui.Element`, das Sie durch den Aufruf einer Funktion erstellen:

```go
fluidui.FlexColumn(
	fluidui.Text("Settings").FontSize(24),
	fluidui.FlexRow(
		fluidui.Button("Cancel").Variant(fluidui.Outline),
		fluidui.Button("Save"),
	).Gap(8),
).Padding(24).Gap(12)
```

Eine Methode eines Elements wie `Padding` oder `Variant` legt eine seiner Eigenschaften fest und gibt das Element zurück, sodass sich Aufrufe verketten lassen. Das Layout verwendet Flexbox: siehe [Layout](/experimental/fluidui/layout/).

Eine eigene Komponente ist eine Funktion, die ein Element zurückgibt. Siehe
[Eigene Komponenten](/experimental/fluidui/components-in-go/).

## Zwei Möglichkeiten, ein Element zu erstellen

Viele Widgets haben einen Kurznamen und einen Namen mit `New`.

```go
fluidui.Button("Save").Variant(fluidui.Outline).OnClick(save)
fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: save})
```

- Der **Kurzname** nimmt den anzuzeigenden Inhalt des Widgets entgegen; alles Weitere fügen Sie mit verketteten Methoden hinzu.
  Die Anleitungen verwenden diesen Stil.
- Der **`New`-Name** nimmt eine Props- oder Optionsstruktur entgegen. Die
  [Komponentenseiten](/experimental/fluidui/reference/components/) verwenden diesen Stil, und einige
  größere Widgets wie `NewDataTable` sind nur in dieser Form verfügbar.

Beide geben ein `Element` zurück, unterstützen dieselben Methoden und lassen sich in einem Baum kombinieren.

## Die Content-Funktion wird einmal ausgeführt

`window.Content` nimmt eine Funktion entgegen, die den Baum zurückgibt. FluidUI ruft sie beim Öffnen des Fensters **einmal pro Fenster** auf. Sie ist keine Renderfunktion: Wenn sich ein Wert ändert, wird sie nicht erneut aufgerufen, und es wird kein alter Baum mit einem neuen verglichen.

Aus dem Rückgabewert der Funktion werden echte Widgets, die bestehen bleiben. Jedes verwaltet seinen eigenen Zustand, beispielsweise den Text in einem Feld oder die Scrollposition einer Liste. Um die Anzeige des Fensters zu ändern, ändern Sie einen Wert, an den ein Widget gebunden ist. Die Methoden eines Elements dienen zu dessen Aufbau; rufen Sie sie daher auf, bevor das Fenster das Element übernimmt.

Bei einer Liste wird Ihr Code erneut ausgeführt. `fluidui.List` ruft Ihre Zeilenfunktion für jede Zeile auf, die sichtbar wird oder sich ändert. Siehe
[Listen, Formulare und Daten](/experimental/fluidui/notes-app/).

## Zustand befindet sich in Properties

Ein `fluidui.Property` enthält einen Wert. Ein **Binding** verbindet eine Property mit einem Aspekt eines Widgets: Ändert sich die Property, wird dieses Widget direkt aktualisiert.

```go
name := fluidui.NewProperty("")

fluidui.Input().BindValue(name) // both ways: typing sets name, and setting name fills the field
fluidui.Text("").BindText(name) // one way: the text follows name
```

Erstellen Sie Properties außerhalb der Content-Funktion oder innerhalb davon, wenn sie nur von diesem Fenster verwendet werden. Eine Property, an die zwei Fenster gebunden sind, stellt einen einzigen Wert dar; beide Fenster folgen daher diesem Wert.

`Set` bewirkt nichts, wenn der neue Wert dem alten entspricht. Ändern Sie daher nicht das Ziel eines Zeigers oder den Inhalt einer Map, um anschließend erneut `Set` aufzurufen: Es erfolgt keine Benachrichtigung. Erstellen Sie eine geänderte Kopie und übergeben Sie diese an `Set`. Ein Slice aus `Get` ist eine Kopie des Slice; Sie können daher Elemente anhängen und das Ergebnis an `Set` übergeben.

[Zustand und Binding](/experimental/fluidui/state/) behandelt die weiteren Bindings sowie Werte, die aus anderen Werten abgeleitet werden.

## IDs

Die meisten Elemente benötigen keine ID. FluidUI benennt jedes Widget anhand seiner Position im Baum. Weisen Sie einem Element mit `.ID(...)` eine ID zu, wenn etwas es später wiederfinden muss: Ihr Code, ein anderes Element (beispielsweise eine Schaltfläche, die einen Dialog öffnet), ein Test oder ein KI-Agent.

```go
const nameField = "name"

fluidui.Input().ID(nameField).Placeholder("Your name")
```

IDs sind innerhalb eines Fensters eindeutig.

## Aktionen und Threads

Ein Fenster verfügt über einen **UI-Thread**, der die Darstellung und Eingaben verarbeitet. Es gibt zwei Möglichkeiten, auf ein Widget zu reagieren; sie werden an unterschiedlichen Stellen ausgeführt.

| Ihr Code | Ausführungsort | Verwendung |
| --- | --- | --- |
| `OnClick`, `OnChange` | Auf dem UI-Thread | Kurze Vorgänge wie das Setzen einer Property oder das Verschieben des Fokus |
| `Do`, `DoWith` | Außerhalb des UI-Threads, pro Fenster jeweils eine Aktion nach der anderen und in der vorgegebenen Reihenfolge | Alles, was langsam sein oder fehlschlagen kann: Dateien, das Netzwerk oder eine Datenbank |

Ein langsamer `OnClick` lässt das Fenster einfrieren. Eine langsame Aktion tut dies nicht, nachfolgende Aktionen müssen jedoch warten. Ein Fehler aus einer Aktion wird dem Benutzer angezeigt.

```go
fluidui.Button("Clear").OnClick(func() { name.Set("") })
fluidui.Button("Save").DoWith(fluidui.With(name, save))
```

`DoWith` übergibt Ihrer Funktion den Wert, den er beim Drücken der Schaltfläche hatte. Hier ist `save` ein `func(string) error`.

Das Setzen einer Property ist aus jeder Goroutine sicher. Eine Aktion oder eine eigene Goroutine kann daher einfach `Set` aufrufen. Aufrufe am Fenster selbst, beispielsweise `Focus`, gehören auf den UI-Thread. Übergeben Sie sie von jeder anderen Stelle an `Post`, wie der nächste Abschnitt zeigt. Siehe
[Ereignisse und Aktionen](/experimental/fluidui/events/).

## Element, Widget und UI

In der API kommen drei Bezeichnungen vor. Meist benötigen Sie nur die erste.

- Ein **`Element`** beschreibt, was erstellt werden soll. Aus diesen Elementen bauen Sie den Baum auf.
- Ein **`Widget`** ist das aktive Steuerelement hinter einem Element. Es ist öffentlich, aber nicht stabil; bevorzugen Sie daher Bindings.
- Eine **`UI`** ist die Menge der aktiven Widgets eines Fensters. Verwenden Sie sie, um ein Widget über seine ID anzusprechen oder Arbeit auf dem UI-Thread ausführen zu lassen.

`window.WithView` stellt Ihnen beim Öffnen eines Fensters dessen `UI` bereit:

```go
var ui *fluidui.UI

content := window.Content(build, window.WithView(func(v *window.View) { ui = v.UI }))
```

Später aus einer Aktion heraus:

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

## Bei einem Rebuild

Wenn Sie unter `wails3 dev` eine Go-Datei speichern, wird ein neues Programm gebaut und gestartet. Die Content-Funktion wird im neuen Programm erneut ausgeführt. Bevor das alte Programm beendet wird, übergibt es seinen Zustand: benannte Properties sowie eingegebene und ausgewählte Inhalte und Scrollpositionen. Durch das Binden einer Property erhält sie einen Namen. Unter [Zustand über einen Rebuild hinweg erhalten](/experimental/fluidui/rebuild-state/) erfahren Sie, was wiederhergestellt wird und was nicht.

## Wenn Sie von React, Flutter oder SwiftUI kommen

Der Code wirkt vertraut – ein durch Funktionen aufgebauter Baum –, verhält sich jedoch anders.

| Mögliche Erwartung | In FluidUI |
| --- | --- |
| Eine Render-, `build`- oder `body`-Funktion, die bei Zustandsänderungen erneut ausgeführt wird | Die Content-Funktion wird einmal pro Fenster ausgeführt |
| Das Framework vergleicht Bäume und aktualisiert die Unterschiede | Ein Binding aktualisiert sein Widget direkt |
| Innerhalb einer Komponente deklarierter Zustand | Ein `Property` ist ein gewöhnlicher Go-Wert: Speichern Sie ihn an einer beliebigen Stelle und übergeben Sie ihn |
| Während eines Renderdurchlaufs neu berechnete abgeleitete Werte | `fluidui.Computed` folgt den Werten, die daraus gelesen werden |
| Etwas mit einem `if` im Baum anzeigen | Erstellen und mit `BindVisible` ein- oder ausblenden |

Ein `if` oder eine Schleife in der Content-Funktion funktioniert weiterhin. Damit wird festgelegt, welchen Ausgangszustand das Fenster hat; eine erneute Ausführung erfolgt nicht.

Als Nächstes: [Layout](/experimental/fluidui/layout/).
