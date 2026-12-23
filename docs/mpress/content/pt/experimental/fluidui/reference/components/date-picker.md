---
title: "Seletor de data"
description: "Um seletor de data é um botão que abre um calendário em uma janela pop-up e exibe no botão a data escolhida."
slug: "experimental/fluidui/reference/components/date-picker"
sourcePath: "experimental/fluidui/reference/components/date-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/date-picker-dark.webp?theme=dark" alt="Um botão com o texto Escolher uma data de vencimento, com um calendário pop-up aberto abaixo dele, mostrando outubro de 2026, acima da linha Nenhuma data escolhida" width="420" height="515">
<img src="/assets/fluidui/reference/date-picker-light.webp?theme=light" alt="Um botão com o texto Escolher uma data de vencimento, com um calendário pop-up aberto abaixo dele, mostrando outubro de 2026, acima da linha Nenhuma data escolhida" width="420" height="515">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir
em qualquer lugar da árvore de uma janela que aceite esse valor.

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

DatePickerOptions combina um acionador com contorno, um popover ancorado e um Calendar. Calendar tem a mesma semântica de data civil que CalendarOptions. A seleção de uma única data fecha a janela pop-up, a menos que KeepOpen seja true. Os modos de intervalo e de múltiplas datas permanecem abertos para que o usuário possa ajustar a seleção; a tecla Escape ou um clique fora da janela a fecha. Format recebe uma cópia da seleção. O valor vazio usa Widget.Placeholder ("Escolha uma data" por padrão), independentemente de Format.

### CalendarSelection

```go
type CalendarSelection struct {
	Mode  CalendarSelectionMode
	Dates []time.Time
	From  time.Time
	To    time.Time
}
```

CalendarSelection é o valor de um evento Change do calendário. Dates é uma cópia ordenada da seleção. No modo de intervalo, From e To também expõem os limites; To tem valor zero enquanto o usuário escolhe o fim de um intervalo.

### UI.OpenDatePicker

```go
func (ui *UI) OpenDatePicker(id string) error
```

OpenDatePicker ancora e abre a janela pop-up, colocando o foco no calendário. O mês da data selecionada é exibido sempre que ela é aberta (ou o mês configurado, quando o valor está vazio).

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDatePicker` com qualquer um dos nomes acima.
