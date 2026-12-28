---
title: "Kalender"
description: "Ein Kalender zeigt einen Monat an und ermöglicht die Auswahl eines Tages, mehrerer Tage oder eines Zeitraums. NewCalendarControls fügt Dropdown-Listen für Monat und Jahr hinzu."
slug: "experimental/fluidui/reference/components/calendar"
sourcePath: "experimental/fluidui/reference/components/calendar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/calendar-dark.webp?theme=dark" alt="Ein Kalender für Oktober 2026 mit Dropdown-Listen für Monat und Jahr und den als Zeitraum hervorgehobenen Tagen 12 bis 16 über der Zeile „Zeitraum auswählen“" width="415" height="581">
<img src="/assets/fluidui/reference/calendar-light.webp?theme=light" alt="Ein Kalender für Oktober 2026 mit Dropdown-Listen für Monat und Jahr und den als Zeitraum hervorgehobenen Tagen 12 bis 16 über der Zeile „Zeitraum auswählen“" width="415" height="581">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einfügen können, wo die Baumstruktur eines Fensters ein solches Element akzeptiert.

```go
func calendarExample() fluidui.Element {
	status := fluidui.NewText("Pick a range", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewCalendarControls(fluidui.CalendarControlsProps{
			StartYear: 2025,
			EndYear:   2030,
			CalendarProps: fluidui.CalendarProps{
				Options: fluidui.CalendarOptions{
					Mode:       fluidui.CalendarRange,
					FixedWeeks: true,
					Month:      time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC),
					Selected: []time.Time{
						time.Date(2026, time.October, 12, 0, 0, 0, 0, time.UTC),
						time.Date(2026, time.October, 16, 0, 0, 0, 0, time.UTC),
					},
				},
				OnChange: func(chosen fluidui.CalendarSelection) {
					status.Widget.Text = fmt.Sprintf("%d days selected", len(chosen.Dates))
				},
			},
		}).WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(280), NoShrink: true}),
		status)
}
```

## API

### NewCalendar

```go
func NewCalendar(props CalendarProps) Element
```

### CalendarProps

```go
type CalendarProps struct {
	Options       CalendarOptions
	Disabled      bool
	OnChange      func(CalendarSelection)
	OnMonthChange func(time.Time)
}
```

### CalendarOptions

```go
type CalendarOptions struct {
	// WeekStartsOnExplicit preserves Sunday when a UI locale is installed.
	WeekStartsOnExplicit bool

	Month, Today                    time.Time
	Mode                            CalendarSelectionMode
	Selected                        []time.Time
	MinDate, MaxDate                time.Time
	DisabledDate                    func(time.Time) bool
	Formatters                      CalendarFormatters
	WeekStartsOn                    time.Weekday
	HideOutsideDays, FixedWeeks     bool
	Required, ExcludeDisabled       bool
	ShowWeekNumbers, HideNavigation bool
	// CellSize defaults to 32 logical pixels. ISOWeek uses Monday and the
	// first week containing January 4; otherwise FirstWeekContainsDate
	// defaults to 1 and WeekStartsOn determines the week boundary.
	CellSize              float64
	ISOWeek               bool
	FirstWeekContainsDate int
	// Formatters takes precedence over these callbacks retained from the
	// published Windows API. Prefer Formatters in new code.
	FormatMonth   func(time.Time) string
	FormatWeekday func(time.Weekday) string
	FormatDay     func(time.Time) string
	WeekNumber    func(time.Time) string
	// PaintDay replaces the day label within the cell's clip, after the
	// themed selection/focus background. It must not mutate the UI.
	PaintDay func(*Renderer, Rect, CalendarDayState)
	// ResetOnSelect starts a pending range on its first click and after each
	// complete range, matching react-day-picker's resetOnSelect option.
	ResetOnSelect bool

}
```

CalendarOptions konfiguriert einen Kalender für einen einzelnen Monat. Datumsangaben verwenden das bürgerliche Jahr, den Monat und den Tag; die Zeitzone und Tageszeit der Eingabe wirken sich nicht auf Vergleiche aus. Zurückgegebene Datumsangaben entsprechen Mitternacht in UTC. Month verwendet standardmäßig zuerst das erste ausgewählte Datum und anschließend Today. Today verwendet standardmäßig den aktuellen lokalen Tag zum Zeitpunkt, an dem das Widget hinzugefügt wird. Selected enthält im Einzelmodus höchstens ein Datum, im Mehrfachmodus beliebig viele Datumsangaben oder im Zeitraum-Modus den Anfang und optional das Ende. Der erste Klick für einen Zeitraum wählt einen vollständigen eintägigen Zeitraum aus; weitere Klicks passen dessen Endpunkte an. Tage außerhalb des Monats sind standardmäßig sichtbar. FixedWeeks reserviert sechs Zeilen und vermeidet so Höhenänderungen zwischen Monaten. Die natürliche Größe beträgt 248 px in der Breite, mit quadratischen Tageszellen von 32 px. Mit der Tabulatortaste werden nacheinander der vorherige Monat, der nächste Monat und dann der aktive Tag fokussiert; nicht verfügbare Pfeile und ein vollständig deaktiviertes Raster werden übersprungen. UI.Focus(calendarID) fokussiert das Datumsraster; die generierten Schaltflächen verwenden calendarID+"::previous" und calendarID+"::next".

### NewCalendarControls

```go
func NewCalendarControls(props CalendarControlsProps) Element
```

### CalendarControlsProps

```go
type CalendarControlsProps struct {
	CalendarProps
	StartYear, EndYear int
	MonthNames         []string
}
```

CalendarControlsProps ersetzt die Beschriftung eines beibehaltenen Kalenders durch Auswahlfelder für Monat und Jahr. Die ID des untergeordneten Kalenders lautet id+"::calendar" und wird für UI-Kalenderoperationen verwendet. Der inklusive Jahresbereich umfasst standardmäßig jeweils 100 Jahre vor und nach Today. Er wird mit MinDate/MaxDate geschnitten. MonthNames wird bei der Konstruktion kopiert.

### CalendarSelection

```go
type CalendarSelection struct {
	Mode  CalendarSelectionMode
	Dates []time.Time
	From  time.Time
	To    time.Time
}
```

CalendarSelection ist der Wert eines Change-Ereignisses eines Kalenders. Dates ist eine kopierte, sortierte Auswahl. Im Zeitraum-Modus stellen From und To zusätzlich die Endpunkte bereit; To ist null, während der Benutzer das Ende eines Zeitraums auswählt.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCalendar` mit einem beliebigen der oben genannten Namen aus.
