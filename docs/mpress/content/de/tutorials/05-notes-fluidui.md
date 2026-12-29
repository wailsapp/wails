---
title: "Notizen in Go mit FluidUI"
description: "Eine Notizenanwendung von Hand in einer einzigen Go-Datei schreiben, von der GPU gezeichnet und in SQLite gespeichert, ganz ohne Web-Frontend"
slug: "tutorials/05-notes-fluidui"
sourcePath: "tutorials/05-notes-fluidui.md"
---

In diesem Tutorial schreiben Sie eine Notizenanwendung in einer einzigen Go-Datei. Es gibt weder HTML noch JavaScript oder eine Webview: Die GPU zeichnet jedes Widget, und Ihr Go-Code bildet die gesamte Benutzeroberfläche.

![Die fertige Notizenanwendung](/assets/tutorials/notes-fluidui/finished.png)

@note{type="caution" title="Experimentell"}
FluidUI ist ein optionales Experiment. [Aktivieren Sie es](/experimental/fluidui/#turn-it-on), bevor Sie diesem Tutorial folgen.

@end

@note{type="tip"}
Eine ähnliche Anwendung, die in einem einzigen Schritt erstellt wird und ihre Daten in einer JSON-Datei speichert, findest du unter [Listen, Formulare und Daten](/experimental/fluidui/notes-app/). Wie du eine Anwendung ohne Go-Code erstellst, erfährst du unter [Eine Notizen-App aus einer Datendatei](/experimental/constructor/notes-app/).

@end

## Was Sie entwickeln werden

- Eine Notizenliste auf der linken Seite und ein Formular zum Bearbeiten einer Notiz auf der rechten Seite
- Neu, Speichern und Löschen
- Speicherung in SQLite, ganz ohne SQL
- Eine paketierte Anwendung, die Sie weitergeben können
- Dieselbe Anwendung unter iOS und Android

## Was Sie lernen werden

- Warum eine einzige Struktur für die Zeile, das Formular und den gespeicherten Datensatz ausreicht
- Wie Properties den Zustand mit Widgets verbinden
- Wie Actions langsame Arbeit von der Benutzeroberfläche fernhalten
- Wie eine Wails-Anwendung aufgebaut ist: `application.New`, Fenster aus `app.Window` und `app.Run`
- Wie sich ein Layout sowohl an ein Fenster als auch an ein Smartphone anpasst
- Wie Sie Ihre Anwendung über das Terminal betrachten, so wie es ein Agent tut

## FluidUI installieren

Sie benötigen [Go 1.26](https://go.dev/dl/) oder neuer sowie Git und anschließend die für Ihr System erforderlichen Komponenten. Installieren Sie `wails3`. Im nächsten Schritt aktivieren Sie FluidUI für das Projekt, indem Sie es aus einer FluidUI-Vorlage erstellen, wie unter [Aktivieren](/experimental/fluidui/#turn-it-on) beschrieben:

@tabs{sync-key="platform"}
[macOS]
Sie benötigen außerdem die Xcode Command Line Tools aus `xcode-select --install`.

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

[Windows]
In PowerShell:

```powershell
$env:Path = "$(go env GOPATH)\bin;$env:Path"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

[Linux]
Sie benötigen außerdem einen C-Compiler sowie die Entwicklungspakete für GTK 4 und WebKitGTK 6.0. Unter Ubuntu oder Debian: `sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev`.

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

@end

Wenn `wails3` etwas Unerwartetes ausgibt, steht möglicherweise ein älteres `wails3` in Ihrem `PATH` vor dem neuen. `which -a wails3` (in PowerShell `where.exe wails3`) zeigt alle Kopien in der Reihenfolge an, in der sie ausprobiert werden.

@note{type="tip" title="In einer virtuellen Maschine ohne GPU"}
Führe unter Windows oder Linux in jedem verwendeten Terminal `export WAILS_FLUIDUI_SOFTWARE=1` aus. Andernfalls wird die Anwendung beendet und gibt den Grund dafür an. In PowerShell lautet der Befehl `$env:WAILS_FLUIDUI_SOFTWARE = "1"`.

@end

## Anwendung entwickeln

@steps
### Projekt erstellen

Fordern Sie die Go-Vorlage anhand ihres Namens an. Ohne `-t` erstellt `wails3 init` ein Web-Frontend.

```bash
wails3 init -n notes -t fluid-starter
cd notes
wails3 dev
```

Beim ersten Mal werden der Renderer vorbereitet und das Toolkit kompiliert. Das dauert ein bis zwei Minuten. Danach öffnet sich ein Fenster und fragt nach Ihrem Namen. Geben Sie einen Namen ein und drücken Sie **Begrüßen**.

![Die Startanwendung](/assets/tutorials/notes-fluidui/hello.png)

Lassen Sie `wails3 dev` weiterlaufen. Jedes Mal, wenn Sie eine `.go`-Datei speichern, wird die Anwendung neu gebaut und gestartet. Wenn Ihr Code nicht kompiliert, erscheint der Fehler im Terminal und die Anwendung bleibt geöffnet, bis Sie ihn beheben.

Öffnen Sie `main.go`. Diese eine Datei ist die gesamte Anwendung.

### Eine Notizenliste anzeigen

Ersetzen Sie den gesamten Inhalt von `main.go` durch Folgendes und speichern Sie die Datei:

<!-- compile: list -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.List(rows, noteRow).Key(noteID).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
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

![Drei Notizen in einer Liste](/assets/tutorials/notes-fluidui/list.png)

Beginne bei `main`, denn dieser Teil ist in jeder Wails-Anwendung gleich. `application.New` erstellt die Anwendung. Ihr gehört alles, was nicht zum Inhalt eines Fensters gehört: Name, Menüs, Dialoge, Dienste und Ereignisse. `app.Window` stellt Fenster bereit, und `NewFluidUIWindow` fordert eines mit Titel und Größe an. `app.Run` startet die Anwendung und läuft, bis sie beendet wird; unter macOS kehrt der Aufruf nicht zurück. Unter macOS läuft eine Anwendung nach dem Schließen ihres letzten Fensters weiter, sofern sie nicht ausdrücklich ein anderes Verhalten anfordert; genau das bewirkt die Zeile `Mac`. Unter Windows und Linux wird die Anwendung selbstständig beendet.

`window.Content` bestimmt, was das Fenster anzeigt. Es erhält Ihre Funktion, die vor dem ersten Frame ausgeführt wird und den gesamten Fensterinhalt zurückgibt.

Ein `fluidui.Property` ist Zustand und kann sicher aus jeder Goroutine verwendet werden. Jedes Widget ist ein `Element`: zuerst ein Konstruktor, danach verkettete Modifikatoren. Das Layout verwendet Flexbox. Daher ordnet `FlexRow` seine untergeordneten Elemente nebeneinander an, und `Grow(1)` weist der Liste die verbleibende Höhe zu.

`fluidui.List` zeichnet für jede Notiz ein `Element`. Nur die sichtbaren Zeilen existieren, sodass zehntausend Notizen nicht mehr kosten als eine Bildschirmfüllung. `Key` legt fest, wodurch eine Zeile identifiziert wird. Deshalb können zwei Notizen denselben Titel „Einkaufen“ haben und dennoch zwei getrennte Notizen bleiben.

### Eine Notiz in einem Formular bearbeiten

Ersetzen Sie `main.go` erneut. Dadurch werden `current`, also die gerade bearbeitete Notiz, und ein zugehöriges Formular hinzugefügt:

<!-- compile: form -->
```go
package main

import (
	"log"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })

	save := func(n Note) error {
		all := slices.Clone(rows.Get())
		i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID })
		if i < 0 {
			all = append(all, n)
		} else {
			all[i] = n
		}
		rows.Set(all)
		return nil
	}

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(fluidui.Button("Save")),
		).Grow(1).Padding(24),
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

Drücken Sie auf die zweite Zeile „Einkaufen“. Das Formular zeigt „Brot“ an. Ändern Sie den Text und drücken Sie **Speichern**; die Zeile wird entsprechend aktualisiert. Leeren Sie den Titel und drücken Sie **Speichern**; das Feld zeigt an, warum dies nicht möglich ist.

![Eine im Formular geöffnete Notiz](/assets/tutorials/notes-fluidui/form.png)

`Select` kopiert die ausgewählte Zeile nach `current`. `current` ist ein Entwurf: Ihre Eingaben ändern ihn, während die Liste unverändert bleibt, bis `save` ausgeführt wird.

`fluidui.FieldOf` stellt ein Feld einer Struktur so bereit, dass ein Steuerelement es binden kann. Dadurch ändert eine Eingabe in **Titel** den Wert von `Title`, während `Body` unverändert bleibt. `BindValue` verbindet das Steuerelement in beide Richtungen.

`fluidui.FormOf` ist ein Formular für `current`. `Required` genügt für die gesamte Validierung. Die letzte Standardschaltfläche des Formulars sendet es ab, ebenso wie die Eingabetaste in einem einzeiligen Feld. `save` erhält die Notiz in dem Zustand, den sie zu diesem Zeitpunkt hatte.

### Neue Notizen hinzufügen und löschen

Ersetzen Sie `main.go` noch einmal:

<!-- compile: actions -->
```go
package main

import (
	"log"
	"slices"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	save := func(n Note) error {
		all := slices.Clone(rows.Get())
		i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID })
		if i < 0 {
			all = append(all, n)
		} else {
			all[i] = n
		}
		rows.Set(all)
		return nil
	}
	remove := func(n Note) error {
		rows.Set(slices.DeleteFunc(slices.Clone(rows.Get()), func(o Note) bool { return o.ID == n.ID }))
		return nil
	}

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: strconv.FormatInt(time.Now().UnixNano(), 36)})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, remove)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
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

Drücken Sie **Neue Notiz**, füllen Sie sie aus und speichern Sie sie. Wählen Sie sie anschließend aus und drücken Sie **Löschen**.

![Die Anwendung ohne Auswahl](/assets/tutorials/notes-fluidui/actions.png)

`fluidui.Computed` leitet einen Wert ab und hält ihn aktuell. Hier entscheidet er, ob Sie das Formular oder den Hinweis sehen. Eine neue Notiz erhält sofort ihre ID, befindet sich aber noch nicht in der Liste, da ein Wert, dessen Schlüssel zu keiner Zeile gehört, nichts auswählt. Wenn Sie die ausgewählte Zeile löschen, wird `current` geleert und der Hinweis erscheint wieder.

Actions werden nacheinander, in der vorgegebenen Reihenfolge und außerhalb des UI-Threads ausgeführt. Deshalb können `save` und `remove` den Wert von `rows` ohne Sperre lesen und setzen und beliebig lange dauern. `DoWith` und `fluidui.With` übergeben **Löschen** die Notiz in dem Zustand, den sie beim Drücken der Schaltfläche hatte.

Wenn eine Action einen Fehler zurückgibt, zeigt die Anwendung ihn in einer Toast-Benachrichtigung an.

### Notizen in einer Datenbank speichern

Wenn Sie die Anwendung schließen, gehen Ihre Notizen verloren. Beheben Sie dies, indem Sie `main.go` durch Folgendes ersetzen:

<!-- compile: data -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	db, err := data.OpenApp("notes")
	if err != nil {
		log.Fatal(err)
	}
	store, err := data.Open[Note](db)
	if err != nil {
		log.Fatal(err)
	}
	rows, err := store.Rows(data.OrderBy("Title"))
	if err != nil {
		log.Fatal(err)
	}

	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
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

`pkg/data` ist ein neuer Import, daher benötigt `go.mod` dessen Treiber. Führen Sie dazu einmal im selben Ordner in einem zweiten Terminal Folgendes aus:

```bash
go mod tidy
```

`wails3 dev` erkennt die Änderung an `go.mod` und baut die Anwendung neu. In einem Projekt, das mit einem älteren `wails3` erstellt wurde, werden nur Go-Dateien überwacht. Speichern Sie daher `main.go` erneut. Die Anwendung startet mit einer leeren Liste. Fügen Sie eine Notiz hinzu, schließen Sie das Fenster und führen Sie die Anwendung erneut aus; die Notiz ist weiterhin vorhanden.

Vergleiche dies mit dem letzten Schritt. `save` und `remove` sind verschwunden, ebenso die Beispieldaten. Die Struktur ist das Schema: `data.Open` erstellt die Tabelle oder ergänzt neue Elemente – ganz ohne SQL. `store.Rows` ist eine Live-Liste, die wie jede andere Eigenschaft gebunden wird, sodass die Liste jeden Schreibvorgang nachvollzieht. `store.Put` und `store.Delete` haben die Form, die `FormOf` und `With` erwarten, und lassen sich daher direkt einsetzen.

`data.OpenApp("notes")` speichert eine `data.db` in deinem Benutzerkonfigurationsordner und nicht neben der Anwendung, die sich möglicherweise an einem Ort ohne Schreibzugriff befindet. Es handelt sich um SQLite in reinem Go, sodass dem Build keine C-Bibliothek hinzugefügt wird. Ein Projekt, das `pkg/data` nie importiert, enthält es auch nicht.

### Darstellung ändern

Es gibt einen einzigen Satz von Widgets. Ein Skin ändert nur ihr Aussehen und ihre Bewegungen, niemals ihr Verhalten. Die Darstellung gehört zum Inhalt, nicht zum Fenster, und ist daher eine Option von `window.Content`. Füge `"github.com/wailsapp/wails/v3/pkg/fluidui/skins"` zu deinen Importen hinzu und ersetze `main` durch Folgendes:

<!-- compile: theme -->
```go
func main() {
	brand, err := skins.ParseTheme("brand", []byte(`{
		"extends": "australis",
		"tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
		"dark": { "primary": "#a78bfa" }
	}`))
	if err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes, window.Theme(brand)),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Alle Steuerelemente übernehmen die Änderung, da ein Theme dieselben Widgets verändert, statt sie zu ersetzen. Bei einem falsch geschriebenen Token werden die verfügbaren Namen ausgegeben. Das Fenster folgt der hellen oder dunklen Darstellung deines Systems.

### Ein zweites Fenster öffnen

Ein zweites Fenster erfordert einen zweiten Aufruf. Dieses zeigt anhand derselben Live-Liste die Anzahl der Notizen an und wird daher nach jedem Speichern aktualisiert. Die Datenbank wird nach `main` verschoben, damit beide Fenster sie gemeinsam verwenden können, und `OnShutdown` schließt sie. Unter macOS kehrt `app.Run` beim Beenden der Anwendung nicht zurück, sodass ein `defer` in `main` möglicherweise nie ausgeführt wird. Laufende Speichervorgänge sind abgeschlossen, wenn `OnShutdown` ausgeführt wird. Ersetze `main.go` durch Folgendes:

<!-- compile: windows -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes(store *data.Store[Note], rows fluidui.Ref[[]Note]) fluidui.Element {
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
	)
}

func stats(rows fluidui.Ref[[]Note]) fluidui.Element {
	count := fluidui.Computed(rows, func(all []Note) string {
		if len(all) == 1 {
			return "1 note"
		}
		return fmt.Sprint(len(all), " notes")
	})
	return fluidui.Text("").BindText(count).FontSize(24).Weight(600).Padding(24)
}

func main() {
	db, err := data.OpenApp("notes")
	if err != nil {
		log.Fatal(err)
	}
	store, err := data.Open[Note](db)
	if err != nil {
		log.Fatal(err)
	}
	rows, err := store.Rows(data.OrderBy("Title"))
	if err != nil {
		log.Fatal(err)
	}

	app := application.New(application.Options{
		Name:       "Notes",
		Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		OnShutdown: func() { db.Close() },
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(func() fluidui.Element { return notes(store, rows) }),
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Name: "stats", Title: "Stats", Width: 260, Height: 120,
		Content: window.Content(func() fluidui.Element { return stats(rows) }),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Beide Fenster öffnen sich in der Bildschirmmitte, wobei das zuletzt erstellte oben liegt. Verschiebe daher Stats zur Seite. Speichere eine Notiz in einem Fenster; die Anzahl im anderen ändert sich. Jedes Fenster hat eigene Widgets, doch ein in beiden gebundener Wert bleibt ein und derselbe Wert.

`NewFluidUIWindow` funktioniert jederzeit, sodass auch das `Do` einer Schaltfläche ein Fenster öffnen kann. Statt `Width` und `Height` zu verwenden, kann ein kleines Fenster wie dieses `SizeToContent: true` setzen; es öffnet sich dann in der Größe seines Inhalts. Ein vorgegebenes `Width` bleibt unverändert und die Höhe wird berechnet. Dadurch wird Text aus `fluidui.Text` oder `fluidui.NewTypography` an dieser Breite umgebrochen, sofern `.Truncate()` ihn nicht auf eine Zeile beschränkt. Der Rückgabewert ist ein Wails-Fenster, daher stehen `SetTitle`, `Close` und die übrige Fenster-API zur Verfügung; `app.Window.GetByName("stats")` findet es. Die Optionen tragen dieselben Namen wie bei einem Webfenster, etwa `MinWidth`, `X`, `Frameless` und `Mac`. Mit `app.Window.NewWithOptions` kann sich außerdem ein Webfenster neben diesen Fenstern in derselben Anwendung befinden.

Dies ist eine normale Wails-Anwendung, daher steht auch der übrige Funktionsumfang von Wails zur Verfügung. Ein Menü wird in `app.Menu.Set` eingefügt; bei einem Fenster, das es unter Windows und Linux anzeigt, wird `UseApplicationMenu: true` verwendet. Ein Dienst wird in `application.Options` eingefügt und Ereignisse laufen über `app.Event` – genau wie in den übrigen Tutorials.

### Über das Terminal untersuchen

Beende `wails3 dev` mit Strg+C. So prüft ein Agent seine Arbeit – und du kannst es ebenfalls tun:

```bash
wails3 shot --out notes.png
wails3 shot --dark --width 800 --height 600 --out dark.png
```

`wails3 shot` baut das Projekt, führt es aus, zeichnet sein erstes Fenster in einem Fenster außerhalb des sichtbaren Bildschirmbereichs und beendet sich. Ein Build-Fehler wird als Text zurückgegeben. `go doc` ist die Referenz und beschreibt jedes Widget:

```bash
go doc github.com/wailsapp/wails/v3/pkg/fluidui
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element
go doc github.com/wailsapp/wails/v3/pkg/data Store
```

Die `AGENTS.md` des Projekts vermittelt einem Agenten dieselben Informationen. Du kannst ihn daher um eine Änderung bitten, beispielsweise „Füge unter der Notiz eine Wortanzahl hinzu“. Damit er auch die laufende Anwendung steuern kann, starte sie mit einer Adresse:

@tabs{sync-key="platform"}
[macOS]
```bash
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

[Windows]
In PowerShell:

```powershell
$env:WAILS_FLUIDUI_MCP = "127.0.0.1:8765"; wails3 dev
```

[Linux]
```bash
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

Dadurch wird [MCP](https://modelcontextprotocol.io) unter `http://127.0.0.1:8765/mcp` bereitgestellt, mit Werkzeugen zum Auflisten aller Widgets, Klicken, Tippen, Aufnehmen eines Screenshots und Auslesen der Ergebnisse. Der Dienst ist deaktiviert, solange du keine Adresse festlegst; eine gebaute Anwendung kann ihn überhaupt nicht bereitstellen.

### Auf einem Smartphone ausführen

Dieselbe Datei läuft unter iOS und Android. Auf einem Smartphone sind zwei Dinge anders: Der Bildschirm ist schmal, und es zeigt nur das erste Fenster einer Anwendung an. Daher wird Stats nicht angezeigt.

Die Liste ist 280 Pixel breit, und das Formular nimmt den restlichen Platz ein. Dadurch bleibt dem Formular auf einem Smartphone fast kein Platz. Lass die Zeile stattdessen umbrechen. `Basis` gibt die gewünschte Breite eines Elements an, `Grow` seinen Anteil am verbleibenden Platz, und `Wrap` verschiebt ein Element, das nicht mehr passt, in eine eigene Zeile. In einem breiten Fenster stehen Liste und Formular weiterhin nebeneinander; auf einem Smartphone befindet sich die Liste über dem Formular. Ersetze die Funktion `notes` durch diese:

<!-- compile: phone -->
```go
func notes(store *data.Store[Note], rows fluidui.Ref[[]Note]) fluidui.Element {
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Basis(fluidui.Px(280)).Grow(1).Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Basis(fluidui.Px(320)).Grow(2).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Basis(fluidui.Px(320)).Grow(2).Padding(24),
	).Wrap()
}
```

Vier Dinge haben sich geändert: `.Width(fluidui.Px(280)).NoShrink()` für die Liste ist jetzt `.Basis(fluidui.Px(280)).Grow(1)`, der Text und das Formular verwenden `.Basis(fluidui.Px(320)).Grow(2)` anstelle von `.Grow(1)`, und die Zeile endet mit `.Wrap()`. Führe `wails3 dev` aus und mache das Fenster schmal. Das Formular wird dann unter die Liste verschoben.

Um die Anwendung auf einem Smartphone zu installieren, richte die unter [Smartphones und Tablets](/experimental/fluidui/mobile/#what-you-need) aufgeführten Komponenten ein: Xcode auf einem Mac für ein iPhone sowie das Android SDK mit dem zugehörigen NDK für Android. Führe anschließend im Projekt Folgendes aus:

```bash
# The iOS Simulator
wails3 run --target ios/arm64
# The Android Emulator on a Mac with Apple silicon, or an Android phone (not yet tried)
wails3 run --target android/arm64
# The Android Emulator on a Linux or Windows PC, or an Intel Mac
wails3 run --target android/amd64
```

Jeder dieser Befehle erstellt die Anwendung, installiert sie und startet sie. Die Notizen werden auf dem Smartphone im anwendungseigenen Speicher abgelegt.

Der Android-Emulator auf einem PC führt x86_64-Android aus. Dieses beendet eine Anwendung, die einige der älteren, von x86_64 beibehaltenen Systemaufrufe verwendet; das von `data` verwendete SQLite führt solche Aufrufe aus. Bis dies im Upstream behoben ist, verweise das Projekt auf eine gepatchte Kopie, bevor du `android/amd64` ausführst:

```bash
go mod edit -replace modernc.org/libc=github.com/wailsapp/libc@v1.67.6-wails.1
go mod tidy
```

Ein Smartphone und der Emulator auf einem Mac mit Apple-Chip führen arm64-Android aus und benötigen nichts davon.

@video{src="/assets/videos/notes-phones-av1.mp4, /assets/videos/notes-phones-h264.mp4" poster="/assets/videos/notes-phones-poster.webp" title="Die Notizanwendung im iOS Simulator und Android Emulator: Zwei Notizen werden hinzugefügt und geöffnet, anschließend wird eine davon gelöscht" width="1248" height="1320"}

@image{light="/assets/tutorials/notes-fluidui/phones-light.webp" dark="/assets/tutorials/notes-fluidui/phones-dark.webp" alt="Die Notizenanwendung im iOS-Simulator und Android-Emulator mit zwei Notizen in der Liste über dem Formular, das die erste davon anzeigt"}

Tippe auf einem iPhone auf einen leeren Bereich des Bildschirms, um die Tastatur auszublenden. Die Android-Tastatur hat dafür eine Taste. `wails3 shot` und die MCP-Adresse sind für den Desktop vorgesehen; ein Smartphone-Build hat beides nicht.

### Anwendung bauen und weitergeben

```bash
wails3 build
wails3 package
```

`wails3 build` legt die Anwendung in `bin/` ab; weitere Dateien sind nicht erforderlich. `wails3 package` fügt die weiterzugebenden Artefakte hinzu: unter macOS ein `.dmg`, unter Windows ein Installationsprogramm, das keine weitere installierte Software benötigt, und unter Linux Pakete für `.deb`, `.rpm`, Arch und AppImage. Alle befinden sich in `bin/`. Der Befehl erstellt die unter `formats` von `wails.yaml` aufgeführten Artefakte und überspringt alle, die auf diesem Computer nicht erstellt werden können, unter Angabe des Grundes.

Öffne die paketierte Anwendung über deinen Dateimanager, füge eine Notiz hinzu, schließe die Anwendung und öffne sie erneut.

@end

## Wenn etwas schiefgeht

| Was du siehst | Was es bedeutet |
| --- | --- |
| `invalid remote git URL` aus `wails3 init` | Dein `wails3` kennt `fluid-starter` nicht und ist daher eine ältere Version. Prüfe `wails3 version` |
| `wails3` gibt seine Hilfe aus und führt nichts aus | Dieselbe ältere Version, die den Befehl nicht kennt |
| `no required module provides package` oder `missing go.sum entry` für `pkg/data` | Führe im Projekt `go mod tidy` aus. Die von Go vorgeschlagene `go get`-Zeile ist hier nicht die richtige Lösung |
| Die Anwendung wird im Android-Emulator geöffnet und sofort wieder geschlossen. Im Protokoll steht `hardware GPU required` | Der Emulator rendert per Software. Starten Sie ihn mit der GPU Ihres Computers: `emulator -avd <name> -gpu host` |
| `requires an Android NDK` aus `wails3 run` | Installiere das NDK wie unter [Smartphones und Tablets](/experimental/fluidui/mobile/#android-tools) beschrieben und setze `ANDROID_HOME` |
| Die Anwendung verweigert den Start und erwähnt das Rendering | Dieser Computer verfügt über keine GPU, die das Toolkit verwenden kann. Setze unter Windows oder Linux `WAILS_FLUIDUI_SOFTWARE=1`, um die Anwendung einmal auszuführen; macOS benötigt eine GPU |

## Nächste Schritte

- [Funktionsweise von FluidUI](/experimental/fluidui/how-it-works/) erläutert die in diesem Tutorial verwendeten Konzepte; die nachfolgenden Leitfäden vertiefen die einzelnen Themen.
- Führe `wails3 docs` aus, um die Dokumentationswebsite im Browser zu öffnen
- Der [Windows-Leitfaden](/experimental/fluidui/windows/) behandelt Menüs, Dialogfelder und den Infobereich. Diese funktionieren wie in jeder anderen Wails-Anwendung
- Constructor, der visuelle Editor, erstellt dieselben Widgets per Drag-and-drop: Führe `wails3 constructor` aus
- [Teile uns deine Erkenntnisse mit](https://github.com/wailsapp/wails/discussions/categories/experiments), auch an allen Stellen, an denen du in diesem Tutorial raten musstest
