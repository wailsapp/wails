---
title: "Ввод одноразового кода"
description: "Поле ввода одноразового кода принимает короткий код посимвольно в отдельных ячейках, автоматически перемещает фокус и поддерживает вставку. Оно сообщает, когда код введён полностью."
slug: "experimental/fluidui/reference/components/input-otp"
sourcePath: "experimental/fluidui/reference/components/input-otp.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-otp-dark.webp?theme=dark" alt="Шесть ячеек кода в двух группах по три; в первых трёх находятся 4, 2 и 8, а ниже расположена строка «Введите шестизначный код»" width="415" height="147">
<img src="/assets/fluidui/reference/input-otp-light.webp?theme=light" alt="Шесть ячеек кода в двух группах по три; в первых трёх находятся 4, 2 и 8, а ниже расположена строка «Введите шестизначный код»" width="415" height="147">
</figure>

## Пример

Этот код создаёт показанное выше изображение. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

```go
func inputOTPExample() fluidui.Element {
	status := fluidui.NewText("Enter the six-digit code", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewInputOTP(fluidui.InputOTPProps{
			Value: "428",
			Options: fluidui.InputOTPOptions{
				Groups:     []int{3, 3},
				Pattern:    fluidui.OTPDigits,
				OnComplete: func(code string) { status.Widget.Text = "Code " + code + " entered" },
			},
		}),
		status)
}
```

## API

### NewInputOTP

```go
func NewInputOTP(props InputOTPProps) Element
```

### InputOTPProps

```go
type InputOTPProps struct {
	Value              string
	Options            InputOTPOptions
	Disabled, Invalid  bool
	OnChange, OnCommit func(string)
}
```

### InputOTPOptions

```go
type InputOTPOptions struct {
	MaxLength        int
	Groups           []int
	HideSeparators   bool
	Pattern          string
	PasteTransformer func(string) string
	OnComplete       func(string)
	// contains filtered or unexported fields
}
```

InputOTPOptions настраивает одно редактируемое значение, отображаемое в фиксированных ячейках. По умолчанию MaxLength задаёт шесть ячеек для рун. Groups разделяет эти ячейки на группы; значение nil создаёт одну группу. Группы разделяются знаком минуса, а если разделитель скрыт — только промежутком 8px. Pattern использует синтаксис регулярных выражений Go и проверяет всё предлагаемое непустое значение; если требуется совпадение всего значения, добавьте к пользовательскому выражению якоря. Пустые значения всегда считаются допустимыми. Если Pattern имеет значение nil или является пустым, разрешены любые символы. PasteTransformer выполняется до проверки по шаблону — например, чтобы удалить дефис из скопированного кода подтверждения. Методы ввода, буфера обмена и истории используют идентификатор виджета OTP напрямую. Widget.Text содержит значение.

Чтобы просмотреть документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInputOTP`, указав любое из приведённых выше имён.
