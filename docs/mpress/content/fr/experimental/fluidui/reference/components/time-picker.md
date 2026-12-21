---
title: "Sélecteur d’heure"
description: "Un sélecteur d’heure permet de modifier une heure de la journée champ par champ, à l’aide des touches fléchées ou par saisie. Sa précision peut être l’heure, la minute ou la seconde."
slug: "experimental/fluidui/reference/components/time-picker"
sourcePath: "experimental/fluidui/reference/components/time-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/time-picker-dark.webp?theme=dark" alt="Un champ d’heure affichant 07:30 avec ses segments d’heure et de minute, au-dessus de la ligne Alarme à 07:30" width="302" height="137">
<img src="/assets/fluidui/reference/time-picker-light.webp?theme=light" alt="Un champ d’heure affichant 07:30 avec ses segments d’heure et de minute, au-dessus de la ligne Alarme à 07:30" width="302" height="137">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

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

TimePickerProps compose un champ natif d’heure de la journée. Les options contiennent la valeur contrôlée, la précision, le cycle horaire et le formatage facultatif selon les paramètres régionaux. OnChange est déclenché pour les valeurs validées, notamment lors de la perte de focus, avec Entrée, Haut/Bas, la molette et les boutons d’incrémentation. OnCommit signale également explicitement les validations par Entrée et la fin des incrémentations.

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

TimePickerOptions configure un champ natif d’heure de la journée. Value est contrôlée par l’application et ne change que lorsque l’utilisateur valide une saisie correcte ou appuie sur les commandes d’incrémentation. Par défaut, la précision est à la minute. Hour12 affiche et accepte un format sur 12 heures avec AM/PM, tout en autorisant la saisie sur 24 heures en l’absence d’indication AM/PM.

Format et Parse permettent une présentation et une saisie propres aux paramètres régionaux ou à la plateforme. Lorsque Parse vaut nil, l’analyseur par défaut accepte « 15 », « 15:04 », « 15:04:05 », « 3 PM », « 3:04 PM » et « 3:04:05 PM », avec des espaces facultatifs avant et après, ainsi que des suffixes AM/PM insensibles à la casse. Le renvoi d’une valeur nulle de TimeOfDay par un analyseur personnalisé est valide ; les plages non valides sont rejetées avant son utilisation.

Le champ prend en charge les opérations ordinaires d’édition de texte — saisie, sélection, presse-papiers et annulation. Entrée valide la saisie, Échap rétablit la valeur précédente, et Haut/Bas incrémentent ou décrémentent selon la précision configurée. Les saisies provisoires non valides restent visibles avec Widget.Invalid défini et ne remplacent jamais Value.

### TimeOfDay

```go
type TimeOfDay struct {
	Hour, Minute, Second int
}
```

TimeOfDay représente une heure civile sans date ni lieu. Les champs sont validés indépendamment : Hour est compris entre 0 et 23, tandis que Minute et Second sont compris entre 0 et 59.

### TimePrecision

```go
type TimePrecision string
```

TimePrecision sélectionne la plus petite unité qu’un sélecteur d’heure modifie et affiche. Les unités inférieures sont normalisées à zéro : une valeur dont la précision est l’heure a donc toujours ses minutes et ses secondes à zéro.

```go
const (
	TimePrecisionHour   TimePrecision = "hour"
	TimePrecisionMinute TimePrecision = "minute"
	TimePrecisionSecond TimePrecision = "second"
)
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTimePicker` avec l’un des noms ci-dessus.
