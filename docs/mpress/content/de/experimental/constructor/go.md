---
title: "Views mit Go verbinden"
description: "Binde eine View an Go-Properties und -Aktionen, verwende Formulare, Listen und beim Start geladene Daten, kombiniere Go und Views und löse dich von JSON."
slug: "experimental/constructor/go"
sourcePath: "experimental/constructor/go.md"
---

Views enthalten niemals Logik. Sie benennen Go-Zustände und -Aktionen, und Wails stellt die Verbindung her.

@image{light="/assets/constructor/events-light.webp" dark="/assets/constructor/events-dark.webp" alt="Die Properties der Schaltfläche „Speichern“: Beschriftung, Variante und Bindungen sowie das Click-Ereignis, das preferences.save aufruft" expand}

## Eine Property und eine Aktion hinzufügen

Füge `views/preferences.go` einen Zähler hinzu. Die Struct erhält zwei neue Felder und darunter eine neue Methode:

```go
type Preferences struct {
	Name       fluidui.Property[string]
	Updates    fluidui.Property[bool]
	Appearance fluidui.Property[string]
	Status     fluidui.Property[string]
	Count      fluidui.Property[string]
	taps       int
}

// Tap counts presses of the Tap button.
func (p *Preferences) Tap() error {
	p.taps++
	p.Count.Set(fmt.Sprintf("Tapped %d times", p.taps))
	return nil
}
```

Exportierte Felder können von einer View gebunden werden; nicht exportierte Felder gehören dir. `Get()` einer Property liest sie, und `Set()` ändert sie; die View übernimmt die Änderung. Nach dem Speichern generiert der laufende Prozess die Bindungen neu, erstellt die Anwendung neu und startet sie neu.

### Die neuen Namen in der View verwenden

Die neuen Namen sind jetzt verfügbar und werden auch von Constructor angeboten. Füge der Liste `children` der Seite in deiner View nach der Schaltfläche „Speichern“ diese beiden Knoten hinzu:

```json
{
  "id": "tap",
  "type": "button",
  "props": { "label": "Tap" },
  "events": { "click": "preferences.tap" }
},
{
  "id": "count",
  "type": "text",
  "props": { "text": "" },
  "bindings": { "text": { "source": "preferences.count", "mode": "oneWay" } }
}
```

`preferences.tap` bezeichnet die Methode `Tap` des Typs `Preferences`, und `preferences.count` bezeichnet dessen Feld `Count`. Nur die Go-Änderung erforderte eine Kompilierung. Die anschließende Änderung der View erforderte keine.

## Formulare, Listen und Daten

### Formulare

Ein Formular benötigt eine Aktion. Lege die Felder und Schaltflächen in `form` ab und verbinde dessen Ereignis `submit`:

```json
{
  "id": "note",
  "type": "form",
  "props": { "reset": true },
  "events": { "submit": "notes.save" },
  "children": [
    {
      "id": "title",
      "type": "input",
      "props": { "label": "Title", "required": true },
      "bindings": {
        "value": { "source": "notes.title", "mode": "twoWay" },
        "error": { "source": "notes.titleError", "mode": "oneWay" }
      }
    },
    { "id": "save", "type": "button", "props": { "label": "Save" } }
  ]
}
```

`submit` wird durch die Eingabetaste in einem einzeiligen Feld und durch die letzte primäre Schaltfläche des Formulars ausgelöst. Regeln wie `required`, `pattern`, `minlength` und `inputType` werden beim Verlassen eines Feldes und beim Absenden ausgeführt: Ein ungültiges Feld zeigt den Grund an, und die Aktion wird nicht ausgeführt. Setze in der Aktion die an `error` gebundene Property, um an einem Feld eine eigene Meldung anzuzeigen. `reset` leert das Formular nach erfolgreichem Absenden. Die vollständige Liste steht in `AGENTS.md` des jeweiligen Projekts.

### Listen

Eine Liste von Datensätzen ist `fluidui.List`Listen mit Datensätzen[ von ](/experimental/fluidui/notes-app/#lists-of-records), umgesetzt als View. Erstelle eine solche Liste in Constructor, in einem Projekt aus der Vorlage **Leer** oder einer beliebigen anderen Vorlage:

1. Füge aus der Bibliothek eine **Liste** hinzu, klicke mit der rechten Maustaste darauf und wähle **Zeilen binden (Datensätze)…**.
2. Gib einen Namen wie `notes` ein und drücke die Eingabetaste. `views/home.go` erhält eine Property für die Zeilen und, falls noch keine vorhanden ist, eine Struct dafür:

   ```go
   type Home struct {
   	Message fluidui.Property[string]
   	Notes   fluidui.Property[[]Note]
   }

   // Note is one record. ID identifies it, so keep it unique and unchanging: a list
   // follows its rows, and finds the chosen one, by this and never by what they say.
   type Note struct {
   	ID    string
   	Title string
   }
   ```

   Der Name der Struct wird vom Namen der Property abgeleitet. Verfügt das Projekt bereits über eine Struct, bietet das Popover außerdem für jede Struct **Neue Zeilen vom Typ** an. Die Liste wird im selben Schritt verbunden: `id` wird zu ihrem Zeilenschlüssel, und eine Row mit einem Text, der `{row.title}` anzeigt, wird zu der wiederholten Zeile. Ein einmaliges Rückgängigmachen entfernt alles einschließlich des Go-Codes, sofern du die Struct bis dahin nicht geändert hast. Die Arbeitsfläche und die Vorschau zeigen drei Beispielzeilen; die erste davon kannst du bearbeiten.
3. Klicke mit der rechten Maustaste auf die Liste, wähle **Auswahl binden (gewählter Datensatz)…** und drücke dann die Eingabetaste. Dadurch wird `Selected fluidui.Property[Note]` hinzugefügt und der Wert der gewählten Zeile darin gespeichert.
4. Füge `Note` ein Feld hinzu; es wird überall angeboten, wo es verwendet werden kann. Klicke mit der rechten Maustaste auf ein Steuerelement in der Zeile und wähle **Zeilenfeld anzeigen…** für `{row.title}`, ohne es einzutippen, oder verwende im Inspector **Zeilenfeld**. Klicke an anderer Stelle mit der rechten Maustaste auf ein Input; **Wert binden…** bietet `home.selected.title` an, womit du dieses Feld des gewählten Datensatzes bearbeitest.
5. **Beim Klicken…** für die Liste erstellt eine Aktion, der die Zeile übergeben wird: `func (h *Home)
   Opened(row Note) error`. Dasselbe gilt für eine Schaltfläche in der Zeile; so erhält eine Zeile eine Löschfunktion.

#### Einen Zeilenschlüssel auswählen

**Zeilenschlüssel** im Inspector bietet die Felder der Struct zur Auswahl an. Constructor wählt zuerst `id`, danach `uuid` oder `guid`, anschließend ein entsprechendes Feld der Struct wie `noteID`, dann ein Feld, das auf `ID` endet, und schließlich `key` oder `slug`. Ist keines davon vorhanden, wählt Constructor nichts aus und weist darauf hin; einen Titel verwendet Constructor nicht, denn dadurch würden zwei Notizen mit demselben Titel zu einer Zeile.

#### Die Liste in einer View-Datei

Dieselbe Liste in einer View-Datei:

```json
{
  "id": "notes",
  "type": "list",
  "props": { "rowKey": "id" },
  "bindings": {
    "rows": { "source": "home.notes", "mode": "oneWay" },
    "selected": { "source": "home.selected", "mode": "twoWay" }
  },
  "events": { "click": "home.opened" },
  "children": [
    {
      "id": "row",
      "type": "row",
      "children": [{ "id": "title", "type": "text", "props": { "text": "{row.title}" } }]
    }
  ]
}
```

- Das einzige untergeordnete Element ist die Zeile. Verwende `row` oder `card`, um darin mehrere Steuerelemente unterzubringen.
- `{row.title}` in einem ihrer Texte ist `Title` der Zeile, und `ID` ist `{row.id}`. Eine Zeile wird aus ihrem Wert erstellt, besitzt also diese Angaben, aber kein `bindings`. Beim Laden der View meldet die Anwendung ein Feld, das in der Struct nicht vorhanden ist. `wails3 edit check` kann die Struct nicht sehen und warnt daher nur, wenn keine Beispielzeile das Feld enthält.
- Das Erscheinungsbild einer Zeile wird auf dieselbe Weise ausgewählt: mit `"variant": "{row.tone}"` auf einem Badge oder mit `"background": "{row.colour}"` in dessen `style`. Kann die Komponente einen Wert nicht annehmen, zeigt sie ihren Standardwert an, und der Fehler wird einmal gemeldet. Binde außerhalb einer Zeile stattdessen `variant` oder `style.background` an eine String-Property.
- `rows` ist unidirektional, und `selected` benötigt `rowKey`. Ein Feld von `selected`, das ein `string`, `bool`, `float64` oder `[]string` ist, kann wie `home.selected.title` über seinen Namen gebunden werden.
- Einer Aktion, die eine Struct annimmt, wird die Zeile übergeben, entweder über `click` der Liste oder über ein Steuerelement in der Zeile. Gib an jeder anderen Stelle mit `"with": { "click": "home.selected" }` an, woher ihr Wert stammt.

#### Eine Liste mit reinem Text

Auch eine Liste, die nur Text enthält, kann eine `fluidui.Property[[]string]` sein: mit `items` für die Zeilen, `value` für ein `fluidui.Property[string]`, das die Auswahl enthält, und aktiviertem **Auswählbar**. Constructor aktiviert „Auswählbar“, wenn du `value` bindest. Die `items` in `props` sind Beispielzeilen für die Arbeitsfläche; die Anwendung zeigt stattdessen die Property an:

```json
{
  "id": "tags",
  "type": "list",
  "props": { "selectable": true, "items": ["Home", "Work"] },
  "bindings": {
    "items": { "source": "home.tags", "mode": "oneWay" },
    "value": { "source": "home.tag", "mode": "twoWay" }
  }
}
```

Eine Textzeile wird ausschließlich anhand ihres Textes identifiziert. Zwei Zeilen mit demselben Text bilden eine einzige Auswahl: `value` enthält den Text, sodass nicht ermittelt werden kann, welche Zeile gedrückt wurde, und beide werden entsprechend markiert. Verwende diese Form nicht für Elemente, die eine Person speichern oder löschen kann. Stimmen zwei Zeilen überein, warnt `wails3 edit check` bei den Beispielzeilen; stammen die Zeilen aus Go, gibt ein Entwicklungslauf eine Warnung im Terminal und in der Console aus.

Das Setzen von `value` aus Go verschiebt die Markierung ebenso wie das Setzen von `selected`; das Leeren hebt die Auswahl auf.

### Daten beim Start der Anwendung laden

Klicken Sie mit der rechten Maustaste auf die Seite und wählen Sie **Beim Laden…**. Dadurch wird dem Typ Ihrer View eine leere Methode hinzugefügt:

```go
// Load is an action home.view.json can call.
func (h *Home) Load() error {
	return nil
}
```

Tragen Sie dort ein, was geladen werden soll, zum Beispiel
`h.Notes.Set([]Note{{ID: "1", Title: "First note"}})`.

Sie wird einmal außerhalb des UI-Threads ausgeführt, wenn die View zum ersten Mal geöffnet wird. Weder ein Speichervorgang, der die View neu lädt, noch das Schließen und erneute Öffnen eines Fensters führt sie erneut aus. Du kannst dies auch in `main.go` vor `LoadView` erledigen; auf diese Weise ruft Settings `preferences.Open()` auf.

Speichere deine Daten in `os.UserConfigDir()` und nicht neben der Anwendung, die sich möglicherweise an einem Ort ohne Schreibberechtigung befindet. `views/preferences.go` in Settings tut dies.

## Go und Views kombinieren

### Go in eine View einfügen

Eine View kann Go enthalten. Füge dem Typ der View eine Methode hinzu, die ein `fluidui.Element` zurückgibt:

```go
// Stamp is Go inside the view.
func (h *Home) Stamp() fluidui.Element {
	return fluidui.Button("Drawn by Go").Do(func() error {
		h.Message.Set("Pressed in Go")
		return nil
	})
}
```

Füge aus der Bibliothek ein **Go-Element** hinzu und wähle im Inspector für **Slot** den Wert `home.stamp`. Constructor führt deinen Go-Code nicht aus. Daher zeigen die Arbeitsfläche und die Vorschau einen Platzhalter mit der Aufschrift `Go element · home.stamp`, während die laufende Anwendung die Schaltfläche zeigt. In einer View-Datei ist dies ein einzelner Knoten:

```json
{ "id": "stamp", "type": "go-element", "props": { "slot": "home.stamp" } }
```

`views.Register` verbindet die Methode für dich. Rufe für eine Funktion, die nicht zum Typ der View gehört, vor `LoadView` die Funktion `bindings.Slot("home.stamp", build)` auf.

### Eine View in Go einfügen

Auch Go kann eine View enthalten. `Element` fügt eine geladene View in einen von dir erstellten Baum ein. Dort übernimmt sie das Erscheinungsbild ihrer Umgebung, und ihre Bindungen und Aktionen funktionieren wie in einem Fenster:

```go
home := &views.Home{}
bindings := view.NewBindings()
views.Register(bindings, home)
page, err := view.LoadView(views.Files, "home.view.json", bindings)
if err != nil {
	log.Fatal(err)
}
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "Notes", Width: 760, Height: 640,
	Content: window.Content(func() fluidui.Element {
		return fluidui.FlexRow(
			fluidui.Button("From Go").Do(func() error {
				home.Message.Set("Set by the Go around it")
				return nil
			}),
			page.Element("home"),
		).Gap(12).Padding(12)
	}),
})
```

## Eine View in Go konvertieren (Eject)

Wenn eine Ansicht für ihre View zu umfangreich geworden ist, schreibe sie einmalig als Go-Code:

```sh
wails3 edit eject --view home.view.json
```

Dadurch wird `views/home_view.go` mit `func HomeView(home *Home) fluidui.Element` in Form der Konstruktoren geschrieben, die du sonst selbst eingegeben hättest. Eine Liste von Zeilen wird als `fluidui.List` mit `Key`, `Select` und `OnRow` ausgegeben. Die Datei gehört dir: Sie enthält keinen Hinweis auf generierten Code und wird von nichts wieder eingelesen. Die Konvertierung funktioniert daher nur in eine Richtung, und Eject überschreibt die Datei nicht. Zeige sie aus `main.go` an:

```go
home := &views.Home{}
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "Notes", Width: 560, Height: 620,
	Content: window.Content(func() fluidui.Element { return views.HomeView(home) }),
})
```

### Was nicht übernommen wird

Eject gibt aus, was nicht übernommen wurde; jeder dieser Fälle erscheint im Code als `TODO`. Gebundener Text ist der übliche Fall: Eine View zeigt ihren eigenen Text an, bis die Eigenschaft einen Wert hat. Go zeigt dagegen die Eigenschaft an; setze sie daher in Go. Constructor bietet dafür keine Schaltfläche. Führe den Befehl deshalb in einem Terminal aus.

Weiter: [Eine Notizen-App mit Daten aus einer Datei](/experimental/constructor/notes-app/).
