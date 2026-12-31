---
title: "Calendário"
description: "Um calendário exibe um mês e permite que o usuário escolha um dia, vários dias ou um intervalo. NewCalendarControls adiciona listas suspensas de mês e ano."
slug: "experimental/fluidui/reference/components/calendar"
sourcePath: "experimental/fluidui/reference/components/calendar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/calendar-dark.webp?theme=dark" alt="Um calendário de outubro de 2026 com listas suspensas de mês e ano e os dias 12 a 16 destacados como um intervalo, acima da linha Escolha um intervalo" width="415" height="581">
<img src="/assets/fluidui/reference/calendar-light.webp?theme=light" alt="Um calendário de outubro de 2026 com listas suspensas de mês e ano e os dias 12 a 16 destacados como um intervalo, acima da linha Escolha um intervalo" width="415" height="581">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar da árvore de uma janela que aceite esse valor.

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

CalendarOptions configura um calendário de um único mês. As datas usam ano, mês e dia civis (o fuso horário e a hora do dia fornecidos não afetam as comparações). As datas retornadas correspondem à meia-noite em UTC. Por padrão, Month usa a primeira data selecionada e, se não houver nenhuma, Today; por padrão, Today usa o dia atual local quando o widget é adicionado. Selected contém no máximo uma data no modo único, qualquer quantidade no modo múltiplo ou o início e, opcionalmente, o fim no modo de intervalo. O primeiro clique em um intervalo seleciona um intervalo completo de um dia; os cliques seguintes ajustam suas extremidades. Por padrão, os dias de outros meses ficam visíveis. FixedWeeks reserva seis linhas, evitando variações de altura entre os meses. O tamanho natural tem 248px de largura, com células de dia quadradas de 32px. A tecla Tab passa pelo mês anterior, pelo mês seguinte e depois pelo dia ativo, ignorando setas indisponíveis e uma grade totalmente desabilitada. UI.Focus(calendarID) direciona o foco para a grade de datas; os botões gerados usam calendarID+"::previous" e calendarID+"::next".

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

CalendarControlsProps substitui a legenda de um calendário retido por seletores de mês e ano. O ID do calendário filho é id+"::calendar" para operações de calendário da UI. Por padrão, o intervalo inclusivo de anos abrange 100 anos antes e depois de Today. Esse intervalo é intersectado com MinDate/MaxDate. MonthNames é copiado durante a construção.

### CalendarSelection

```go
type CalendarSelection struct {
	Mode  CalendarSelectionMode
	Dates []time.Time
	From  time.Time
	To    time.Time
}
```

CalendarSelection é o valor de um evento Change do calendário. Dates é uma cópia ordenada da seleção. No modo de intervalo, From e To também expõem as extremidades; To tem valor zero enquanto o usuário escolhe o fim de um intervalo.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCalendar` com qualquer um dos nomes acima.
