---
title: "Всплывающие уведомления"
description: "Всплывающее уведомление — это краткое сообщение, которое появляется в углу окна, а затем исчезает само. Добавьте NewToaster в окно, после чего добавляйте в него уведомления из кода, при необходимости указывая действие, например Undo."
slug: "experimental/fluidui/reference/components/toast"
sourcePath: "experimental/fluidui/reference/components/toast.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toast-dark.webp?theme=dark" alt="Окно с кнопками «Сохранить» и «Ошибка» и двумя карточками всплывающих уведомлений в правом нижнем углу: «Изменения сохранены» с кнопками «Отменить» и «Закрыть», а также красное уведомление «Не удалось сохранить»" width="554" height="383">
<img src="/assets/fluidui/reference/toast-light.webp?theme=light" alt="Окно с кнопками «Сохранить» и «Ошибка» и двумя карточками всплывающих уведомлений в правом нижнем углу: «Изменения сохранены» с кнопками «Отменить» и «Закрыть», а также красное уведомление «Не удалось сохранить»" width="554" height="383">
</figure>

## Пример

Ниже приведён код, создавший изображение выше. Он возвращает `Element`, который можно поместить
в любое место дерева окна, принимающее такой элемент.

```go
func toastExample() fluidui.Element {
	var toaster *fluidui.Toaster
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
		fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
			_, _ = toaster.Add(fluidui.ToastOptions{Title: "Changes saved", Description: "Your profile was updated.",
				ActionLabel: "Undo", OnAction: func() {}})
		}}).ID("saved"),
		fluidui.NewButton("Fail", fluidui.ButtonProps{Variant: fluidui.Destructive, OnClick: func() {
			_, _ = toaster.Add(fluidui.ToastOptions{Title: "Could not save", Description: "The server did not answer.", Variant: fluidui.Destructive})
		}}).ID("failed"),
		// Put the toaster last in the window's root, so toasts draw above everything else.
		fluidui.NewToaster(fluidui.ToasterOptions{Position: fluidui.ToastBottomRight}).ID("toaster").Into(&toaster))
}
```

## API

### NewToaster

```go
func NewToaster(options ToasterOptions) Element
```

NewToaster показывает уведомления в углу окна. Поместите его непосредственно в корень последним, чтобы уведомления отрисовывались поверх соседних элементов: там он не занимает места. Значение Options.ID заменяется на id. Используйте Into, чтобы получить доступ к его \*Toaster, а затем вызовите Add.

### ToasterOptions

```go
type ToasterOptions struct {
	ID         string
	Position   ToastPosition
	MaxVisible int
}
```

### Toaster

```go
type Toaster struct {
	// contains filtered or unexported fields
}
```

#### Методы

```go
func (t *Toaster) Add(options ToastOptions) (string, error)
```

Add ставит настоящее уведомление в очередь и возвращает его стабильный идентификатор. Отсчёт времени приостанавливается, пока на уведомление наведён указатель или оно находится в фокусе клавиатуры. Время для элементов в очереди отсчитывается только тогда, когда они видимы.

```go
func (t *Toaster) Dismiss(id string) error
```

```go
func (t *Toaster) KeepFootClear(height float64)
```

KeepFootClear удерживает всплывающие уведомления в нижнем углу на указанном расстоянии над нижней частью окна, освобождая место для размещённой там приложением панели. Нулевое значение снова разрешает использовать эту область.

```go
func (t *Toaster) Root() *Widget
```

```go
func (t *Toaster) State() []ToastState
```


### ToastOptions

```go
type ToastOptions struct {
	ID, Title, Description string
	Variant                Variant
	Duration               time.Duration
	Persistent             bool
	ActionLabel            string
	OnAction               func()
	OnDismiss              func()
}
```

### ToastPosition

```go
type ToastPosition string
```

```go
const (
	ToastBottomRight ToastPosition = ""
	ToastBottomLeft  ToastPosition = "bottom-left"
	ToastTopRight    ToastPosition = "top-right"
	ToastTopLeft     ToastPosition = "top-left"
)
```

### UI.AddToaster

```go
func (ui *UI) AddToaster(options ToasterOptions) (*Toaster, error)
```

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToaster`, указав любое из приведённых выше имён.
