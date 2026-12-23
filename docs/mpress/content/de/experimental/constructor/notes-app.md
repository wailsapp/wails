---
title: "Eine Notizen-App aus einer Datendatei"
description: "Erstellen Sie eine Notizenanwendung aus Ansichten und einer Datendatei – ganz ohne eigenen Go-Code."
slug: "experimental/constructor/notes-app"
sourcePath: "experimental/constructor/notes-app.md"
---

Bisher begann alles mit Go. Diesmal nicht. Vier Befehle erstellen eine Notizen-App, die Ihre Eingaben speichert:

@image{light="/assets/constructor/notes-design-light.webp" dark="/assets/constructor/notes-design-dark.webp" alt="Das Notes-Beispiel in Constructor: Liste, Editor und Statusleiste auf der Arbeitsfläche, jeweils mit der zugehörigen Eigenschaft oder Aktion verbunden" expand}

```sh
wails3 init -n notes -t views-blank
cd notes
wails3 edit data new note --fields 'title!,body:text,done:bool'
wails3 edit data scaffold note --view home --replace
wails3 dev
```

## Was Sie erhalten

Sie erhalten neben einem Formular eine Liste mit Notizen sowie die Aktionen „Neu“, „Speichern“ und „Löschen“. Die Notizen werden in `data.db` im Anwendungsordner unter `os.UserConfigDir()` gespeichert und sind beim nächsten Start wieder vorhanden. Das erste Objekt führt `go mod tidy` aus, weil dieser Befehl die Datenbank in das Projekt einbindet. Ein Projekt ohne Datendatei enthält kein SQLite.

## Das Datenobjekt erstellen

`wails3 edit data new` hat `views/data/note.data.json` geschrieben. Diese Datei ist die maßgebliche Datenquelle für eine Notiz. Sie enthält einfaches JSON: ein Objekt in einer Datei, stets in derselben Reihenfolge:

```json
{
  "version": 1,
  "name": "Note",
  "table": "note",
  "fields": [
    { "id": "id", "name": "ID", "type": "string", "key": true },
    { "id": "title", "name": "Title", "type": "string", "required": true },
    { "id": "body", "name": "Body", "type": "text" },
    { "id": "done", "name": "Done", "type": "bool" }
  ]
}
```

## Die Go-Struktur generieren

Daraus schreibt `wails3 edit sync` die Datei `views/note_gen.go` mit einer Struktur, wie Sie sie auch selbst schreiben würden. Diese Struktur wird ausgeliefert:

```go
type Note struct {
	ID    string `data:"id,key"`
	Title string `data:"title"`
	Body  string `data:"body"`
	Done  bool   `data:"done"`
}
```

## Die Ansicht erzeugen

`wails3 edit data scaffold` hat eine gewöhnliche Ansicht geschrieben. Ändern Sie sie daher wie jede andere Ansicht. Die Verbindung stellt ein `data-source`-Knoten her, vergleichbar mit Delphis `TDataSource`. Er stellt selbst nichts dar:

```json
{ "id": "data", "type": "data-source", "props": { "object": "note", "name": "notes" } }
```

### Von der Datenquelle bereitgestellte Namen

Eine Liste und ein Formular binden die bereitgestellten Elemente unter denselben Namen, die auch ein eigenes Modell hätte:

| Name | Bedeutung |
| --- | --- |
| `notes.rows` | `rows` einer Liste |
| `notes.current` | `selected` einer Liste und die vom Formular bearbeitete Notiz |
| `notes.current.title` | Eines seiner Felder |
| `notes.new` | Beginnt eine neue Notiz |
| `notes.save` | Speichert `notes.current`. Weisen Sie dies dem `submit` eines Formulars oder dem `click` einer Schaltfläche zu |
| `notes.delete` | Löscht `notes.current` |
| `notes.remove` | Löscht die Zeile, in der die Aktion verwendet wird |

Fügen Sie zum Sortieren `"order": "-title"` mit Kommas zwischen den Feldern und für die ersten fünfzig Einträge `"limit": 50` hinzu. Zwei Ansichten mit demselben Knoten verwenden gemeinsam dieselben Zeilen.

## Das Objekt zur Laufzeit ändern

Ändern Sie das Objekt, während die Anwendung läuft:

```sh
wails3 edit data add-field note mood
wails3 edit data scaffold note --view home --replace
```

Das Feld erscheint innerhalb von weniger als einer Sekunde im laufenden Fenster, ohne dass zuvor etwas kompiliert wird; `wails3 dev` führt den Build im Hintergrund aus. Bis dieser abgeschlossen ist, verwendet das Fenster einen aus der Datei erzeugten Typ. Darauf weist auch das Protokoll hin. Jeder Befehl gibt unter `rebuild` und `why` an, ob eine laufende Anwendung die Änderung anzeigen kann, und begründet dies. Das erste Objekt meldet, dass ein Build erforderlich ist, weil die Anwendung noch keine Datenbank enthielt.

### Ein Feld umbenennen

So benennen Sie ein Feld um:

```sh
wails3 edit data rename-field note title heading
```

Die ID bleibt erhalten. Daher bleiben auch die Spalte und ihre Werte erhalten, und die Datendatei merkt sich den alten Namen. Ansichten, die das Feld verwenden, werden entsprechend geändert, jedoch nur an Stellen, an denen sie das Feld benennen. Die Beschriftung eines Steuerelements, etwa **Title** über dem Eingabefeld, ist Text, den Sie nach Bedarf ändern können. Eine Ansicht, die neben Notizen auch andere Elemente auflistet, müssen Sie selbst anpassen, weil `{row.title}` nicht angibt, welche Liste gemeint ist. Der Befehl weist darauf hin.

`wails3 edit sync` liest Ihren Go-Code, um die Feldnamen in `data.Where`, `data.OrderBy`, `data.Condition` und `data.Query` zu prüfen. Ein alter Name bricht den Build ab und meldet den aktuellen Namen. Eine Abfrage lässt sich nur dann eindeutig prüfen, wenn sie einem Store zugeordnet werden kann. Eine an anderer Stelle erstellte Abfrage wird nur gemeldet, wenn keine Struktur diesen Namen besitzt.

### Ein Feld entfernen

`wails3 edit data remove-field` verweigert das Entfernen eines Feldes, das von einer Ansicht verwendet wird oder für das Datensätze einen Wert enthalten. Mit `--force` wird das Feld aus der Struktur entfernt; seine Spalte und seine Werte bleiben in der Datenbank erhalten. `add-field` stellt es mit demselben Namen und Typ einschließlich aller Werte wieder her.

## Einen Hook hinzufügen

Fügen Sie für Aufgaben, die sich nicht ohne Code lösen lassen, einen Hook hinzu. Er ist eine Methode der generierten Struktur und befindet sich in einer eigenen Datei daneben:

```sh
wails3 edit data hook note BeforeSave
```

```go
func (n *Note) BeforeSave() error {
	n.Mood = "checked by a hook"
	return nil
}
```

Ein Hook ist Go-Code, daher ist hierfür ein Build erforderlich. `BeforeSave` kann die Notiz ändern oder einen Fehler zurückgeben, um das Speichern abzubrechen. `BeforeDelete` ist das entsprechende Gegenstück für das Löschen. Ein aus einer Datei erzeugter Typ besitzt keine Methoden. Solange die Datei dem Build voraus ist, wird ein Hook daher nicht ausgeführt. Sowohl das Protokoll als auch der Befehl weisen darauf hin.

## No-Code verlassen

Um No-Code vollständig zu verlassen, schreiben Sie ein Modell mit denselben Namen. Ein Typ `Notes` neben `note_gen.go` mit den Eigenschaften `Rows` und `Current` sowie `New`, `Save`, `Delete` und `Remove` übernimmt die Datenquelle, ohne dass sich die Ansicht ändert. Eine einzelne Aktion in Go ersetzt nur diese Aktion. Mit `datasource.New` und `datasource.Bind` in `pkg/fluidui/view/datasource` erhalten Sie ein `data-source` in reinem Go; `fluidui.List` und `fluidui.FormOf` übernehmen dessen Bestandteile unverändert.

## Wenn ein Build nicht zu seinen Dateien passt

Ein `production`-Build ohne `note_gen.go` für eine Datendatei lässt sich nicht kompilieren, weil nichts definiert, was die Ansichten verwenden. Ist sein `note_gen.go` älter als die Datendatei, verweigert er den Start und nennt den Grund. `wails3 build` generiert diese Dateien zuerst. Dieser Fall tritt daher nur bei einem direkten `go build` auf, bei dem dies nicht geschah.
Die Synchronisierung verweigert zwei Objekte mit demselben Namen, zwei Felder mit derselben ID, eine zusätzlich von Ihnen manuell geschriebene Struktur sowie ein Feld, das ohne `remove-field` aus einer Datendatei entfernt wurde.

Dieselbe in Go geschriebene App finden Sie unter [Eine Notiz-App erstellen](/experimental/fluidui/notes-app/) in einer einzigen Datei sowie Schritt für Schritt unter [Notizen in Go mit FluidUI](/tutorials/05-notes-fluidui/).

Weiter: [Komponenten und Themes](/experimental/constructor/components-themes/).
