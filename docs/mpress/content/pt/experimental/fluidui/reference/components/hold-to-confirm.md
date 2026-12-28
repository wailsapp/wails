---
title: "Manter pressionado para confirmar"
description: "Um botão de confirmação por pressão prolongada protege uma ação destrutiva: o usuário precisa mantê-lo pressionado, com o ponteiro ou com Enter ou Espaço, até que o preenchimento de progresso seja concluído. Soltar antes disso cancela a ação."
slug: "experimental/fluidui/reference/components/hold-to-confirm"
sourcePath: "experimental/fluidui/reference/components/hold-to-confirm.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/hold-to-confirm-dark.webp?theme=dark" alt="Um botão vermelho Excluir projeto acima de uma linha com o texto Mantenha pressionado para excluir" width="263" height="137">
<img src="/assets/fluidui/reference/hold-to-confirm-light.webp?theme=light" alt="Um botão vermelho Excluir projeto acima de uma linha com o texto Mantenha pressionado para excluir" width="263" height="137">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode colocar em qualquer lugar da árvore de uma janela que aceite esse tipo de elemento.

```go
func holdToConfirmExample() fluidui.Element {
	status := fluidui.NewText("Press and hold to delete", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewHoldToConfirm("Delete project", fluidui.HoldToConfirmProps{
			Variant:   fluidui.Destructive,
			Duration:  1500 * time.Millisecond,
			OnConfirm: func() { status.Widget.Text = "Project deleted" },
			OnCancel:  func() { status.Widget.Text = "Released too soon, nothing deleted" },
		}),
		status)
}
```

## API

### NewHoldToConfirm

```go
func NewHoldToConfirm(text string, props HoldToConfirmProps) Element
```

NewHoldToConfirm cria um botão compacto com comportamento de confirmação por pressão prolongada. O botão mantém o texto visível como nome acessível e adiciona instruções para ativação por ponteiro, teclado e tecnologia assistiva.

O estado gerado é interno; monte Element uma vez e chame os métodos do controlador na goroutine da interface do usuário. Use Into para acessar seu \*HoldToConfirm.

### HoldToConfirmProps

```go
type HoldToConfirmProps struct {
	Variant     Variant
	Disabled    bool
	Duration    time.Duration
	Description string
	OnConfirm   func()
	OnCancel    func()
}
```

HoldToConfirmProps configura uma ação destrutiva ou de alto impacto que só é concluída após uma pressão prolongada.

Por padrão, Duration é de 1.5s. Zero ou um valor negativo seleciona o padrão; uma duração positiva é usada exatamente como fornecida. OnConfirm é executado uma vez por pressão prolongada após o término da duração. OnCancel é executado uma vez se o ponteiro for solto ou sair do controle, se a tecla correspondente for solta, se o foco mudar ou se o controle for desabilitado, ocultado ou entrar em estado de carregamento antes da conclusão.

Description substitui a descrição acessível. A descrição gerada explica tanto a duração da pressão quanto o comportamento de cancelamento.

### HoldToConfirm

```go
type HoldToConfirm struct {
	// contains filtered or unexported fields
}
```

HoldToConfirm é uma ação retida. Element a monta; Progress e Holding expõem o estado em tempo real para aplicativos e testes. As pressões por ponteiro e teclado usam o mesmo relógio UI.AnimationTime, portanto ambas são concluídas exatamente na duração configurada.

Ponteiro: mantenha pressionado dentro do controle; sair dos limites ou soltar antes do tempo cancela. Teclado: coloque o foco no controle e mantenha Enter ou Espaço pressionado; soltar a tecla correspondente cancela. A perda de foco, a desabilitação e ancestrais ocultos também cancelam.

Enquanto o botão é mantido pressionado, o feedback visual o preenche da esquerda para a direita e mostra a porcentagem decorrida. Com UI.ReducedMotion, o preenchimento avança em incrementos de um oitavo, em vez de se mover continuamente, mas a duração da pressão e o limite de conclusão permanecem inalterados. Um breve estado "Cancelado" é exibido após cada pressão cancelada. A ativação assistiva inicia o mesmo temporizador de pressão, em vez de ignorá-lo.

#### Métodos

```go
func (h *HoldToConfirm) Holding() bool
```

Holding informa se uma pressão por ponteiro ou teclado está ativa no momento.

```go
func (h *HoldToConfirm) Progress() float64
```

Progress retorna a fração atual da pressão no intervalo \[0, 1]. Ela chega a um quando a ação é confirmada e retorna a zero após a liberação ou o cancelamento.

```go
func (h *HoldToConfirm) Root() *Widget
```

Root retorna o widget de botão retido.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoldToConfirm` com qualquer um dos nomes acima.
