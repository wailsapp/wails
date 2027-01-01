---
title: "Solicitação de aprovação"
description: "Uma solicitação de aprovação pede ao usuário que permita algo que um agente deseja fazer, como executar um comando, alterar um arquivo ou usar uma permissão. Ela mostra todos os detalhes e o motivo e oferece as opções Recusar, Aprovar e, em um menu, Sempre permitir nesta sessão."
slug: "experimental/fluidui/reference/components/approval-request"
sourcePath: "experimental/fluidui/reference/components/approval-request.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/approval-request-dark.webp?theme=dark" alt="Um cartão de aprovação para um comando, mostrando o comando go test em fonte monoespaçada, o motivo e uma linha Aguardando aprovação com os botões Recusar e Aprovar e um menu Mais, além de uma linha de status abaixo" width="828" height="217">
<img src="/assets/fluidui/reference/approval-request-light.webp?theme=light" alt="Um cartão de aprovação para um comando, mostrando o comando go test em fonte monoespaçada, o motivo e uma linha Aguardando aprovação com os botões Recusar e Aprovar e um menu Mais, além de uma linha de status abaixo" width="828" height="217">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que pode ser inserido
em qualquer lugar da árvore de uma janela que aceite esse valor.

```go
func approvalRequestExample() fluidui.Element {
	status := fluidui.NewText("Waiting for a decision", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewApprovalRequest(fluidui.ApprovalRequestProps{
			Kind:           fluidui.ApprovalCommand,
			Detail:         "go test ./pkg/config/... -run TestParseConfig -count=1",
			DetailLanguage: syntax.Shell,
			Reason:         "Run the config tests after the change",
			OnDecide:       func(value string) { status.Widget.Text = "Decision: " + value },
		}),
		status)
}
```

## API

### NewApprovalRequest

```go
func NewApprovalRequest(props ApprovalRequestProps) Element
```

NewApprovalRequest é um cartão na linha do tempo de um agente que pede ao usuário que permita algo: o ícone do tipo ao lado de Detail, que quebra linhas, permite rolagem ao ultrapassar uma altura limitada e pode ser selecionado e copiado; depois, App e Reason; e uma linha de status com o texto "Aguardando aprovação" e as respostas como botões compactos. Um leve tom de aviso o diferencia das chamadas de ferramentas ao redor.

Escolher uma resposta com o ponteiro, Enter ou Espaço coloca a solicitação em estado ocupado, para que ela não possa ser respondida duas vezes, e chama OnDecide. Depois que o agente recebe a resposta, SetDecision conclui o cartão: os botões desaparecem e a linha de status mostra o resultado, como "Aprovado". Se o envio da resposta falhar, SetBusy(false) permite que o usuário escolha novamente. Use Into para acessar seu \*ApprovalRequest:

	var request *fluidui.ApprovalRequest
	fluidui.NewApprovalRequest(fluidui.ApprovalRequestProps{
		Kind: fluidui.ApprovalCommand, Detail: "rm -rf ./build", DetailLanguage: syntax.Shell,
		Reason: "Clean the build folder before rebuilding",
		OnDecide: func(value string) {
			go func() {
				err := agent.Respond(id, value)
				view.Post(func() { // back on the UI thread
					if err != nil {
						request.SetBusy(false)
						return
					}
					request.SetDecision(value, "")
				})
			}()
		},
	}).Into(&request)

### ApprovalRequestProps

```go
type ApprovalRequestProps struct {
	Kind           ApprovalKind
	Detail         string
	DetailLanguage syntax.Language
	App, Reason    string
	Options        []ApprovalOption
	OnDecide       func(value string)
}
```

ApprovalRequestProps configura um ApprovalRequest. Detail representa o que o agente deseja fazer: o comando, o caminho ou a solicitação, exibido por completo em fonte monoespaçada e realçado conforme DetailLanguage, como syntax.Shell para um comando. App identifica o programa ou a ferramenta que está fazendo a solicitação, e Reason é a explicação do agente; cada um só é exibido quando definido. Options contém as respostas e, quando é nil, usa Recusar, "Sempre permitir nesta sessão" e Aprovar. OnDecide recebe o Value da resposta escolhida pelo usuário.

### ApprovalKind

```go
type ApprovalKind string
```

ApprovalKind indica para que um agente solicita permissão. Ele determina o ícone da solicitação e o nome usado pelas tecnologias assistivas.

```go
const (
	// ApprovalCommand asks to run a command. Its Detail is the command line.
	ApprovalCommand ApprovalKind = "command"
	// ApprovalFileChange asks to write a file. Its Detail is the path or a patch.
	ApprovalFileChange ApprovalKind = "file-change"
	// ApprovalFileRead asks to read a file. Its Detail is the path.
	ApprovalFileRead ApprovalKind = "file-read"
	// ApprovalPermission asks for anything else, such as access to a tool.
	ApprovalPermission ApprovalKind = "permission"
)
```

O tipo vazio é ApprovalPermission, uma solicitação geral.

### ApprovalOption

```go
type ApprovalOption struct {
	Value, Label string
	Primary      bool
	Warning      string
}
```

ApprovalOption é uma das respostas a um ApprovalRequest. Value é o que OnDecide recebe, e Label é o texto exibido ao usuário; ambos são obrigatórios, e cada Value é usado uma única vez. Primary marca a resposta escolhida pela maioria das pessoas, geralmente Aprovar: ela é exibida como o botão padrão, e no máximo uma opção pode ser primária. Warning explica um risco, como "Permite todos os comandos até você sair": a opção exibe um sinal de aviso e o texto como dica e descrição acessível.

Uma opção cujo Value seja "decline", "deny", "reject" ou "cancel" é uma recusa. As recusas e a opção primária aparecem como botões na linha de status da solicitação; quando há mais de duas opções, as demais são listadas em Mais. Uma solicitação recusada é concluída com um X.

### ApprovalRequest

```go
type ApprovalRequest struct {
	// contains filtered or unexported fields
}
```

ApprovalRequest representa um agente solicitando permissão diretamente em sua linha do tempo: o que ele deseja fazer e as respostas que o usuário pode fornecer.

#### Métodos

```go
func (a *ApprovalRequest) Busy() bool
```

Busy informa se uma resposta está sendo enviada e, portanto, os botões estão desativados.

```go
func (a *ApprovalRequest) Decision() string
```

Decision retorna o valor com o qual a solicitação foi concluída ou "" enquanto ela aguarda.

```go
func (a *ApprovalRequest) Kind() ApprovalKind
```

Kind retorna para que a solicitação pede permissão.

```go
func (a *ApprovalRequest) Root() *Widget
```

Root retorna o cartão da solicitação.

```go
func (a *ApprovalRequest) SetBusy(busy bool)
```

SetBusy desativa as respostas enquanto uma delas está sendo enviada e exibe um indicador de progresso no lugar do escudo. Ao fazer uma escolha, a própria solicitação entra em estado ocupado; se o envio de uma resposta falhar, SetBusy(false) permite que o usuário escolha novamente.

```go
func (a *ApprovalRequest) SetDecision(value, label string)
```

SetDecision conclui a solicitação com uma resposta: os botões desaparecem, e a linha de status mostra label ao lado de uma marca de seleção ou de um X, em caso de recusa (consulte ApprovalOption). Para as respostas padrão, um label vazio exibe "Aprovado", "Recusado" ou "Sempre permitido nesta sessão"; nos demais casos, exibe o label da opção escolhida. A solicitação não precisa ter sido respondida aqui: uma resposta fornecida em um compositor ou restaurada do histórico a conclui da mesma forma. SetDecision("", "") faz com que ela volte a aguardar. Se o foco do teclado estiver em um botão que desaparece, ele será movido para os detalhes.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewApprovalRequest` com qualquer um dos nomes acima.
