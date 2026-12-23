---
title: "Grupo de trabalho"
description: "Um grupo de trabalho recolhe uma sequência de chamadas de ferramentas em uma única linha, como Executou 2 comandos e leu 2 arquivos, e pode ser aberto para exibi-las. Enquanto o trabalho está em execução, a linha cintila."
slug: "experimental/fluidui/reference/components/work-group"
sourcePath: "experimental/fluidui/reference/components/work-group.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/work-group-dark.webp?theme=dark" alt="Um grupo de trabalho recolhido com o texto Executou 2 comandos e leu 2 arquivos, acima de um grupo aberto em execução que mostra uma Leitura concluída e um go test em execução" width="794" height="222">
<img src="/assets/fluidui/reference/work-group-light.webp?theme=light" alt="Um grupo de trabalho recolhido com o texto Executou 2 comandos e leu 2 arquivos, acima de um grupo aberto em execução que mostra uma Leitura concluída e um go test em execução" width="794" height="222">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que você pode colocar
em qualquer lugar da árvore de uma janela que aceite um.

```go
func workGroupExample() fluidui.Element {
	step := func(id, name, summary string) fluidui.Element {
		return fluidui.NewToolCall(fluidui.ToolCallProps{Name: name, Summary: summary, Status: fluidui.ToolCallSucceeded, Quiet: true}).ID(id)
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewWorkGroup(fluidui.WorkGroupProps{Summary: "Ran 2 commands and read 2 files"},
			step("d1", "Read", "config.go"), step("d2", "Read", "config_test.go"),
			step("d3", "Bash", "go test ./..."), step("d4", "Bash", "go vet ./...")),
		fluidui.NewWorkGroup(fluidui.WorkGroupProps{Summary: "Running go test ./...", Active: true, Open: true},
			step("l1", "Read", "main.go"),
			fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...", Status: fluidui.ToolCallRunning, Quiet: true})))
}
```

## API

### NewWorkGroup

```go
func NewWorkGroup(props WorkGroupProps, entries ...Element) Element
```

NewWorkGroup recolhe entradas — etapas de um agente, como linhas ToolCall — sob um resumo de uma linha e um chevron. O ponteiro, Enter e Espaço abrem o grupo para listá-las. Um grupo com uma única entrada não tem nada para recolher, portanto exibe apenas essa entrada; a linha de resumo aparece quando uma segunda entrada é adicionada. Append adiciona entradas conforme o agente trabalha. Use Into para acessar seu \*WorkGroup:

	var work *fluidui.WorkGroup
	fluidui.NewWorkGroup(fluidui.WorkGroupProps{Summary: "Running go test", Active: true}, read, test).Into(&work)
	// when the run ends
	work.SetActive(false)
	work.SetSummary("Ran 1 command and read 1 file")

### WorkGroupProps

```go
type WorkGroupProps struct {
	Summary              string
	Active, Failed, Open bool
	OnOpenChange         func(bool)
}
```

WorkGroupProps configura um WorkGroup. Summary é a linha que representa as entradas recolhidas, como "Executou 3 comandos e leu 2 arquivos" quando elas terminam, ou a etapa em andamento, como "Executando go test", enquanto Active estiver habilitado. Active faz uma cintilação percorrer o resumo. Failed colore o resumo como um erro quando a etapa mais recente do grupo falha. Open faz com que ele seja iniciado aberto. OnOpenChange é chamado quando o usuário o abre ou fecha.

### WorkGroup

```go
type WorkGroup struct {
	// contains filtered or unexported fields
}
```

WorkGroup recolhe as etapas consecutivas de um agente, geralmente linhas ToolCall, sob uma única linha discreta, para que uma sequência longa seja apresentada como poucas frases.

#### Métodos

```go
func (g *WorkGroup) Active() bool
```

Active informa se o grupo exibe trabalho em andamento.

```go
func (g *WorkGroup) Append(entries ...Element) error
```

Append adiciona entradas ao final do grupo conforme o agente executa mais etapas.

```go
func (g *WorkGroup) Len() int
```

Len informa quantas entradas o grupo contém.

```go
func (g *WorkGroup) Open() bool
```

Open informa se o grupo lista suas entradas. Um grupo com uma única entrada sempre a exibe.

```go
func (g *WorkGroup) Root() *Widget
```

Root retorna o widget recolhível do grupo.

```go
func (g *WorkGroup) SetActive(active bool)
```

SetActive inicia ou interrompe a cintilação no resumo. Um grupo inativo não solicita nenhum quadro.

```go
func (g *WorkGroup) SetFailed(failed bool)
```

SetFailed colore o resumo como um erro ou restaura sua cor.

```go
func (g *WorkGroup) SetOpen(open bool)
```

SetOpen abre ou fecha o grupo como o usuário faria, de modo que OnOpenChange seja chamado.

```go
func (g *WorkGroup) SetSummary(summary string)
```

SetSummary substitui a linha de resumo.

```go
func (g *WorkGroup) Summary() string
```

Summary retorna a linha que representa as entradas recolhidas.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewWorkGroup` com qualquer nome acima.
