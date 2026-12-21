---
title: "Seletor de horário"
description: "Um seletor de horário edita a hora do dia campo por campo, usando as teclas de seta ou a digitação. Sua precisão pode ser de horas, minutos ou segundos."
slug: "experimental/fluidui/reference/components/time-picker"
sourcePath: "experimental/fluidui/reference/components/time-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/time-picker-dark.webp?theme=dark" alt="Um campo de horário exibindo 07:30 com seus segmentos de hora e minuto, acima da linha Alarme às 07:30" width="302" height="137">
<img src="/assets/fluidui/reference/time-picker-light.webp?theme=light" alt="Um campo de horário exibindo 07:30 com seus segmentos de hora e minuto, acima da linha Alarme às 07:30" width="302" height="137">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode colocar em qualquer lugar em que a árvore de uma janela aceite esse tipo de elemento.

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

TimePickerProps compõe um campo nativo de hora do dia. As opções contêm o valor controlado, a precisão, o ciclo de horas e a formatação de localidade opcional. OnChange é acionado para valores confirmados, inclusive em alterações causadas por perda de foco, Enter, setas para cima/baixo, roda do mouse e controles de incremento. OnCommit também informa confirmações explícitas com Enter e conclusões de incrementos.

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

TimePickerOptions configura um campo nativo de hora do dia. Value é controlado pelo aplicativo e só muda quando o usuário confirma uma entrada válida ou pressiona os controles de incremento. Precision usa minutos por padrão. Hour12 exibe e aceita um relógio de 12 horas com AM/PM, mas também permite entradas no formato de 24 horas quando não há indicação de período do dia.

Format e Parse fornecem apresentação e entrada específicas da localidade ou da plataforma. Quando Parse é nil, o analisador padrão aceita "15", "15:04", "15:04:05", "3 PM", "3:04 PM" e "3:04:05 PM", com espaços em branco opcionais ao redor e sufixos de período do dia sem distinção entre maiúsculas e minúsculas. Um analisador personalizado pode retornar um TimeOfDay com valor zero; isso é válido. Intervalos inválidos são rejeitados antes que o valor seja usado.

O campo aceita a edição de texto convencional (digitação, seleção, área de transferência e desfazer). Enter confirma, Escape reverte e as setas para cima/baixo avançam ou retrocedem conforme a precisão configurada. Rascunhos inválidos permanecem visíveis com Widget.Invalid definido e nunca substituem Value.

### TimeOfDay

```go
type TimeOfDay struct {
	Hour, Minute, Second int
}
```

TimeOfDay representa um horário de relógio sem data nem localização. Os campos são validados de forma independente: Hour vai de 0 a 23; Minute e Second vão de 0 a 59.

### TimePrecision

```go
type TimePrecision string
```

TimePrecision seleciona a menor unidade que um seletor de horário edita e exibe. As unidades menores são normalizadas como zero; portanto, um valor com precisão de horas sempre tem minutos e segundos iguais a zero.

```go
const (
	TimePrecisionHour   TimePrecision = "hour"
	TimePrecisionMinute TimePrecision = "minute"
	TimePrecisionSecond TimePrecision = "second"
)
```

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTimePicker` com qualquer um dos nomes acima.
