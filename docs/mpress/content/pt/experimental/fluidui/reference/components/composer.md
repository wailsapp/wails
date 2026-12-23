---
title: "Composer"
description: "Um composer é a caixa na qual o usuário digita uma mensagem. Enter envia, Shift+Enter inicia uma nova linha, e a caixa pode exibir uma dica, um estado de ocupado e um estado desabilitado. Ela não mantém histórico nem inicia nenhum transporte."
slug: "experimental/fluidui/reference/components/composer"
sourcePath: "experimental/fluidui/reference/components/composer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/composer-dark.webp?theme=dark" alt="Uma caixa de mensagem com o texto de espaço reservado Escreva uma resposta, uma dica sobre Enter e Shift+Enter e um botão Enviar, com uma linha de status abaixo" width="828" height="236">
<img src="/assets/fluidui/reference/composer-light.webp?theme=light" alt="Uma caixa de mensagem com o texto de espaço reservado Escreva uma resposta, uma dica sobre Enter e Shift+Enter e um botão Enviar, com uma linha de status abaixo" width="828" height="236">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir
em qualquer lugar da árvore de uma janela que aceite esse tipo.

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

NewComposer cria um composer. Os IDs gerados são "\<id>::input", "\<id>::submit" e "\<id>::hint". Use Into para acessar seu \*Composer.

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

ComposerProps configura um composer de mensagens multilinha. Value é o rascunho inicial. Disabled desabilita a edição e o envio; Busy mantém o rascunho editável, mas desabilita o envio e marca a ação de envio como ocupada.

Enter envia, Shift+Enter insere uma nova linha, e OnKey pode capturar outras teclas antes desses comportamentos padrão. OnSubmit recebe o rascunho sem os espaços em branco no início e no fim e não é chamado para composers vazios ou indisponíveis. O componente não limpa o rascunho nem inicia nenhum transporte.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewComposer` usando qualquer um dos nomes acima.
