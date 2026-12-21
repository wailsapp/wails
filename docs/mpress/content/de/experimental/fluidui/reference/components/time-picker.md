---
title: "Zeitauswahl"
description: "Eine Zeitauswahl bearbeitet eine Uhrzeit feldweise über die Pfeiltasten oder durch Texteingabe. Als Genauigkeit können Stunden, Minuten oder Sekunden festgelegt werden."
slug: "experimental/fluidui/reference/components/time-picker"
sourcePath: "experimental/fluidui/reference/components/time-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/time-picker-dark.webp?theme=dark" alt="Ein Zeitfeld mit 07:30 und seinen Stunden- und Minutensegmenten über der Zeile „Alarm um 07:30“" width="302" height="137">
<img src="/assets/fluidui/reference/time-picker-light.webp?theme=light" alt="Ein Zeitfeld mit 07:30 und seinen Stunden- und Minutensegmenten über der Zeile „Alarm um 07:30“" width="302" height="137">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einfügen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func timePickerExample() fluidui.Element {
	status := fluidui.NewText("Alarm at 07:30", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewTimePicker(fluidui.TimePickerProps{
			Options: fluidui.TimePickerOptions{Value: fluidui.TimeOfDay{Hour: 7, Minute: 30}},
			OnChange: func(t fluidui.TimeOfDay) {
				status.Widget.Text = fmt.Sprintf("Alarm at %02d:%02d", t.Hour, t.Minute)
			},
		}),
		status)
}
```

## API

### NewTimePicker

```go
func NewTimePicker(props TimePickerProps) Element
```

### TimePickerProps

```go
type TimePickerProps struct {
	Options           TimePickerOptions
	Disabled, Invalid bool
	OnChange          func(TimeOfDay)
	OnCommit          func(TimeOfDay)
}
```

TimePickerProps erstellt ein natives Uhrzeitfeld. Die Optionen enthalten den kontrollierten Wert, die Genauigkeit, den Stundenzyklus und eine optionale gebietsschemaspezifische Formatierung. OnChange wird bei bestätigten Werten ausgelöst, unter anderem bei Fokusverlust, Eingabe von Enter, Verwendung von Auf/Ab, Mausrad- und Schrittgeberänderungen. OnCommit meldet außerdem explizite Bestätigungen mit Enter und abgeschlossene Schrittänderungen.

### TimePickerOptions

```go
type TimePickerOptions struct {
	// HourCycleExplicit preserves a 24-hour clock when a UI locale is installed.
	HourCycleExplicit bool

	Value     TimeOfDay
	Precision TimePrecision
	Hour12    bool
	Format    func(TimeOfDay) string
	Parse     func(string) (TimeOfDay, error)

}
```

TimePickerOptions konfiguriert ein natives Uhrzeitfeld. Value wird von der Anwendung gesteuert und ändert sich nur, wenn der Benutzer eine gültige Eingabe bestätigt oder die Steuerelemente zur schrittweisen Änderung betätigt. Precision ist standardmäßig auf Minuten eingestellt. Hour12 zeigt eine 12-Stunden-Uhr mit AM/PM an und akzeptiert sie; wenn keine Tageszeitsuffixangabe vorhanden ist, sind weiterhin Eingaben im 24-Stunden-Format möglich.

Format und Parse stellen eine gebietsschema- oder plattformspezifische Darstellung und Eingabe bereit. Wenn Parse nil ist, akzeptiert der Standardparser „15“, „15:04“, „15:04:05“, „3 PM“, „3:04 PM“ und „3:04:05 PM“, optional mit umgebenden Leerzeichen und ohne Berücksichtigung der Groß-/Kleinschreibung bei Tageszeitsuffixen. Die Rückgabe eines TimeOfDay-Nullwerts durch einen benutzerdefinierten Parser ist gültig; ungültige Wertebereiche werden vor seiner Verwendung abgelehnt.

Das Feld unterstützt die übliche Textbearbeitung mit Eingabe, Auswahl, Zwischenablage und Rückgängig-Funktion. Enter bestätigt die Eingabe, Escape verwirft die Änderungen und Auf/Ab ändert den Wert schrittweise gemäß der konfigurierten Genauigkeit. Ungültige Entwürfe bleiben sichtbar, wobei Widget.Invalid gesetzt ist, und ersetzen Value niemals.

### TimeOfDay

```go
type TimeOfDay struct {
	Hour, Minute, Second int
}
```

TimeOfDay ist eine Uhrzeit ohne Datum oder Standort. Die Felder werden unabhängig voneinander validiert: Hour liegt im Bereich 0..23, Minute und Second jeweils im Bereich 0..59.

### TimePrecision

```go
type TimePrecision string
```

TimePrecision legt die kleinste Einheit fest, die eine Zeitauswahl bearbeitet und anzeigt. Kleinere Einheiten werden auf null normalisiert, sodass ein Wert mit Stundengenauigkeit stets null Minuten und Sekunden hat.

```go
const (
	TimePrecisionHour   TimePrecision = "hour"
	TimePrecisionMinute TimePrecision = "minute"
	TimePrecisionSecond TimePrecision = "second"
)
```

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTimePicker` mit einem beliebigen der oben genannten Namen aus.
