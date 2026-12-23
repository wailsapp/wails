---
title: "Chamada de ferramenta"
description: "Uma chamada de ferramenta corresponde a uma linha do trabalho de um agente: o nome da ferramenta, um resumo em uma linha e um status. Ao abri-la, são exibidas a entrada e a saída, coloridas conforme o conteúdo: JSON, diff ou código."
slug: "experimental/fluidui/reference/components/tool-call"
sourcePath: "experimental/fluidui/reference/components/tool-call.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tool-call-dark.webp?theme=dark" alt="Quatro linhas de chamadas de ferramenta: uma leitura concluída, uma edição aberta com um diff colorido, uma linha Bash em execução e uma linha Bash com falha" width="828" height="488">
<img src="/assets/fluidui/reference/tool-call-light.webp?theme=light" alt="Quatro linhas de chamadas de ferramenta: uma leitura concluída, uma edição aberta com um diff colorido, uma linha Bash em execução e uma linha Bash com falha" width="828" height="488">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que você pode inserir
em qualquer lugar da árvore de uma janela que aceite esse elemento.

```go
func toolCallExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Read", Summary: "pkg/config/config.go", Status: fluidui.ToolCallSucceeded}),
		fluidui.NewToolCall(fluidui.ToolCallProps{
			Name: "Edit", Summary: "config.go, +2 -1", Status: fluidui.ToolCallSucceeded, Open: true,
			Output:         "@@ -10,3 +10,4 @@\n-\tcfg, err := load(path)\n+\tcfg := defaults()\n+\terr := load(path, &cfg)\n \treturn cfg, err",
			OutputLanguage: syntax.Diff,
		}).ID("edit"),
		fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...", Status: fluidui.ToolCallRunning}),
		fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go vet ./...", Status: fluidui.ToolCallFailed}))
}
```

## API

### NewToolCall

```go
func NewToolCall(props ToolCallProps) Element
```

NewToolCall é uma linha para uma chamada de ferramenta de um agente. Quando fechada, ocupa uma linha: um indicador giratório enquanto a chamada está em execução e uma marca de verificação ou um X após ela ser concluída com êxito ou falhar, o nome da ferramenta em fonte monoespaçada, o resumo em tom discreto e uma divisa. O ponteiro, Enter e Espaço abrem a linha para mostrar Entrada e Saída em blocos monoespaçados somente leitura, que permitem rolagem quando ultrapassam uma altura limitada. A saída de uma chamada com falha é enquadrada com a cor destrutiva. BindOpen abre e fecha a linha, e BindEnabled a desabilita. Use Into para acessar seu \*ToolCall:

	var call *fluidui.ToolCall
	fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...",
		Input: `{"command": "go test ./..."}`, InputLanguage: syntax.JSON}).Into(&call)
	// when the result arrives
	call.SetOutput(result)
	call.SetStatus(fluidui.ToolCallSucceeded)

### ToolCallProps

```go
type ToolCallProps struct {
	Name, Summary                 string
	Status                        ToolCallStatus
	Input, Output                 string
	InputLanguage, OutputLanguage syntax.Language
	Open, Quiet                   bool
	OnOpenChange                  func(bool)
}
```

ToolCallProps configura um ToolCall. Name é a ferramenta, como Bash ou Edit, e é obrigatório. Summary é um resumo desta chamada em uma linha, como o comando ou o arquivo, truncado para caber. Input e Output são exibidos quando a linha está aberta, cada um somente quando contém texto, com realce em InputLanguage e OutputLanguage: syntax.JSON para argumentos e syntax.Diff para uma edição. Open faz com que a linha comece aberta. OnOpenChange é chamado quando o usuário abre ou fecha a linha. Quiet remove o cartão de uma linha fechada, mantendo a linha e seu efeito ao passar o ponteiro, para linhas do tempo com muitas chamadas; uma linha aberta permanece enquadrada em ambos os casos.

### ToolCallStatus

```go
type ToolCallStatus string
```

ToolCallStatus indica o estágio em que se encontra a chamada de ferramenta de um agente.

```go
const (
	ToolCallRunning   ToolCallStatus = "running"
	ToolCallSucceeded ToolCallStatus = "succeeded"
	ToolCallFailed    ToolCallStatus = "failed"
)
```

O status vazio corresponde a ToolCallRunning: uma chamada permanece em execução até reportar seu resultado.

### ToolCall

```go
type ToolCall struct {
	// contains filtered or unexported fields
}
```

ToolCall representa uma chamada de ferramenta na linha do tempo de um agente: uma linha compacta que se abre para mostrar o que entrou e o que saiu.

#### Métodos

```go
func (c *ToolCall) Open() bool
```

Open informa se a linha está aberta.

```go
func (c *ToolCall) Output() string
```

Output retorna a saída da chamada.

```go
func (c *ToolCall) Root() *Widget
```

Root retorna o widget recolhível da linha.

```go
func (c *ToolCall) SetOpen(open bool)
```

SetOpen abre ou fecha a linha, como o usuário faria, de modo que OnOpenChange seja chamado.

```go
func (c *ToolCall) SetOutput(output string)
```

SetOutput substitui a saída, que aparece assim que contém texto, à medida que um resultado é recebido por streaming. A posição de rolagem do leitor é preservada.

```go
func (c *ToolCall) SetStatus(status ToolCallStatus)
```

SetStatus altera o ícone de status e o nome acessível. Um status desconhecido é ignorado.

```go
func (c *ToolCall) SetSummary(summary string)
```

SetSummary substitui o resumo de uma linha, como "3 arquivos alterados" após a conclusão de uma chamada.

```go
func (c *ToolCall) Status() ToolCallStatus
```

Status retorna o estágio em que se encontra a chamada.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToolCall` com qualquer um dos nomes acima.
