---
title: "Ponto de status"
description: "Um ponto de status é um pequeno ponto colorido que indica se algo está em execução, funcionando corretamente, apresentando falha ou offline. Seu Label nomeia o estado para leitores de tela e aparece como uma dica de ferramenta, pois apenas a cor não é suficiente."
slug: "experimental/fluidui/reference/components/status-dot"
sourcePath: "experimental/fluidui/reference/components/status-dot.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/status-dot-dark.webp?theme=dark" alt="Quatro linhas, cada uma com um ponto colorido e um rótulo: um ponto âmbar para Compilação em execução, verde para Testes aprovados, vermelho para Falha na implantação e cinza para Agente offline" width="191" height="191">
<img src="/assets/fluidui/reference/status-dot-light.webp?theme=light" alt="Quatro linhas, cada uma com um ponto colorido e um rótulo: um ponto âmbar para Compilação em execução, verde para Testes aprovados, vermelho para Falha na implantação e cinza para Agente offline" width="191" height="191">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir
em qualquer lugar da árvore de uma janela que aceite um.

```go
func statusDotExample() fluidui.Element {
	dot := func(id string, props fluidui.StatusDotProps, label string) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewStatusDot(props).ID(id), fluidui.NewText(label, fluidui.TextProps{}).ID(id+"-label")).ID(id + "-row")
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 10},
		dot("running", fluidui.StatusDotProps{Tone: fluidui.ToneWarning, Pulse: true, Label: "Running"}, "Build running"),
		dot("passed", fluidui.StatusDotProps{Tone: fluidui.ToneSuccess, Label: "Passed"}, "Tests passed"),
		dot("failed", fluidui.StatusDotProps{Tone: fluidui.ToneDestructive, Label: "Failed"}, "Deploy failed"),
		dot("offline", fluidui.StatusDotProps{Tone: fluidui.ToneMuted, Label: "Offline"}, "Agent offline"))
}
```

## API

### NewStatusDot

```go
func NewStatusDot(props StatusDotProps) Element
```

NewStatusDot é um indicador redondo de 8px, colorido por props.Tone. Ele se centraliza transversalmente em uma linha, ao lado do texto que qualifica. Use Into para acessar seu \*StatusDot.

	var agent *fluidui.StatusDot
	fluidui.FlexRow(
		fluidui.NewStatusDot(fluidui.StatusDotProps{Tone: fluidui.ToneWarning, Pulse: true, Label: "Running"}).Into(&agent),
		fluidui.Text("Claude Code"),
	).Gap(8)
	// when it finishes
	agent.SetPulse(false)
	agent.SetTone(fluidui.ToneSuccess)

### StatusDotProps

```go
type StatusDotProps struct {
	Tone Tone
	// Pulse fades the dot in and out, for something in progress. With
	// reduced motion the dot stays solid.
	Pulse bool
	Label string
}
```

StatusDotProps configura um StatusDot. Tone define sua cor: ToneWarning com Pulse para um agente em execução, ToneSuccess para um agente ocioso, ToneDestructive para um erro e ToneMuted para offline. ToneNone também usa a cor atenuada. Label descreve o significado do ponto, que não é exibido pelo próprio ponto: é o nome acessível e a dica de ferramenta. Um ponto sem Label é decorativo.

### Tone

```go
type Tone string
```

Tone é uma cor nomeada para um componente, independentemente de sua Variant: um selo Success, um alerta Warning, um controle de alternância Purple ou texto Muted. Cada tom tem um valor claro e outro escuro, escolhidos no tema ativo. Use Element.Color para definir sua própria cor.

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive é a cor destrutiva do tema, a mesma de um botão Destructive, em cada aparência, clara e escura. Ela representa um estado de erro, como o StatusDot de uma tarefa que falhou. Tones não a inclui, pois a Variant Destructive já confere essa aparência a um controle.

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted é a cor de texto mais discreta do tema, em cada aparência, clara e escura. Destina-se a textos e tipografia e não oferece uma cor de destaque para controles.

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

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewStatusDot` com qualquer um dos nomes acima.
