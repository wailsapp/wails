---
title: "Cartão de plano"
description: "Um cartão de plano mostra, em Markdown, o plano proposto por um agente antes de começar. Um menu no cabeçalho reúne ações relacionadas ao plano, e os botões no rodapé permitem que o usuário continue planejando ou prossiga."
slug: "experimental/fluidui/reference/components/plan-card"
sourcePath: "experimental/fluidui/reference/components/plan-card.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/plan-card-dark.webp?theme=dark" alt="Um cartão de plano com um título, três etapas numeradas, um botão de menu no cabeçalho, os botões Continuar planejando e Implementar plano e, abaixo, uma linha de status" width="828" height="362">
<img src="/assets/fluidui/reference/plan-card-light.webp?theme=light" alt="Um cartão de plano com um título, três etapas numeradas, um botão de menu no cabeçalho, os botões Continuar planejando e Implementar plano e, abaixo, uma linha de status" width="828" height="362">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir
em qualquer lugar da árvore de uma janela que aceite esse tipo.

```go
func planCardExample() fluidui.Element {
	status := fluidui.NewText("Choose what happens to the plan", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPlanCard(fluidui.PlanCardProps{
			Text:    "# Apply config defaults before decoding\n\n1. Move `applyDefaults` ahead of `json.Unmarshal` in `LoadConfig`.\n2. Add a test for an empty path.\n3. Run `go test ./pkg/config/...`.",
			Actions: []fluidui.SelectOption{{Value: "copy", Label: "Copy to clipboard"}},
			Buttons: []fluidui.PlanAction{
				{Value: "keep", Label: "Keep planning"},
				{Value: "implement", Label: "Implement plan", Primary: true},
			},
			OnAction: func(value string) { status.Widget.Text = "Chose: " + value },
		}).ID("plan"),
		status)
}
```

## API

### NewPlanCard

```go
func NewPlanCard(props PlanCardProps) Element
```

NewPlanCard é um cartão que contém um plano escrito em Markdown. Seu cabeçalho tem um selo "Plano" e um título: o primeiro cabeçalho do plano, que é então omitido do corpo, ou "Plano proposto" quando não há nenhum. Um plano longo, com mais de 20 linhas ou 900 caracteres, começa recolhido nas dez primeiras linhas, com um efeito de esmaecimento em direção ao cartão e um botão "Expandir plano" abaixo para exibi-lo por completo; o botão "Recolher plano" volta a recolhê-lo. O corpo pode ser selecionado e copiado, e seus links e tabelas funcionam como em qualquer MarkdownView. Use Into para acessar seu \*PlanCard:

	var plan *fluidui.PlanCard
	fluidui.NewPlanCard(fluidui.PlanCardProps{
		Text:    proposal,
		Actions: []fluidui.SelectOption{{Value: "copy", Label: "Copy to clipboard"}},
		Buttons: []fluidui.PlanAction{{Value: "implement", Label: "Implement plan", Primary: true}, {Value: "revise", Label: "Keep planning"}},
		OnAction: func(value string) {
			if value == "copy" {
				_ = view.Clipboard.WriteText(plan.Text())
			}
		},
	}).Into(&plan)

### PlanCardProps

```go
type PlanCardProps struct {
	Text     string
	Actions  []SelectOption
	Buttons  []PlanAction
	Expanded bool
	OnAction func(value string)
}
```

PlanCardProps configura um PlanCard. Text é o plano em Markdown, como o plano proposto por um agente antes de começar o trabalho. Actions preenche um menu "⋯" no cabeçalho do cartão com ações relacionadas ao plano, como copiá-lo. Buttons ficam no rodapé e indicam o que fazer em seguida, como "Implementar plano" e "Continuar planejando". OnAction recebe o Value do item de menu ou botão escolhido pelo usuário. Expanded faz com que um plano longo seja inicialmente exibido por completo.

### PlanAction

```go
type PlanAction struct {
	Value, Label string
	Primary      bool
}
```

PlanAction é um botão no rodapé de um PlanCard, como "Implementar plano". Value é o valor recebido por OnAction, e Label é o texto exibido ao usuário; ambos são obrigatórios. Primary o renderiza como o botão padrão para a ação escolhida pela maioria das pessoas.

### PlanCard

```go
type PlanCard struct {
	// contains filtered or unexported fields
}
```

PlanCard é um plano proposto por um agente, apresentado como um cartão em sua linha do tempo: um título, o plano em Markdown e as ações que o usuário pode executar nele.

#### Métodos

```go
func (p *PlanCard) Expanded() bool
```

Expanded informa se o plano inteiro está sendo exibido. Um plano curto é sempre exibido por completo.

```go
func (p *PlanCard) Long() bool
```

Long informa se o plano é longo o suficiente para ser recolhido.

```go
func (p *PlanCard) Root() *Widget
```

Root retorna o cartão.

```go
func (p *PlanCard) SetExpanded(expanded bool)
```

SetExpanded exibe o plano inteiro ou recolhe um plano longo para mostrar apenas suas primeiras linhas.

```go
func (p *PlanCard) SetText(text string)
```

SetText substitui o plano conforme um plano transmitido cresce ou uma versão revisada chega. Um plano que se torna longo é recolhido, a menos que o usuário o tenha expandido.

```go
func (p *PlanCard) Text() string
```

Text retorna o plano conforme fornecido, incluindo o título.

```go
func (p *PlanCard) Title() string
```

Title retorna o título do plano: seu primeiro cabeçalho ou "Plano proposto".

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPlanCard` com qualquer um dos nomes acima.
