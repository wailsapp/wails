---
title: "Eine Notizen-App schreiben"
description: "Eine Notizen-App in einer einzigen Go-Datei: Eigenschaften, Aktionen und Listen, anschließend Datensätze in einer Datenbank."
slug: "experimental/fluidui/notes-app"
sourcePath: "experimental/fluidui/notes-app.md"
---

Dies ist eine vollständige Anwendung in einer einzigen Datei: eine Liste mit Notizen, ein Formular zum Bearbeiten einer Notiz und JSON-Daten auf dem Datenträger. Ersetze damit den gesamten Inhalt von `main.go` und speichere die Datei.

Eine langsamere Schritt-für-Schritt-Version baut die Anwendung Stück für Stück auf und speichert sie in einer Datenbank.
Eine Anleitung dazu finden Sie unter [Notizen in Go mit FluidUI](/tutorials/05-notes-fluidui/). Wie Sie eine
Notizen-App erstellen, ohne Go-Code zu schreiben, erfahren Sie unter [Eine Notizen-App aus einer Datendatei](/experimental/constructor/notes-app/).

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

@image{light="/assets/fluidui/notes-light.webp" dark="/assets/fluidui/notes-dark.webp" alt="Die Notizen-App mit drei Notizen: „Einkäufe“ ist in der Liste ausgewählt; Titel und Notiz sind zum Bearbeiten geöffnet, mit den Schaltflächen „Speichern“ und „Löschen“" expand}

## Funktionsweise der Notizen-App

### Ein Typ für alles

`Note` erfüllt vier Aufgaben: Es ist eine Listenzeile, der Wert des Formulars, das Argument der Speicheraktion und der Inhalt, der auf den Datenträger geschrieben wird. Es werden keine Felder von einer Struktur in eine andere kopiert.

### Fenster und Zustand

`notes` ist das Fenster. `window.Content` übernimmt es, da ein Fenster lediglich eine Funktion benötigt, die ein `Element` zurückgibt. `rows` enthält alle Notizen. `current` enthält die gerade bearbeitete Notiz, also einen Entwurf. Eine Änderung daran erreicht `rows`, wenn `save` ausgeführt wird.

### Die Liste

`fluidui.List` zeigt `rows` mit einem `Element` pro Zeile an. Nur die sichtbaren Zeilen existieren, sodass zehntausend Notizen nur so viel kosten wie ein voller Bildschirm. `Key` legt fest, wodurch eine Zeile identifiziert wird. `Select` kopiert die ausgewählte Zeile nach `current`, sodass das Drücken einer Zeile das Formular ausfüllt. Ein Wert, dessen Schlüssel zu keiner Zeile gehört, wählt nichts aus. So beginnt **Neue Notiz** eine Notiz, die noch nicht in der Liste enthalten ist; beim Löschen einer Zeile wird `current` geleert.

### IDs

Nur Elemente, die ein Test drückt, in die er Text eingibt oder aus denen er liest, haben eine ID. Die IDs sind Konstanten, sodass ein Tippfehler einen Kompilierungsfehler verursacht. Nichts anderes benötigt eine ID: Ein Fenster bezeichnet die übrigen Elemente anhand ihrer Position und die Zeilen einer Liste anhand ihrer Position innerhalb der Zeile.

### Felder und abgeleitete Werte

`fluidui.FieldOf` stellt ein Feld von `current` so bereit, dass ein Steuerelement es binden kann. Eine Eingabe in **Titel** ändert daher `Title` und lässt `Body` unverändert. `fluidui.Computed` leitet einen Wert ab und hält ihn aktuell: hier die Anzahl der Notizen sowie die Entscheidung, ob das Formular oder der Hinweis angezeigt wird.

### Das Formular und seine Aktionen

`fluidui.FormOf` ist ein Formular für `current`. `Required` genügt dafür: Drücke bei leerem Titel **Speichern**, und das Feld erklärt den Grund und erhält den Fokus. Die letzte Schaltfläche mit der Standardvariante sendet das Formular ab, ebenso wie die Eingabetaste in einem einzeiligen Feld. `save` wird mit dem Stand der Notiz zu diesem Zeitpunkt ausgeführt. Aktionen werden nacheinander, in der vorgegebenen Reihenfolge und außerhalb des UI-Threads ausgeführt. Daher können `save` und `remove` ohne Sperre aus `rows` lesen und den Wert setzen. `DoWith` und `fluidui.With` behandeln **Löschen** auf dieselbe Weise.

### Auf dem Datenträger speichern

`fluidui.Keep` ruft nach jeder Änderung außerhalb des UI-Threads `store` auf, sodass die Benutzeroberfläche nie auf den Datenträger wartet. Treffen während des Speicherns weitere Änderungen ein, wird nur der neueste Stand geschrieben. `store` schreibt eine neue Datei und benennt sie anschließend um, sodass bei einem fehlgeschlagenen Schreibvorgang nichts verloren geht. Speichere die Daten in `os.UserConfigDir()` und nicht neben der Anwendung, da diese sich an einem Ort befinden kann, an dem sie nicht schreiben darf.

### Fehler

Gibt eine Aktion oder ein `Keep` einen Fehler zurück, wird er in einer Toast-Benachrichtigung angezeigt. `store` muss daher lediglich angeben, was fehlgeschlagen ist. Das Standardverhalten kann ersetzt werden. `UI.OnActionError` empfängt jeden Fehler.

## Listen mit Datensätzen

Eine Liste mit Datensätzen besteht aus einem `fluidui.Property` eines Slices, einer Funktion zum Erstellen einer Zeile und `Key`. Ersetze `main.go` durch Folgendes und führe es aus. Es enthält zwei Notizen mit demselben Titel:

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

@image{light="/assets/fluidui/rows-light.webp" dark="/assets/fluidui/rows-dark.webp" alt="Zwei Datensätze mit demselben Titel; der zweite ist ausgewählt, und das Feld darunter zeigt seinen Inhalt sowie die geöffnete Notiz" expand}

### Warum Zeilen Schlüssel benötigen

Drücke die zweite Zeile, und **Mehl und Butter** erscheint, da `Key` festlegt, dass eine Zeile unabhängig von ihrem angezeigten Inhalt durch ihr `ID` bestimmt wird. Dadurch lässt sich die ausgewählte Zeile sicher speichern oder löschen. Schlüssel müssen eindeutig und nicht leer sein und dürfen sich beim Bearbeiten eines Datensatzes nicht ändern. Verwende daher eine ID und niemals einen Titel. `Select` benötigt `Key` und verweigert ohne diesen Wert den Start.

### Zeilen auswählen und öffnen

`Select` legt eine Kopie der gesamten Zeile in `current` ab; diese Kopie bearbeitet das Formular. `OnRow` wird in der Aktionswarteschlange mit der ausgewählten Zeile ausgeführt und darf daher langsam sein. Es erhält die Zeile in dem Zustand, den sie zum Zeitpunkt der Auswahl hatte.

### Listenhöhe

Eine Liste füllt ihr übergeordnetes Element aus, sofern du ihr keine Höhe vorgibst. Innerhalb eines scrollbaren Elements ist keine auszufüllende Höhe vorhanden. Daher ist die Liste so hoch wie ihre Zeilen, höchstens jedoch so hoch wie das Fenster, und scrollt den Rest selbst.

## Zum Anfang zurückscrollen

Ein Scrollbereich behält seine Position bei, wenn sich sein Inhalt ändert. Eine Seite, die ein anderes Element anzeigt, beginnt daher an der Stelle, an der das vorherige Element verlassen wurde. Rufe bei der Navigation durch den Benutzer `UI.ScrollTo` auf und verwende `0, 0` für den Anfang. `ui` ist das `*fluidui.UI` des Fensters, also das Feld `UI` seines `window.View`:

```go
const pageArea = "page" // the ID given to the page's fluidui.ScrollArea

nav := fluidui.NewNav("notes") // the name of the page to start on, not an ID
nav.Watch(func(string) {
	ui.Post(func() { _ = ui.ScrollTo(pageArea, 0, 0) })
})
```

`ScrollToSmooth` übernimmt dieselben Argumente, bewegt sich jedoch mit einer Übergangsanimation zur angegebenen Position. Beide begrenzen die Position auf den Inhalt und geben bei einer ID, die keinen Scrollbereich bezeichnet, einen Fehler zurück.

## In einer Datenbank speichern

### Die Tabelle definieren

`pkg/data` speichert Structs mit reinem Go in SQLite und fügt einem Build daher keine C-Bibliothek hinzu. Das Struct ist das Schema, und SQL ist nicht erforderlich. Formular, Zeile und Datensatz sind somit ein und derselbe Wert:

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
notes, err := data.Open[Note](db) // makes the table, or adds what is new
if err != nil {
	log.Fatal(err)
}
all, err := notes.Rows(data.OrderBy("Title")) // a live list, loaded before the window opens
if err != nil {
	log.Fatal(err)
}
```

### An die Benutzeroberfläche binden

`all` lässt sich wie jedes `Ref` binden. `notes.Put` und `notes.Delete` sind ohne Zwischenschicht genau die Funktionen, die ein Formular und eine Aktion übernehmen:

```go
fluidui.List(all, row).ID(noteList).Key(noteID).Select(current)
fluidui.FormOf(current, notes.Put, fields...).ID(noteForm)
fluidui.Button("Delete").ID(deleteButton).DoWith(fluidui.With(current, notes.Delete))
fluidui.Button("New note").ID(newButton).OnClick(func() { current.Set(Note{ID: data.NewID()}) })
```

Ein Schreibvorgang wird wie jede Aktion außerhalb des UI-Threads ausgeführt. Wenn die Aktion endet, hat die Liste die Änderung bereits übernommen. Ein Fehlschlag wird als Fehler der Aktion zurückgegeben. Weise einem Entwurf beim Erstellen seine ID zu, damit zweimaliges Speichern denselben Datensatz aktualisiert.

### Abhängigkeiten und Umbenennungen

Führe nach dem ersten Import `go mod tidy` aus. Dadurch wird der Treiber zu `go.mod` hinzugefügt. Ein Projekt, das `pkg/data` nie importiert, enthält kein SQLite. Behalte beim Umbenennen eines Feldes dessen ID mit einem Tag bei, das wie in ``Heading string `data:"Title"` `` den alten Namen enthält. So bleiben die Spalte und ihre Werte erhalten. `go doc github.com/wailsapp/wails/v3/pkg/data` enthält die übrigen Informationen.

Als Nächstes: [Fenster](/experimental/fluidui/windows/).
