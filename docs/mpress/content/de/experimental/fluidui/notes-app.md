---
title: "Listen, Formulare und Daten"
description: "Listen mit Datensätzen, ein Formular zum Bearbeiten eines Datensatzes sowie Speicherung auf einem Datenträger oder in einer Datenbank, veranschaulicht anhand einer Notiz-App in einer einzigen Go-Datei."
slug: "experimental/fluidui/notes-app"
sourcePath: "experimental/fluidui/notes-app.md"
---

Dieser Leitfaden zeigt die Bestandteile, die die meisten Anwendungen benötigen: eine Liste mit Datensätzen, ein Formular zum Bearbeiten eines Datensatzes und einen Speicherort dafür – auf einem Datenträger oder in einer Datenbank. Dazu verwendet er eine vollständige Anwendung, eine Notiz-App in einer einzigen Datei, und erläutert anschließend jeden Teil. Ersetze den gesamten Inhalt von `main.go` damit und speichere die Datei.

Vorausgesetzt werden [Zustand und Bindung](/experimental/fluidui/state/) sowie
[Ereignisse und Aktionen](/experimental/fluidui/events/). Wenn Sie eine ähnliche Anwendung lieber Schritt für Schritt mit SQLite-Speicherung erstellen möchten, folgen Sie dem Tutorial [Notizen in Go mit FluidUI](/tutorials/05-notes-fluidui/).
Wie Sie eine Notizen-App erstellen, ohne Go-Code zu schreiben, erfahren Sie unter
[Eine Notizen-App aus einer Datendatei](/experimental/constructor/notes-app/).

## Die vollständige Anwendung

<!-- compile: notes -->
```go
// Command notes is a notes application in one file: a list of structs, a form on a
// struct, and JSON kept under the user's config directory.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

func noteID(n Note) string { return n.ID }

// The IDs of what a test presses, types into and reads. Nothing else needs one: a
// window names the rest by their place.
const (
	newButton    = "new"
	noteList     = "notes"
	noteCount    = "count"
	hint         = "nothing"
	noteForm     = "note"
	titleField   = "title"
	titleInput   = "title-input"
	bodyInput    = "body-input"
	saveButton   = "save"
	deleteButton = "delete"
)

func load(file string) ([]Note, error) {
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var notes []Note
	return notes, json.Unmarshal(data, &notes)
}

// store replaces the file in one step, so a failed write loses nothing.
func store(file string, notes []Note) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(notes, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(file+".tmp", data, 0o644); err != nil {
		return err
	}
	return os.Rename(file+".tmp", file)
}

// notes is the window. It reads the notes first, so a file it cannot read stops here.
func notes() fluidui.Element {
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	file := filepath.Join(dir, "wails-notes", "notes.json")
	stored, err := load(file)
	if err != nil {
		log.Fatal(err)
	}
	rows := fluidui.NewProperty(stored)
	current := fluidui.NewProperty(Note{})
	fluidui.Keep(rows, func(all []Note) error { return store(file, all) })

	save := func(n Note) error {
		all := rows.Get()
		if i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID }); i >= 0 {
			all[i] = n
		} else {
			all = append(all, n)
		}
		rows.Set(all)
		return nil
	}
	remove := func(n Note) error {
		rows.Set(slices.DeleteFunc(rows.Get(), func(o Note) bool { return o.ID == n.ID }))
		return nil
	}
	row := func(n Note) fluidui.Element {
		return fluidui.FlexColumn(fluidui.Text(n.Title).Weight(600), fluidui.Text(n.Body).FontSize(12)).Gap(2)
	}
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })
	count := fluidui.Computed(rows, func(all []Note) string {
		if len(all) == 1 {
			return "1 note"
		}
		return fmt.Sprint(len(all), " notes")
	})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").ID(newButton).OnClick(func() {
				current.Set(Note{ID: strconv.FormatInt(time.Now().UnixNano(), 36)})
			}),
			fluidui.List(rows, row).ID(noteList).Key(noteID).Select(current).Grow(1),
			fluidui.Text("").ID(noteCount).BindText(count).FontSize(12),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").ID(hint).BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().ID(titleInput).BindValue(title)).ID(titleField).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().ID(bodyInput).BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save").ID(saveButton),
				fluidui.Button("Delete").ID(deleteButton).Variant(fluidui.Destructive).DoWith(fluidui.With(current, remove)),
			).Gap(8),
		).ID(noteForm).BindVisible(editing).Grow(1).Padding(24),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/notes-light.webp" dark="/assets/fluidui/notes-dark.webp" alt="Die Notiz-App mit drei Notizen: „Einkäufe“ ist in der Liste ausgewählt; Titel und Notiz sind zum Bearbeiten geöffnet, daneben befinden sich „Speichern“ und „Löschen“" expand}

## Funktionsweise der Notiz-App

### Ein Typ für alles

`Note` erfüllt vier Aufgaben: Der Typ repräsentiert eine Listenzeile, den Wert des Formulars, das Argument der Speicheraktion und die auf dem Datenträger gespeicherten Daten. Felder werden nicht von einer Struktur in eine andere kopiert.

### Fenster und Zustand

`notes` ist das Fenster. `window.Content` übernimmt es, denn ein Fenster benötigt lediglich eine Funktion, die ein `Element` zurückgibt. `rows` enthält alle Notizen. `current` enthält die gerade bearbeitete Notiz als Entwurf. Eine Änderung daran erreicht `rows`, wenn `save` ausgeführt wird.

### Die Liste

`fluidui.List` zeigt `rows` mit einem `Element` pro Zeile an. Nur die sichtbaren Zeilen existieren, sodass zehntausend Notizen denselben Aufwand wie eine Bildschirmseite verursachen. `Key` legt fest, wodurch eine Zeile identifiziert wird. `Select` kopiert die ausgewählte Zeile nach `current`, sodass das Drücken einer Zeile das Formular ausfüllt. Ein Wert, dessen Schlüssel zu keiner Zeile gehört, wählt nichts aus. So beginnt **Neue Notiz** eine Notiz, die noch nicht in der Liste enthalten ist; beim Löschen einer Zeile wird `current` geleert.

### IDs

Nur Elemente, auf die ein Test drückt, in die er Text eingibt oder die er ausliest, besitzen eine ID. Die IDs sind Konstanten, sodass ein Tippfehler zu einem Kompilierungsfehler führt. Alle anderen Elemente benötigen keine ID: Ein Fenster bezeichnet sie anhand ihrer Position und die Zeilen einer Liste anhand ihrer Position innerhalb der Zeile.

### Felder und abgeleitete Werte

`fluidui.FieldOf` stellt ein Feld von `current` so bereit, dass ein Steuerelement es binden kann. Eine Eingabe in **Titel** ändert daher `Title`, während `Body` unverändert bleibt. `fluidui.Computed` leitet einen Wert ab und hält ihn aktuell: hier die Anzahl der Notizen sowie die Entscheidung, ob das Formular oder der Hinweis angezeigt wird.

### Das Formular und seine Aktionen

`fluidui.FormOf` ist ein Formular für `current`. `Required` genügt: Drückst du bei leerem Titel auf **Speichern**, zeigt das Feld den Grund an und erhält den Fokus. Die letzte Schaltfläche mit der Standardvariante sendet das Formular ab, ebenso wie die Eingabetaste in einem einzeiligen Feld. Dabei wird `save` mit dem Stand der Notiz zu diesem Zeitpunkt ausgeführt. Aktionen werden einzeln, der Reihe nach und außerhalb des UI-Threads ausgeführt. Daher können `save` und `remove` den Wert von `rows` ohne Sperre lesen und setzen. `DoWith` und `fluidui.With` behandeln **Löschen** auf dieselbe Weise.

### Auf Datenträger speichern

`fluidui.Keep` ruft nach jeder Änderung außerhalb des UI-Threads `store` auf, sodass die Oberfläche nie auf den Datenträger wartet. Treffen während des Speicherns weitere Änderungen ein, wird nur die neueste geschrieben. `store` schreibt eine neue Datei und benennt sie um, sodass bei einem fehlgeschlagenen Schreibvorgang nichts verloren geht. Speichere die Daten in `os.UserConfigDir()` und nicht neben der Anwendung, da diese sich an einem Ort ohne Schreibberechtigung befinden kann.

### Fehler

Gibt eine Aktion oder ein `Keep` einen Fehler zurück, wird dieser in einer Toast-Benachrichtigung angezeigt. `store` muss daher nur beschreiben, was fehlgeschlagen ist. Das Standardverhalten kann ersetzt werden. `UI.OnActionError` empfängt jeden Fehler.

## Listen mit Datensätzen

Eine Liste mit Datensätzen besteht aus einem `fluidui.Property` eines Slices, einer Funktion zum Erzeugen einer Zeile und `Key`. Ersetze `main.go` durch Folgendes und führe es aus. Es enthält zwei Notizen mit demselben Titel:

<!-- compile: rows -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

type Note struct {
	ID, Title, Body string
}

func main() {
	notes := fluidui.NewProperty([]Note{
		{"1", "Shopping list", "Milk and eggs"},
		{"2", "Shopping list", "Flour and butter"},
	})
	current, opened := fluidui.NewProperty(Note{}), fluidui.NewProperty("Nothing opened yet")
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	records := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.List(notes, func(n Note) fluidui.Element { return fluidui.Text(n.Title) }).
				Key(func(n Note) string { return n.ID }).
				Select(current).
				OnRow(func(n Note) error {
					opened.Set("Opened note " + n.ID)
					return nil
				}).Height(fluidui.Px(120)),
			fluidui.Input().BindValue(body).Fluid(),
			fluidui.Text("").BindText(opened).Muted(),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "Records",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Records", Width: 420, Height: 300,
		Content: window.Content(records),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/rows-light.webp" dark="/assets/fluidui/rows-dark.webp" alt="Zwei Datensätze mit demselben Titel; der zweite ist ausgewählt, und das darunterliegende Feld zeigt seinen Inhalt sowie die geöffnete Notiz" expand}

### Warum Zeilen Schlüssel benötigen

Drücke auf die zweite Zeile. Daraufhin erscheint **Mehl und Butter**, weil `Key` festlegt, dass eine Zeile unabhängig von ihrem angezeigten Inhalt durch ihre `ID` bestimmt wird. Dadurch kann die ausgewählte Zeile sicher gespeichert oder gelöscht werden. Schlüssel müssen eindeutig und dürfen nicht leer sein. Außerdem dürfen sie sich beim Bearbeiten eines Datensatzes nicht ändern. Verwende daher eine ID und niemals einen Titel. `Select` benötigt `Key` und startet ohne diesen Wert nicht.

### Zeilen auswählen und öffnen

`Select` legt eine Kopie der gesamten Zeile in `current` ab; diese Kopie wird vom Formular bearbeitet. `OnRow` wird mit der ausgewählten Zeile in der Aktionswarteschlange ausgeführt und darf daher langsam sein. Dabei erhält die Funktion den Stand der Zeile zum Zeitpunkt der Auswahl.

### Höhe der Liste

Eine Liste füllt ihr übergeordnetes Element aus, sofern du ihr keine Höhe vorgibst. Innerhalb eines scrollbaren Elements steht keine auszufüllende Höhe zur Verfügung. Deshalb ist die Liste so hoch wie ihre Zeilen, höchstens jedoch so hoch wie das Fenster, und scrollt den übrigen Inhalt selbst.

## In einer Datenbank speichern

### Tabelle definieren

`pkg/data` speichert Structs in SQLite und ist vollständig in Go implementiert, sodass dem Build keine C-Bibliothek hinzugefügt wird. Das Struct ist das Schema, und SQL ist nicht erforderlich. Dadurch verwenden das Formular, die Zeile und der Datensatz denselben Wert:

```go
type Note struct {
	ID    string
	Title string
	Body  string
}

db, err := data.OpenApp("notes") // data.db in the user's config folder
if err != nil {
	log.Fatal(err)
}
store, err := data.Open[Note](db) // makes the table, or adds what is new
if err != nil {
	log.Fatal(err)
}
all, err := store.Rows(data.OrderBy("Title")) // a live list, loaded before the window opens
if err != nil {
	log.Fatal(err)
}
```

### An die Oberfläche binden

`all` wird wie jedes `Ref` gebunden. `store.Put` und `store.Delete` sind unmittelbar die Funktionen, die ein Formular und eine Aktion übernehmen. `fields` steht für die Formularfelder, wie in der vollständigen Anwendung oben:

```go
fluidui.List(all, row).ID(noteList).Key(noteID).Select(current)
fluidui.FormOf(current, store.Put, fields...).ID(noteForm)
fluidui.Button("Delete").ID(deleteButton).DoWith(fluidui.With(current, store.Delete))
fluidui.Button("New note").ID(newButton).OnClick(func() { current.Set(Note{ID: data.NewID()}) })
```

Ein Schreibvorgang läuft wie jede Aktion außerhalb des UI-Threads. Wenn die Aktion endet, ist die Liste bereits auf dem aktuellen Stand. Ein Fehlschlag wird als Fehler der Aktion zurückgegeben. Weise einem Entwurf beim Erstellen seine ID zu, damit zweimaliges Speichern denselben Datensatz aktualisiert.

### Abhängigkeiten und Umbenennungen

Führe nach dem ersten Import `go mod tidy` aus. Dadurch wird der Treiber zu `go.mod` hinzugefügt. Ein Projekt, das `pkg/data` nie importiert, enthält kein SQLite. Wenn du ein Feld umbenennst, behalte seine ID mit einem Tag bei, das wie in ``Heading string `data:"Title"` `` den alten Namen enthält. Dadurch bleiben die Spalte und ihre Werte erhalten. `go doc github.com/wailsapp/wails/v3/pkg/data` enthält die übrigen Informationen.

Als Nächstes: [Ansichten und Navigation](/experimental/fluidui/screens/).
