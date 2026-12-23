---
title: "Notificação"
description: "Uma notificação é um cartão de mensagem com título, descrição e controle para dispensá-la. A gravidade atribui a ela uma cor e um símbolo próprios, para que não dependa apenas da cor."
slug: "experimental/fluidui/reference/components/notification"
sourcePath: "experimental/fluidui/reference/components/notification.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/notification-dark.webp?theme=dark" alt="Três cartões de notificação empilhados: Atualização pronta como informação, Upload concluído como sucesso e Armazenamento quase cheio como aviso, cada um com um símbolo e um botão para dispensá-lo" width="644" height="390">
<img src="/assets/fluidui/reference/notification-light.webp?theme=light" alt="Três cartões de notificação empilhados: Atualização pronta como informação, Upload concluído como sucesso e Armazenamento quase cheio como aviso, cada um com um símbolo e um botão para dispensá-lo" width="644" height="390">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir
em qualquer lugar da árvore de uma janela que aceite esse tipo.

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

NewNotification é um aviso embutido sobre o resultado de algo, com um símbolo que representa sua gravidade e um botão para dispensá-lo. Ao contrário de um Alert, que permanece visível, ele pode ser dispensado. Dismiss o oculta do layout e dos testes de acerto e invoca OnDismiss uma vez por meio da ativação normal do botão.

### NotificationProps

```go
type NotificationProps struct {
	Title, Description string
	Severity           Tone
	OnDismiss          func()
}
```

NotificationProps define o que uma notificação comunica. Severity pode ser ToneInfo (o valor zero também é interpretado como informação), ToneSuccess, ToneWarning ou ToneDestructive para um erro; ela é exibida com uma cor e um símbolo próprios, para que não dependa apenas da cor.

### Tone

```go
type Tone string
```

Tone é uma cor nomeada para um componente, independente de sua Variant: um selo Success, um alerta Warning, um controle de alternância Purple ou um texto Muted. Cada tonalidade tem um valor claro e outro escuro, selecionados do tema ativo. Use Element.Color para definir uma cor própria.

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive é a cor destrutiva do tema, a mesma usada por um botão Destructive, em cada esquema visual, claro e escuro: destina-se a um estado de erro, como o StatusDot de uma tarefa que falhou. Tones não a inclui, pois a Variant Destructive já confere essa aparência a um controle.

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted é a cor de texto mais discreta do tema, em cada esquema visual, claro e escuro. Ela se destina a texto e tipografia e não fornece um destaque para controles.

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

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNotification` com qualquer um dos nomes acima.
