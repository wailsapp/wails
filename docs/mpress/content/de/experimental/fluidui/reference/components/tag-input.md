---
title: "Tag-Eingabe"
description: "Eine Tag-Eingabe enthält eine Liste kurzer Tags. Mit der Eingabetaste oder einem Komma wird ein Tag hinzugefügt, mit der Rücktaste oder der Entfernen-Schaltfläche wird eines gelöscht, und eine Validierungsfunktion kann ein Tag mit einer Meldung ablehnen."
slug: "experimental/fluidui/reference/components/tag-input"
sourcePath: "experimental/fluidui/reference/components/tag-input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/tag-input-dark.webp?theme=dark" alt="Ein Feld „Themen“ mit einer Beschreibung unter seiner Beschriftung und den drei Tags „go“, „gpu“ und „desktop“, jeweils mit einer Entfernen-Schaltfläche, gefolgt von einem leeren Feld zum Hinzufügen eines weiteren Tags" width="588" height="106">
<img src="/assets/fluidui/reference/tag-input-light.webp?theme=light" alt="Ein Feld „Themen“ mit einer Beschreibung unter seiner Beschriftung und den drei Tags „go“, „gpu“ und „desktop“, jeweils mit einer Entfernen-Schaltfläche, gefolgt von einem leeren Feld zum Hinzufügen eines weiteren Tags" width="588" height="106">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall verwenden können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func tagInputExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(380)},
		fluidui.NewTagInput(fluidui.TagInputOptions{
			Label:       "Topics",
			Description: "Press Enter or comma to add a tag.",
			Placeholder: "Add a topic",
			Tags:        []string{"go", "gpu", "desktop"},
			MaxTags:     6,
			Validate: func(tag string) error {
				if len(tag) < 2 {
					return fmt.Errorf("tags need at least two characters")
				}
				return nil
			},
		}))
}
```

## API

### NewTagInput

```go
func NewTagInput(options TagInputOptions) Element
```

NewTagInput bearbeitet eine Liste kurzer Werte, die als Chips dargestellt werden. Options.ID wird durch id ersetzt. Verwenden Sie Into, um auf das zugehörige \*TagInput zuzugreifen.

### TagInputOptions

```go
type TagInputOptions struct {
	ID, Parent      string
	Tags            []string
	Separators      []rune
	Placeholder     string
	Label           string
	Description     string
	MaxTags         int
	AllowDuplicates bool
	Disabled        bool
	Invalid         bool
	Validate        func(string) error
	OnChange        func(TagInputState)
	Flex            *FlexStyle
}
```

TagInputOptions konfiguriert ein tokenisiertes Texteingabefeld. Tags sind Werte und keine untergeordneten Widgets; daher legt die Anwendung ihre Bedeutung fest. Die Eingabetaste und jedes konfigurierte Trennzeichen übernehmen den Entwurf; beim Verlassen des Feldes wird er ebenfalls übernommen.

Separators verwendet bei nil standardmäßig ein Komma. Ein nicht-nil-Slice ohne Elemente bewirkt, dass nur die Eingabetaste den Entwurf übernimmt. Validate wird nach dem Kürzen von Leerraum sowie nach den Prüfungen auf Duplikate und MaxTags ausgeführt. Beim Duplikatvergleich wird die Groß-/Kleinschreibung ignoriert, sofern AllowDuplicates nicht gesetzt ist. Alle Methoden und Callbacks müssen in der Goroutine für UI-Aktualisierungen ausgeführt werden.

### TagInput

```go
type TagInput struct {
	// contains filtered or unexported fields
}
```

TagInput ist ein beibehaltenes Tag-Feld. Die Schaltflächen seiner Chips entfernen Tags bei Aktivierung per Zeiger oder Tastatur; im Entwurfseingabefeld bleibt die gewöhnliche Textbearbeitung erhalten.

#### Methoden

```go
func (t *TagInput) AddTag(value string) error
```

AddTag validiert einen Tag und hängt ihn an. Ungültige Werte bleiben in Errors erhalten und werden über OnChange gemeldet; sie ersetzen niemals die aktuellen Tags.

```go
func (t *TagInput) Error() error
```

Error gibt den letzten Validierungsfehler oder nil zurück.

```go
func (t *TagInput) Errors() []TagInputError
```

Errors gibt eine Kopie der aktuellen Validierungsfehler zurück.

```go
func (t *TagInput) RemoveTag(value string) bool
```

RemoveTag entfernt den ersten exakt übereinstimmenden Tag und meldet, ob er vorhanden war.

```go
func (t *TagInput) Root() *Widget
```

Root gibt das beibehaltene Root-Widget zurück.

```go
func (t *TagInput) SetTags(tags []string) error
```

SetTags ersetzt nach der Validierung die akzeptierten Tags. Die Methode löst OnChange nur aus, wenn sich das Slice tatsächlich ändert.

```go
func (t *TagInput) Tags() []string
```

Tags gibt eine Kopie der akzeptierten Tags in Anzeigereihenfolge zurück.

### UI.AddTagInput

```go
func (ui *UI) AddTagInput(options TagInputOptions) (*TagInput, error)
```

AddTagInput bindet eine Tag-Eingabe ein und gibt ihren Controller zurück. Parent und Flex platzieren das Root-Widget; das Feld selbst wächst, wenn die Chips in zusätzliche Zeilen umbrechen.

Um diese API in einem Terminal nachzulesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTagInput` mit einem beliebigen der oben genannten Namen aus.
