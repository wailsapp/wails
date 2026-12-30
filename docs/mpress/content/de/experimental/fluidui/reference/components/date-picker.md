---
title: "Datumsauswahl"
description: "Eine Datumsauswahl ist eine Schaltfläche, die einen Kalender in einem Popup öffnet und das ausgewählte Datum auf der Schaltfläche anzeigt."
slug: "experimental/fluidui/reference/components/date-picker"
sourcePath: "experimental/fluidui/reference/components/date-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/date-picker-dark.webp?theme=dark" alt="Eine Schaltfläche mit der Aufschrift „Fälligkeitsdatum auswählen“, unter der ein Kalender-Popup geöffnet ist, das Oktober 2026 über der Zeile „Kein Datum ausgewählt“ anzeigt" width="420" height="515">
<img src="/assets/fluidui/reference/date-picker-light.webp?theme=light" alt="Eine Schaltfläche mit der Aufschrift „Fälligkeitsdatum auswählen“, unter der ein Kalender-Popup geöffnet ist, das Oktober 2026 über der Zeile „Kein Datum ausgewählt“ anzeigt" width="420" height="515">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func datePickerExample() fluidui.Element {
	status := fluidui.NewText("No date chosen", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewDatePicker(fluidui.DatePickerProps{
			Placeholder: "Pick a due date",
			Options: fluidui.DatePickerOptions{Calendar: fluidui.CalendarOptions{
				Month: time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC),
			}},
			OnChange: func(chosen fluidui.CalendarSelection) {
				if len(chosen.Dates) > 0 {
					status.Widget.Text = "Due " + chosen.Dates[0].Format("2 January 2006")
				}
			},
		}).ID("due"),
		status)
}
```

## API

### NewDatePicker

```go
func NewDatePicker(props DatePickerProps) Element
```

### DatePickerProps

```go
type DatePickerProps struct {
	Options           DatePickerOptions
	Placeholder       string
	Disabled, Invalid bool
	OnChange          func(CalendarSelection)
	OnOpenChange      func(bool)
}
```

### DatePickerOptions

```go
type DatePickerOptions struct {
	Calendar CalendarOptions
	Format   func(CalendarSelection) string
	KeepOpen bool
	// contains filtered or unexported fields
}
```

DatePickerOptions setzt sich aus einem umrandeten Auslöser, einem verankerten Popover und einem Calendar zusammen. Calendar verwendet dieselbe Semantik für bürgerliche Kalenderdaten wie CalendarOptions. Bei der Auswahl eines einzelnen Datums wird das Popup geschlossen, sofern KeepOpen nicht true ist. Im Bereichs- und Mehrfachmodus bleibt es geöffnet, damit die Auswahl angepasst werden kann; Escape oder ein Klick außerhalb schließt es. Format erhält eine Kopie der Auswahl. Bei einem leeren Wert wird unabhängig von Format Widget.Placeholder verwendet (standardmäßig „Datum auswählen“).

### CalendarSelection

```go
type CalendarSelection struct {
	Mode  CalendarSelectionMode
	Dates []time.Time
	From  time.Time
	To    time.Time
}
```

CalendarSelection ist der Wert eines Change-Ereignisses eines Kalenders. Dates ist eine kopierte, sortierte Auswahl. Im Bereichsmodus stellen From und To zusätzlich die Endpunkte bereit; To ist null, während das Ende eines Bereichs ausgewählt wird.

### UI.OpenDatePicker

```go
func (ui *UI) OpenDatePicker(id string) error
```

OpenDatePicker verankert und öffnet das Popup und setzt den Fokus auf dessen Kalender. Bei jedem Öffnen wird der Monat des ausgewählten Datums angezeigt (oder bei einem leeren Wert der konfigurierte Monat).

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDatePicker` mit einem beliebigen der obigen Namen aus.
