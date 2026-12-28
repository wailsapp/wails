---
title: "Поле ввода запроса"
description: "Поле ввода запроса — это редактор сообщения для чата с агентом. Оно увеличивается по мере ввода текста, может содержать нижнюю панель с подсказками или выбором модели, а во время работы агента кнопка «Отправить» меняется на «Остановить»."
slug: "experimental/fluidui/reference/components/prompt-input"
sourcePath: "experimental/fluidui/reference/components/prompt-input.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/prompt-input-dark.webp?theme=dark" alt="Многострочное поле ввода запроса с текстом-заполнителем «Попросите ассистента что-нибудь изменить», подсказкой в нижней части и кнопкой «Отправить»; ниже расположена строка состояния" width="828" height="237">
<img src="/assets/fluidui/reference/prompt-input-light.webp?theme=light" alt="Многострочное поле ввода запроса с текстом-заполнителем «Попросите ассистента что-нибудь изменить», подсказкой в нижней части и кнопкой «Отправить»; ниже расположена строка состояния" width="828" height="237">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

```go
func promptInputExample() fluidui.Element {
	status := fluidui.NewText("Ask for a change", fluidui.TextProps{})
	var prompt *fluidui.PromptInput
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPromptInput(fluidui.PromptInputProps{
			Placeholder: "Ask the assistant to change something",
			Footer:      []fluidui.Element{fluidui.NewText("Enter to send, Shift+Enter for a new line", fluidui.TextProps{Size: 12, Truncate: true}).Muted()},
			OnSubmit: func(text string) {
				status.Widget.Text = "Working on: " + text
				// While busy the Send button becomes Stop.
				prompt.SetBusy(true)
			},
			OnStop: func() {
				status.Widget.Text = "Stopped"
				prompt.SetBusy(false)
			},
		}).Into(&prompt),
		status)
}
```

## API

### NewPromptInput

```go
func NewPromptInput(props PromptInputProps) Element
```

NewPromptInput — это редактор сообщения чата: поле в рамке, которое увеличивается вместе с текстом и располагается над строкой элементов Footer и кнопкой Send либо Stop при состоянии Busy. BindValue привязывает текст поля так же, как у Textarea, а BindEnabled включает весь редактор. Используйте Into, чтобы получить доступ к его \*PromptInput:

	var prompt *fluidui.PromptInput
	fluidui.NewPromptInput(fluidui.PromptInputProps{
		Placeholder: "Ask Claude to change something…",
		OnSubmit:    func(text string) { prompt.SetBusy(true); go run(text) },
		OnStop:      cancel,
	}).Into(&prompt)

### PromptInputProps

```go
type PromptInputProps struct {
	Placeholder      string
	Value            string
	SubmitLabel      string
	StopLabel        string
	Busy             bool
	Disabled         bool
	MinRows, MaxRows int
	OnSubmit         func(text string)
	OnStop           func()
	OnChange         func(string)
	Footer           []Element
}
```

PromptInputProps настраивает PromptInput — редактор сообщения для чата с агентом. Value задаёт исходный черновик, а Placeholder отображается, пока поле пусто. SubmitLabel и StopLabel задают подписи кнопок, по умолчанию — «Send» и «Stop». MinRows и MaxRows ограничивают высоту поля: по умолчанию 2 и 10 строк соответственно. Поле увеличивается по мере ввода, а затем начинает прокручиваться.

Enter отправляет сообщение, а Shift+Enter начинает новую строку. Для отправки требуется текст, содержащий не только пробельные символы; редактор не должен находиться в состоянии Busy или быть отключён, а формирование текста методом ввода не должно быть в процессе. Поэтому Enter, подтверждающий такое формирование, только подтверждает его. При отправке поле очищается, а OnSubmit получает текст без пробельных символов по краям. В состоянии Busy кнопка Send уступает место кнопке Stop, которая вызывает OnStop; черновик при этом по-прежнему можно редактировать. OnChange вызывается при каждом изменении текста, включая очистку после отправки. Footer — это строка элементов слева от кнопок, предназначенная для подсказок или выбора модели.

### UI.AddPromptInput

```go
func (ui *UI) AddPromptInput(id string, props PromptInputProps) (*PromptInput, error)
```

AddPromptInput выполняет NewPromptInput, а затем AddTree.

### PromptInput

```go
type PromptInput struct {
	// contains filtered or unexported fields
}
```

PromptInput — это многострочный редактор сообщения с кнопками Send и Stop. Для редактирования используется многострочное текстовое поле из набора инструментов, поэтому выделение, буфер обмена, отмена действий и методы ввода работают так же, как в любом текстовом поле.

#### Методы

```go
func (p *PromptInput) Busy() bool
```

Busy сообщает, работает ли агент, чтобы вместо Send отображалась кнопка Stop.

```go
func (p *PromptInput) Focus() error
```

Focus переводит фокус клавиатуры в поле и помещает каретку после черновика, если поле ещё не было в фокусе.

```go
func (p *PromptInput) Root() *Widget
```

Root возвращает рамку редактора.

```go
func (p *PromptInput) SetBusy(busy bool)
```

SetBusy во время работы агента показывает Stop вместо Send, а затем возвращает Send. Если фокус клавиатуры находился на исчезающей кнопке, он перемещается на Stop, а при обратном переключении — в поле.

```go
func (p *PromptInput) SetValue(value string)
```

SetValue заменяет черновик и помещает каретку в его конец. При этом вызывается OnChange и обновляется привязанный Ref.

```go
func (p *PromptInput) Submit() bool
```

Submit действует так же, как Enter: если редактор не находится в состоянии Busy, не отключён и не пуст, метод очищает поле и вызывает OnSubmit с текстом без пробельных символов по краям. Возвращаемое значение сообщает, была ли выполнена отправка.

```go
func (p *PromptInput) Value() string
```

Value возвращает черновик в введённом виде, включая пробельные символы по краям.

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPromptInput`, указав любое из приведённых выше имён.
