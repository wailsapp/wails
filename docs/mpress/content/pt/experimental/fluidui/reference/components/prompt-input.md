---
title: "Entrada de prompt"
description: "Uma entrada de prompt é o compositor de um chat com um agente. Ela cresce conforme o usuário digita, pode incluir um rodapé para dicas ou um seletor de modelo e, enquanto o agente trabalha, seu botão Enviar se transforma em Parar."
slug: "experimental/fluidui/reference/components/prompt-input"
sourcePath: "experimental/fluidui/reference/components/prompt-input.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/prompt-input-dark.webp?theme=dark" alt="Uma caixa de prompt de várias linhas com o texto de espaço reservado Peça ao assistente para alterar algo, uma dica no rodapé e um botão Enviar, com uma linha de status abaixo" width="828" height="237">
<img src="/assets/fluidui/reference/prompt-input-light.webp?theme=light" alt="Uma caixa de prompt de várias linhas com o texto de espaço reservado Peça ao assistente para alterar algo, uma dica no rodapé e um botão Enviar, com uma linha de status abaixo" width="828" height="237">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode colocar em qualquer lugar em que a árvore de uma janela aceite um.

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

NewPromptInput é um compositor de chat: um campo emoldurado que cresce com seu texto, acima de uma linha de elementos Footer e de um botão Enviar, ou Parar quando Busy. BindValue vincula o texto do campo da mesma forma que o de um Textarea, e BindEnabled habilita o compositor inteiro. Use Into para acessar seu \*PromptInput:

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

PromptInputProps configura um PromptInput, o compositor de um chat com um agente. Value é o rascunho inicial, e Placeholder é exibido enquanto o campo está vazio. SubmitLabel e StopLabel definem os nomes dos botões, por padrão "Enviar" e "Parar". MinRows e MaxRows limitam a altura do campo a 2 e 10 linhas por padrão: ele cresce conforme o conteúdo é digitado e depois passa a rolar.

Enter envia, e Shift+Enter inicia uma nova linha. O envio exige texto que não seja apenas espaço em branco, um compositor que não esteja Busy nem desabilitado e nenhuma composição de método de entrada em andamento; assim, um Enter que confirma uma composição apenas a confirma. No envio, o campo é limpo, e OnSubmit recebe o texto sem os espaços em branco ao redor. Enquanto Busy, o botão Enviar dá lugar a Parar, que chama OnStop; o rascunho ainda pode ser editado. OnChange é chamado a cada alteração no texto, inclusive quando ele é limpo no envio. Footer é uma linha de elementos à esquerda dos botões, destinada a dicas ou a um seletor de modelo.

### UI.AddPromptInput

```go
func (ui *UI) AddPromptInput(id string, props PromptInputProps) (*PromptInput, error)
```

AddPromptInput equivale a NewPromptInput seguido de AddTree.

### PromptInput

```go
type PromptInput struct {
	// contains filtered or unexported fields
}
```

PromptInput é um compositor de várias linhas com botões Enviar e Parar. Ele usa a área de texto do toolkit para edição, portanto seleção, área de transferência, desfazer e métodos de entrada funcionam como em qualquer campo de texto.

#### Métodos

```go
func (p *PromptInput) Busy() bool
```

Busy informa se o agente está trabalhando, para que Parar seja exibido no lugar de Enviar.

```go
func (p *PromptInput) Focus() error
```

Focus coloca o foco do teclado no campo, com o cursor de inserção após o rascunho, a menos que o campo já estivesse com o foco do teclado.

```go
func (p *PromptInput) Root() *Widget
```

Root retorna a moldura do compositor.

```go
func (p *PromptInput) SetBusy(busy bool)
```

SetBusy exibe Parar no lugar de Enviar enquanto o agente trabalha e reverte a exibição depois. Se o foco do teclado estiver no botão que desaparece, ele será movido para Parar ou, na reversão, de volta para o campo.

```go
func (p *PromptInput) SetValue(value string)
```

SetValue substitui o rascunho e posiciona o cursor de inserção no final. OnChange é chamado, e uma Ref vinculada é atualizada.

```go
func (p *PromptInput) Submit() bool
```

Submit faz o mesmo que Enter: a menos que o compositor esteja Busy, desabilitado ou vazio, ele limpa o campo e chama OnSubmit com o texto sem os espaços em branco ao redor. O método informa se realizou o envio.

```go
func (p *PromptInput) Value() string
```

Value retorna o rascunho como foi digitado, incluindo os espaços em branco ao redor.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPromptInput` com qualquer um dos nomes acima.
