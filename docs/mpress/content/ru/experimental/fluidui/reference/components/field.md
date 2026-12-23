---
title: "Поле"
description: "Поле объединяет элемент управления с его меткой, описанием и сообщением о результатах проверки, а также явно отмечает обязательный элемент управления."
slug: "experimental/fluidui/reference/components/field"
sourcePath: "experimental/fluidui/reference/components/field.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/field-dark.webp?theme=dark" alt="Три поля: «Электронная почта» со звёздочкой обязательного поля, полем ввода и описанием под ним; «Имя пользователя» с полем ввода в красной рамке и красным сообщением под ним; «Уведомления» с переключателем рядом с меткой" width="532" height="411">
<img src="/assets/fluidui/reference/field-light.webp?theme=light" alt="Три поля: «Электронная почта» со звёздочкой обязательного поля, полем ввода и описанием под ним; «Имя пользователя» с полем ввода в красной рамке и красным сообщением под ним; «Уведомления» с переключателем рядом с меткой" width="532" height="411">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, где принимается такой объект.

```go
func fieldExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(340)},
		fluidui.NewField(fluidui.FieldProps{
			Label:       "Email",
			Description: "We never share it.",
			Required:    true,
		}, fluidui.NewInput(fluidui.InputProps{Placeholder: "name@example.com"}).ID("email")),
		// Error shows the message and marks the control invalid.
		fluidui.NewField(fluidui.FieldProps{Label: "Username", Error: "Use at least three characters."},
			fluidui.NewInput(fluidui.InputProps{Value: "ab"})),
		fluidui.NewField(fluidui.FieldProps{Label: "Notifications", Horizontal: true},
			fluidui.NewSwitch(fluidui.SwitchProps{Checked: true}).ID("notify")))
}
```

## API

### NewField

```go
func NewField(props FieldProps, control Element) Element
```

NewField добавляет метку к элементу управления и размещает под ним описание и сообщение о результатах проверки, связывая их для вспомогательных технологий. При нажатии на метку элемент управления получает фокус. Непустое значение Error помечает элемент управления как недопустимый и отображает сообщение; Required добавляет к метке звёздочку и резервирует место для сообщения, чтобы при его появлении макет не смещался. Horizontal размещает метку рядом с элементом управления.

### FieldProps

```go
type FieldProps struct {
	Label, Description, Error string
	Required, Horizontal      bool
}
```

FieldProps связывает видимую метку, описание и сообщение о результатах проверки с элементом управления. Обязательность обозначается явно, а не только цветом.

### NewFieldError

```go
func NewFieldError(message string) Element
```

NewFieldError создаёт сообщение о результатах проверки, окрашенное в заданный темой цвет для деструктивных действий, и скрывает его, пока оно пусто.

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewField`, указав любое из приведённых выше имён.
