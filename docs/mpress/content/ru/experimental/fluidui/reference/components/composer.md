---
title: "Редактор сообщения"
description: "Редактор сообщения — это поле, в котором пользователь вводит сообщение. Enter отправляет его, Shift+Enter начинает новую строку; редактор также может отображать подсказку, состояние занятости и состояние отключения. Он не хранит историю и не запускает транспорт."
slug: "experimental/fluidui/reference/components/composer"
sourcePath: "experimental/fluidui/reference/components/composer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/composer-dark.webp?theme=dark" alt="Поле сообщения с заполнителем «Напишите ответ», подсказкой о клавишах Enter и Shift+Enter и кнопкой «Отправить»; ниже расположена строка состояния" width="828" height="236">
<img src="/assets/fluidui/reference/composer-light.webp?theme=light" alt="Поле сообщения с заполнителем «Напишите ответ», подсказкой о клавишах Enter и Shift+Enter и кнопкой «Отправить»; ниже расположена строка состояния" width="828" height="236">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

```go
func composerExample() fluidui.Element {
	status := fluidui.NewText("Nothing sent yet", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewComposer(fluidui.ComposerProps{
			Placeholder: "Write a reply",
			Hint:        "Enter to send, Shift+Enter for a new line",
			SubmitLabel: "Send",
			OnSubmit:    func(text string) { status.Widget.Text = fmt.Sprintf("Sent %d characters", len(text)) },
		}),
		status)
}
```

## API

### NewComposer

```go
func NewComposer(props ComposerProps) Element
```

NewComposer создаёт редактор сообщения. Автоматически создаваемые идентификаторы: «\<id>::input», «\<id>::submit» и «\<id>::hint». Чтобы получить доступ к его \*Composer, используйте Into.

### ComposerProps

```go
type ComposerProps struct {
	Value, Placeholder string
	Disabled, Busy     bool
	Label, Hint        string
	SubmitLabel        string
	BusyLabel          string
	OnChange, OnSubmit func(string)
	OnKey              func(Key, Modifiers) bool
}
```

ComposerProps настраивает многострочный редактор сообщения. Value задаёт исходный черновик. Disabled отключает редактирование и отправку; Busy позволяет редактировать черновик, но отключает отправку и помечает действие отправки как занятое.

Enter отправляет сообщение, Shift+Enter вставляет новую строку, а OnKey может обработать другие клавиши до выполнения этих действий по умолчанию. OnSubmit получает черновик без начальных и конечных пробельных символов и не вызывается, если редактор пуст или недоступен. Компонент не очищает черновик и не запускает транспорт.

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewComposer`, указав любое из приведённых выше имён.
