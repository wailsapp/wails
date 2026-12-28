---
title: "Уведомление"
description: "Уведомление — это карточка сообщения с заголовком, описанием и элементом управления для закрытия. Уровень важности задаёт ей собственные цвет и символ, поэтому информация передаётся не только цветом."
slug: "experimental/fluidui/reference/components/notification"
sourcePath: "experimental/fluidui/reference/components/notification.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/notification-dark.webp?theme=dark" alt="Три расположенные друг над другом карточки уведомлений: «Обновление готово» как информационное сообщение, «Загрузка завершена» как сообщение об успехе и «Хранилище почти заполнено» как предупреждение; у каждой есть символ и кнопка закрытия" width="644" height="390">
<img src="/assets/fluidui/reference/notification-light.webp?theme=light" alt="Три расположенные друг над другом карточки уведомлений: «Обновление готово» как информационное сообщение, «Загрузка завершена» как сообщение об успехе и «Хранилище почти заполнено» как предупреждение; у каждой есть символ и кнопка закрытия" width="644" height="390">
</figure>

## Пример

Ниже приведён код, создавший изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, где принимается такой объект.

```go
func notificationExample() fluidui.Element {
	status := fluidui.NewText("Nothing dismissed yet", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(420)},
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Update ready", Description: "Restart to finish installing version 3.2.",
			Severity:  fluidui.ToneInfo,
			OnDismiss: func() { status.Widget.Text = "Dismissed" }}),
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Upload finished", Description: "12 photos were added to Holiday.", Severity: fluidui.ToneSuccess}),
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Storage almost full", Description: "You have used 95% of your space.", Severity: fluidui.ToneWarning}),
		status)
}
```

## API

### NewNotification

```go
func NewNotification(props NotificationProps) Element
```

NewNotification — это встроенное уведомление о результате операции, с символом уровня важности и кнопкой закрытия. В отличие от Alert, которое остаётся на экране, его можно закрыть. Dismiss скрывает его из компоновки и исключает из проверки попадания, а при обычной активации кнопки однократно вызывает OnDismiss.

### NotificationProps

```go
type NotificationProps struct {
	Title, Description string
	Severity           Tone
	OnDismiss          func()
}
```

NotificationProps определяет содержимое уведомления. Severity может иметь значение ToneInfo (нулевое значение также интерпретируется как информационное сообщение), ToneSuccess, ToneWarning или ToneDestructive для ошибки. Уровень важности отображается собственными цветом и символом, поэтому информация передаётся не только цветом.

### Tone

```go
type Tone string
```

Tone — это именованный цвет компонента, не зависящий от его Variant: значок Success, предупреждение Warning, переключатель Purple, текст Muted. У каждого тона есть светлое и тёмное значения, выбираемые из активной темы. Чтобы задать собственный цвет, используйте Element.Color.

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive — это цвет темы для разрушительных действий, используемый кнопкой Destructive в каждом оформлении — светлом и тёмном. Он предназначен для состояния ошибки, например для StatusDot неудачно завершившейся задачи. В Tones он не указан, поскольку Variant Destructive уже придаёт элементу управления такой вид.

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted — это менее заметный цвет текста темы в каждом оформлении — светлом и тёмном. Он предназначен для текста и типографики и не содержит акцентного цвета, который можно было бы применить к элементу управления.

```go
const ToneNone Tone = ""
```

```go
const TonePink Tone = "pink"
```

```go
const TonePurple Tone = "purple"
```

```go
const ToneSuccess Tone = "success"
```

```go
const ToneTeal Tone = "teal"
```

```go
const ToneWarning Tone = "warning"
```

Чтобы просмотреть документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNotification`, указав любое из приведённых выше имён.
