---
title: "Sélecteur de date"
description: "Un sélecteur de date est un bouton qui ouvre un calendrier dans une fenêtre contextuelle et affiche la date choisie sur le bouton."
slug: "experimental/fluidui/reference/components/date-picker"
sourcePath: "experimental/fluidui/reference/components/date-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/date-picker-dark.webp?theme=dark" alt="Un bouton intitulé Choisir une date d’échéance, sous lequel une fenêtre contextuelle de calendrier ouverte affiche octobre 2026, au-dessus de la ligne Aucune date choisie" width="420" height="515">
<img src="/assets/fluidui/reference/date-picker-light.webp?theme=light" alt="Un bouton intitulé Choisir une date d’échéance, sous lequel une fenêtre contextuelle de calendrier ouverte affiche octobre 2026, au-dessus de la ligne Aucune date choisie" width="420" height="515">
</figure>

## Exemple

Voici le code qui a produit l’illustration ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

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

DatePickerOptions combine un déclencheur avec contour, une fenêtre contextuelle ancrée et Calendar. Calendar utilise la même sémantique de date civile que CalendarOptions. La sélection d’une date unique ferme la fenêtre contextuelle, sauf si KeepOpen vaut true. En modes plage et sélection multiple, elle reste ouverte afin que l’utilisateur puisse ajuster la sélection ; la touche Échap ou un clic à l’extérieur la ferme. Format reçoit une copie de la sélection. Une valeur vide utilise Widget.Placeholder (« Choisir une date » par défaut), indépendamment de Format.

### CalendarSelection

```go
type CalendarSelection struct {
	Mode  CalendarSelectionMode
	Dates []time.Time
	From  time.Time
	To    time.Time
}
```

CalendarSelection est la valeur d’un événement Change du calendrier. Dates est une copie triée de la sélection. En mode plage, From et To exposent également les bornes ; To vaut zéro tant que l’utilisateur choisit la fin de la plage.

### UI.OpenDatePicker

```go
func (ui *UI) OpenDatePicker(id string) error
```

OpenDatePicker ancre et ouvre la fenêtre contextuelle, puis place le focus sur son calendrier. À chaque ouverture, le mois de la date sélectionnée est affiché (ou le mois configuré si la valeur est vide).

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDatePicker` avec l’un des noms ci-dessus.
