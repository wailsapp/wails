---
title: "Zustand über einen Neubau hinweg beibehalten"
description: "Was wails3 dev vom laufenden Build an dessen Nachfolger übergibt, was es auslässt und wie Sie ohne beibehaltenen Zustand starten."
slug: "experimental/fluidui/rebuild-state"
sourcePath: "experimental/fluidui/rebuild-state.md"
---

Wenn Sie eine Go-Datei speichern, erstellt `wails3 dev` die Anwendung neu und startet den neuen Build.
Bevor der alte Build beendet wird, übergibt er seinen Zustand an den neuen. Das neue Fenster wird mit den eingegebenen Werten, der zuletzt geöffneten Registerkarte, der Scrollposition und der Position der Einfügemarke geöffnet.

Dies geschieht nur unter `wails3 dev` und bei Constructors **Run**, das diese Funktion verwendet. Beim Speichern einer Ansichtsdatei findet überhaupt kein Neubau statt, daher geht auch dabei nichts verloren: siehe [Ansichtsdateien](/experimental/constructor/views/). Eine erstellte Anwendung behält nichts bei.

## Ausprobieren

Starten Sie die Starter-Anwendung mit `wails3 dev`, geben Sie Ihren Namen in das Feld ein und klicken Sie auf **Begrüßen**. Ändern Sie dann `"Greet"` in `main.go` zu `"Say hello"` und speichern Sie. Die Anwendung startet neu; Ihr Name steht weiterhin im Feld und die Begrüßung wird weiterhin angezeigt. Im Terminal steht:

```text
[backend] Kept 2 values and 2 widget states across the rebuild
```

Die beiden Werte sind der Text des Feldes und die Begrüßung. Die beiden Widget-Zustände sind die Einfügemarke im Feld und der Fokus, der weiterhin auf der Schaltfläche liegt.

## Eigenschaften werden anhand ihres Namens wiederhergestellt

Eine Eigenschaft wird wiederhergestellt, wenn sie einen Namen hat. Sie erhält ihn auf eine von zwei Arten.

- **Durch das Binden an ein Steuerelement erhält sie einen Namen**, der sich aus der ID des Steuerelements und dem von der Bindung gesetzten Wert zusammensetzt. `fluidui.Input().ID("name").BindValue(name)` benennt die Eigenschaft `name.value`. Die Steuerelemente der Starter-Anwendung haben keine IDs und werden daher anhand ihrer Position benannt: Die Eigenschaft ihres Feldes heißt `@flex1/input1.value`, die ihrer Überschrift `@flex1/text1.text`. Ein positionsabhängiger Name ändert sich, wenn das Steuerelement verschoben wird, etwa weil ein weiteres Feld darüber eingefügt wird. Weisen Sie einem Steuerelement daher eine ID zu, wenn sein Wert eine solche Änderung überstehen muss. Eine an mehrere Steuerelemente gebundene Eigenschaft behält den ersten Namen.
- **`Named` benennt eine Eigenschaft, an die nichts gebunden ist**, beispielsweise einen Zähler, den Ihr Code verwaltet:

```go
count := fluidui.NewProperty(0).Named("count")
```

Eine Eigenschaft ohne Namen beginnt wieder mit dem Wert, den `main` ihr zuweist.

Ein `fluidui.Nav`, das die aktuelle Seite des Benutzers sowie dessen Vorwärts- und Rückwärtsverlauf enthält, wird auf dieselbe Weise wiederhergestellt, sobald es an ein Steuerelement gebunden ist.

### Code ändern

Der Anfangswert jeder Eigenschaft ist der Wert, den der Code ihr zuweist, beispielsweise `0` in `fluidui.NewProperty(0)`. Eine Eigenschaft wird nur wiederhergestellt, wenn ihr Anfangswert in beiden Builds identisch ist.

| Ihre Änderung | Nach dem Neubau |
| --- | --- |
| Nichts an der Eigenschaft | Sie hat ihren vorherigen Wert |
| Ihr Anfangswert, etwa von `fluidui.NewProperty(0)` zu `fluidui.NewProperty(5)` | Sie beginnt mit 5, sodass Ihre Änderung sichtbar wird |
| Ein Feld der enthaltenen Struktur wird hinzugefügt oder entfernt | Sie beginnt normalerweise mit ihrem neuen Anfangswert, da sich dieser ebenfalls geändert hat |
| Ihr Typ, etwa von `int` zu `string` | Sie beginnt mit ihrem Anfangswert und im Terminal steht `count: its type changed from int to string, so it started fresh` |
| Sie fügen eine Eigenschaft hinzu | Sie beginnt mit ihrem Anfangswert |

## Ihre Änderungen am Fenster werden anhand der ID wiederhergestellt

Jedes Widget hat eine ID: entweder die mit `.ID(...)` vergebene oder eine aus seiner Position im Fenster abgeleitete ID wie `@flex1/input2`. Innerhalb jedes Fensters werden Ihre Änderungen an einem Widget für das Widget mit derselben ID wiederhergestellt:

- die Scrollposition eines Scrollbereichs
- welches Widget den Fokus hatte
- die Einfügemarke und Auswahl in einem Textfeld
- der Wert eines Steuerelements, an das nichts gebunden ist, sofern sein Anfangswert in beiden Builds identisch ist

| Steuerelement | Sein Wert |
| --- | --- |
| Input, Textarea | Der Text |
| Checkbox, Switch, Toggle | Aktiviert oder nicht |
| Slider | Die Zahl |
| Select | Die Auswahl |
| Radio group, Pagination | Die Auswahl |
| Tabs | Die angezeigte Registerkarte |
| Collapsible, Accordion | Welche geöffnet sind |

### So wird ein Steuerelement wiederhergestellt

Ein wiederhergestelltes Steuerelement wird so gesetzt, wie eine Person es setzen würde, damit Ihr Code die Änderung empfängt: Ein `OnChange`- oder `OnOpenChange`-Handler wird ausgeführt und ein Suchfeld filtert erneut. Ein von einer Bindung befülltes Steuerelement erhält seinen Wert stattdessen aus seiner Eigenschaft, die anhand ihres Namens wiederhergestellt wird.

### Später hinzugefügte Widgets und Fensternamen

Ein Widget, das nach dem Öffnen des Fensters hinzugefügt wird, etwa eine Zeile, die eine Liste beim Eintreffen ihrer Daten ergänzt, erhält seinen Zustand zurück, sobald der neue Build es hinzufügt.

Fenster werden zuerst anhand ihres Namens und dann anhand ihres Titels unterschieden. Zwei geöffnete Fenster mit demselben Namen werden in der Reihenfolge beibehalten, in der sie geöffnet wurden, als `Notes` und `Notes (2)`.

## Was niemals beibehalten wird

- Eine Eigenschaft ohne Namen. Geben Sie ihr mit `Named` einen Namen.
- Ein Geheimnis: eine an ein Passwortfeld gebundene oder mit `MarkSecret` markierte Eigenschaft. Ein Passwortfeld behält auch weder Einfügemarke noch Auswahl bei.
- Ein mit `fluidui.Computed` erstellter berechneter Wert. Er wird erneut aus den Werten berechnet, von denen er abhängt.
- Ein Wert, der nach dem Schreiben als JSON nicht unverändert wiederhergestellt wird, beispielsweise ein Wert, der einen Zeiger oder eine Funktion enthält. Der Zustand wird im Arbeitsspeicher als JSON zwischen den Builds übergeben und niemals auf die Festplatte geschrieben.
- Zwei Eigenschaften mit demselben Namen, etwa wenn zwei Fenster jeweils eine eigene Eigenschaft erstellen und an ein Steuerelement mit derselben ID binden. Keine der beiden wird beibehalten und im Terminal steht `count: two properties have this name, so neither was kept; give one its own with Named`.
- Alles, was kein Wert ist: geöffnete Dateien, Netzwerkverbindungen, Goroutinen.
- Der Zustand einer Webseite. Dafür sorgt das eigene Neuladen des Frontend-Entwicklungsservers.

Das Terminal meldet einmal pro Sitzung, was nicht beibehalten werden konnte, nicht bei jedem Speichern.

## Wenn ein Wert nicht wiederhergestellt wird

Sehen Sie zuerst im Terminal nach: Alles, was nicht beibehalten werden konnte, wird dort beim ersten Mal gemeldet. Prüfen Sie anschließend:

1. **Hat die Eigenschaft einen Namen?** Binden Sie sie an ein Steuerelement oder rufen Sie `Named` auf.
2. **Hat sich ihr Anfangswert geändert?** Dann soll der neue Anfangswert angezeigt werden.
3. **Hat das Widget in beiden Builds dieselbe ID?** Eine aus einem Zähler oder einem Zufallswert erzeugte ID ist in jedem Build neu.
4. **Handelt es sich um ein Geheimnis?** Geheimnisse werden niemals wiederhergestellt.

### Wenn der alte Build langsam ist

Wenn der laufende Build nicht innerhalb von 1.5 Sekunden antwortet, startet der neue Build, ohne etwas beizubehalten, und im Terminal steht `the build that was running did not answer in time (paused in a debugger?), so this one started fresh`.
Das geschieht, wenn die Anwendung an einem Haltepunkt angehalten wurde oder zu ausgelastet ist, um zu antworten. Constructor lässt eine an einem Haltepunkt angehaltene Anwendung weiterlaufen, bevor sie neu erstellt wird, sodass ihr Zustand beibehalten wird.

### Windows und Mobilgeräte

Unter Windows wird der laufende Build beendet, bevor der neue startet. Sein Zustand wird daher unmittelbar vor dem Beenden erfasst und auf dieselbe Weise wiederhergestellt.

Auf Smartphones und Tablets wird nichts beibehalten: Die Anwendung läuft auf dem Gerät und ist für `wails3 dev` nicht erreichbar.

## Ohne beibehaltenen Zustand starten

| Ziel | Vorgehen |
| --- | --- |
| Einmal ohne beibehaltenen Zustand neu starten | Gib im `wails3 dev`-Terminal `n` ein und drücke die Eingabetaste |
| Während einer gesamten Sitzung nichts beibehalten | Führe `wails3 dev --fresh` aus |
| In Constructor ohne beibehaltenen Zustand neu starten | Klicke neben „Stop“ auf **Frisch neu starten** |

## Werte während der Ausführung anzeigen und ändern

Mit denselben Namen kannst du die Eigenschaften einer laufenden Anwendung ohne erneuten Build anzeigen und ändern. Sie werden in Constructors Bereich **Zustand** aufgeführt: siehe [Der Bereich „Zustand“](/experimental/constructor/visual-editor/#the-state-panel). Ein KI-Agent erledigt dasselbe über die Werkzeuge der Anwendung: siehe [Screenshots und KI-Agenten](/experimental/fluidui/agents/).

Weiter: [Bekannte Einschränkungen](/experimental/fluidui/what-to-expect/).
