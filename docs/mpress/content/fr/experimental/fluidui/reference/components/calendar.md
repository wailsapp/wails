---
title: "Calendrier"
description: "Un calendrier affiche un mois et permet à l’utilisateur de choisir un jour, plusieurs jours ou une plage. NewCalendarControls ajoute des listes déroulantes pour le mois et l’année."
slug: "experimental/fluidui/reference/components/calendar"
sourcePath: "experimental/fluidui/reference/components/calendar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/calendar-dark.webp?theme=dark" alt="Calendrier d’octobre 2026 avec des listes déroulantes pour le mois et l’année, où les jours 12 à 16 sont mis en évidence comme une plage, au-dessus de la ligne Choisissez une plage" width="415" height="581">
<img src="/assets/fluidui/reference/calendar-light.webp?theme=light" alt="Calendrier d’octobre 2026 avec des listes déroulantes pour le mois et l’année, où les jours 12 à 16 sont mis en évidence comme une plage, au-dessus de la ligne Choisissez une plage" width="415" height="581">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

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

CalendarOptions configure un calendrier affichant un seul mois. Les dates utilisent l’année, le mois et le jour civils (le fuseau horaire et l’heure de la journée fournis n’influent pas sur les comparaisons). Les dates renvoyées correspondent à minuit en UTC. Par défaut, Month correspond à la première date sélectionnée, puis à Today ; lorsque le widget est ajouté, Today correspond par défaut au jour courant local. Selected contient au plus une date en mode unique, un nombre quelconque de dates en mode multiple, ou le début et éventuellement la fin en mode plage. Pour une plage, le premier clic sélectionne une plage complète d’un jour ; les clics suivants ajustent ses extrémités. Par défaut, les jours extérieurs au mois sont visibles. FixedWeeks réserve six lignes, ce qui évite les variations de hauteur d’un mois à l’autre. La taille naturelle est de 248 px de large, avec des cellules de jour carrées de 32 px. La touche Tab parcourt le mois précédent, le mois suivant, puis le jour actif, en ignorant les flèches indisponibles et une grille entièrement désactivée. UI.Focus(calendarID) cible la grille des dates ; les boutons générés utilisent calendarID+"::previous" et calendarID+"::next".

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

CalendarControlsProps remplace la légende d’un calendrier conservé par des sélecteurs de mois et d’année. L’identifiant du calendrier enfant est id+"::calendar" pour les opérations de calendrier de UI. Par défaut, la plage d’années inclusive s’étend sur 100 ans de part et d’autre de Today. Elle est limitée par son intersection avec MinDate/MaxDate. MonthNames est copié lors de la construction.

### CalendarSelection

```go
type CalendarSelection struct {
	Mode  CalendarSelectionMode
	Dates []time.Time
	From  time.Time
	To    time.Time
}
```

CalendarSelection est la valeur d’un événement Change du calendrier. Dates est une copie triée de la sélection. En mode plage, From et To exposent également les extrémités ; To vaut zéro tant que l’utilisateur choisit la fin de la plage.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCalendar` avec l’un des noms ci-dessus.
