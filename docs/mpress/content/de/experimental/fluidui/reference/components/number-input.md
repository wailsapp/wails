---
title: "Zahleneingabe"
description: "Eine Zahleneingabe bearbeitet eine Zahl über die Tastatur, die Pfeiltasten oder durch Ziehen an ihrer Beschriftung. Sie kann eine Einheit, Schlüsselwörter wie auto, eine Schrittweite und Grenzwerte enthalten."
slug: "experimental/fluidui/reference/components/number-input"
sourcePath: "experimental/fluidui/reference/components/number-input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/number-input-dark.webp?theme=dark" alt="Zwei Zahleneingaben: Die erste zeigt 240 mit einer Dropdown-Liste für die Einheit px, die zweite 0.3 mit dem Suffix s; darunter steht die Zeile Breite: 240px" width="392" height="214">
<img src="/assets/fluidui/reference/number-input-light.webp?theme=light" alt="Zwei Zahleneingaben: Die erste zeigt 240 mit einer Dropdown-Liste für die Einheit px, die zweite 0.3 mit dem Suffix s; darunter steht die Zeile Breite: 240px" width="392" height="214">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func numberInputExample() fluidui.Element {
	status := fluidui.NewText("Width: 240px", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(240)},
		fluidui.NewNumberInput(fluidui.NumberInputOptions{
			Label: "Width",
			Value: fluidui.NumberValue{Number: 240, Unit: "px"},
			Units: []fluidui.NumberUnit{
				{Value: "px", Precision: 0, Factor: 1},
				{Value: "%", Precision: 1},
				{Value: "rem", Step: 0.1, Precision: 2, Factor: 16},
			},
			Keywords: []string{"auto"},
			Min:      fluidui.NumberLimit(0),
			OnCommit: func(v fluidui.NumberValue) { status.Widget.Text = "Width: " + v.String() },
		}),
		fluidui.NewNumberInput(fluidui.NumberInputOptions{
			Label:  "Duration",
			Value:  fluidui.NumberValue{Number: 0.3},
			Suffix: "s",
			Step:   0.05,
			Min:    fluidui.NumberLimit(0),
		}),
		status)
}
```

## API

### NewNumberInput

```go
func NewNumberInput(options NumberInputOptions) Element
```

NewNumberInput bearbeitet eine Zahl, üblicherweise mit einer Einheit. id ersetzt Options.ID. Über Into greifen Sie auf das zugehörige \*NumberInput zu.

### NumberInputOptions

```go
type NumberInputOptions struct {
	ID, Parent  string
	Value       NumberValue
	Units       []NumberUnit
	Suffix      string
	Keywords    []string
	Min, Max    *float64
	Step        float64
	Precision   int
	AllowEmpty  bool
	Default     float64
	Placeholder string
	Label       string
	Description string
	Tooltip     string
	Disabled    bool
	Invalid     bool
	OnChange    func(NumberValue)
	OnCommit    func(NumberValue)
	OnText      func(string) bool
	Flex        *FlexStyle
}
```

NumberInputOptions konfiguriert ein Zahlenfeld mit einer optionalen danebenstehenden Einheit, die zusammen ein einziges Steuerelement bilden. Units stellt eine Dropdown-Liste bereit; Suffix ist die Alternative für eine einzelne feste Einheit. Keywords sind Werte ohne Zahl, etwa auto: Sie werden der Dropdown-Liste hinzugefügt. Wird eines ausgewählt, ist die Zahl deaktiviert, bis erneut eine Einheit ausgewählt wird.

Step ist standardmäßig 1. Precision gibt die maximale Anzahl von Dezimalstellen an, die ein Wert beibehält, jedoch nie weniger, als für Step erforderlich sind. Ist Min oder Max nil, bleibt das jeweilige Ende offen. Value wird beim Eingeben oder Ziehen auf den zulässigen Bereich begrenzt, nicht bei der Übergabe. Daher wird ein Wert aus einer Datei auch dann angezeigt, wenn er außerhalb des Bereichs liegt.

OnChange wird für jeden Wert ausgelöst, den eine Geste durchläuft, OnCommit einmal an ihrem Ende. Somit entspricht ein OnCommit genau einem Rückgängig-Schritt. Ziehen, eine eingegebene Änderung, ein Druck auf eine Pfeiltaste und jede Rastung des Mausrads gelten jeweils als eine Geste. Escape während des Ziehens stellt den Wert wieder her; dies wird durch OnChange gemeldet und wie jede andere Geste durch OnCommit abgeschlossen. Ausschließliches Tippen löst nichts aus, bis Enter gedrückt oder das Feld verlassen wird.

AllowEmpty ermöglicht es, das Feld zu leeren, wodurch ein Empty-Wert entsteht. Default gibt an, bei welchem Wert die schrittweise Änderung beginnt, wenn das Feld leer ist. OnText empfängt eingegebenen Text, der kein Wert ist, etwa calc(100% - 8px). Gibt die Funktion true zurück, wird der Text akzeptiert; andernfalls wird das Feld als ungültig markiert und der Text bleibt zur Korrektur erhalten.

### NumberValue

```go
type NumberValue struct {
	Number  float64
	Unit    string
	Keyword string
	Empty   bool
}
```

NumberValue ist der Inhalt eines NumberInput: eine Zahl mit ihrer Einheit, ein Schlüsselwort ohne Zahl wie auto oder, bei aktiviertem AllowEmpty, kein Wert. Number und Unit haben keine Bedeutung, wenn Keyword gesetzt oder Empty true ist.

### NumberUnit

```go
type NumberUnit struct {
	Value, Label string
	Step         float64
	Precision    int
	Factor       float64
}
```

NumberUnit ist eine Auswahlmöglichkeit in der Einheiten-Dropdown-Liste eines NumberInput. Value ist der Wert, den ein NumberValue enthält und den Benutzer nach der Zahl eingeben; Label ist standardmäßig identisch damit. Step und Precision ersetzen für diese Einheit die entsprechenden Einstellungen des Feldes: Ein Schritt in rem ist kleiner als ein Schritt in Pixeln. Factor gibt die Größe der Einheit in einer beliebigen, von der gesamten Liste gemeinsam verwendeten Basiseinheit an, beispielsweise px 1 und rem 16. Zwei Einheiten mit einem Factor können ineinander umgerechnet werden, sowohl beim Auswählen einer Einheit als auch in eingegebenen Berechnungen wie 1rem+4px. Bei einer Einheit ohne Factor bleibt die Zahl unverändert.

### NumberLimit

```go
func NumberLimit(value float64) *float64
```

NumberLimit erstellt einen Min- oder Max-Grenzwert für NumberInputOptions.

### UI.AddNumberInput

```go
func (ui *UI) AddNumberInput(options NumberInputOptions) (*NumberInput, error)
```

AddNumberInput bindet eine Zahleneingabe ein und gibt ihren Controller zurück.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNumberInput` mit einem beliebigen der oben genannten Namen aus.
