---
title: "Grafo de forças"
description: "Um grafo de forças representa um grafo de relacionamentos. Os nós se repelem e as arestas se atraem até que o layout se estabilize. O usuário pode arrastar para deslocar a visualização, rolar para aplicar zoom e selecionar um nó, e cada grupo recebe suas próprias cores."
slug: "experimental/fluidui/reference/components/force-graph"
sourcePath: "experimental/fluidui/reference/components/force-graph.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/force-graph-dark.webp?theme=dark" alt="Um grafo de sete pacotes Go representados por círculos coloridos unidos por linhas, com o pacote server selecionado e uma linha abaixo indicando seu nome" width="828" height="516">
<img src="/assets/fluidui/reference/force-graph-light.webp?theme=light" alt="Um grafo de sete pacotes Go representados por círculos coloridos unidos por linhas, com o pacote server selecionado e uma linha abaixo indicando seu nome" width="828" height="516">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que pode ser inserido em qualquer lugar em que a árvore de uma janela aceite um.

```go
func forceGraphExample() fluidui.Element {
	status := fluidui.NewText("Choose a package", fluidui.TextProps{})
	graph := fluidui.NewForceGraph("packages", fluidui.ForceGraphProps{
		Label: "Package dependencies",
		Nodes: []fluidui.ForceGraphNode{
			{ID: "app", Label: "app", Group: "main"},
			{ID: "server", Label: "server", Group: "services"},
			{ID: "store", Label: "store", Group: "services"},
			{ID: "auth", Label: "auth", Group: "services"},
			{ID: "log", Label: "log", Group: "libraries"},
			{ID: "config", Label: "config", Group: "libraries"},
			{ID: "sql", Label: "sql", Group: "libraries"},
		},
		Edges: []fluidui.ForceGraphEdge{
			{From: "app", To: "server"}, {From: "app", To: "config"},
			{From: "server", To: "store"}, {From: "server", To: "auth"}, {From: "server", To: "log"},
			{From: "store", To: "sql"}, {From: "auth", To: "store"}, {From: "auth", To: "log"},
		},
		Selected: "server",
		OnSelect: func(id string) { status.Widget.Text = "Selected " + id },
	})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		graph.Element.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(300), NoShrink: true}),
		status)
}
```

## API

### NewForceGraph

```go
func NewForceGraph(id string, props ForceGraphProps) *ForceGraph
```

NewForceGraph cria um elemento de grafo. Os dados iniciais são validados e organizados quando o elemento é adicionado; dados inválidos fazem AddTree retornar um erro.

### ForceGraphProps

```go
type ForceGraphProps struct {
	Nodes       []ForceGraphNode
	Edges       []ForceGraphEdge
	Selected    string
	Label       string
	Description string
	NodeRadius  float64
	EdgeWidth   float64
	Colors      []color.NRGBA
	HideLabels  bool
	MinZoom     float64
	MaxZoom     float64
	OnSelect    func(string)
	OnActivate  func(string)
}
```

ForceGraphProps configura um grafo de relacionamentos. Label e Description são usados como nome e instruções acessíveis do grupo. Colors substitui opcionalmente a paleta de cores de gráficos do tema usada para os grupos. HideLabels remove os rótulos dos nós, mas mantém o nome acessível e os rótulos exibidos ao passar o ponteiro ou selecionar.

Ponteiro: arraste o espaço vazio para deslocar a visualização; role sobre o grafo para aplicar zoom ao redor do ponteiro; clique em um nó para selecioná-lo. Teclado: as teclas de seta movem a seleção para o nó mais próximo na direção correspondente, Home/End saltam para uma extremidade, Enter/Espaço ativa o nó selecionado e Escape limpa a seleção ou redefine a visualização.

### ForceGraphNode

```go
type ForceGraphNode struct {
	ID, Label, Group string
	Color            color.NRGBA
	Radius           float64
}
```

ForceGraphNode é um nó pertencente à aplicação. ID deve ser único e não vazio. Por padrão, Label usa ID. Group seleciona uma cor da paleta; Color a substitui. Radius é expresso em unidades de layout sem escala (0 usa ForceGraphProps.NodeRadius).

### ForceGraphEdge

```go
type ForceGraphEdge struct {
	ID, From, To, Label string
	Weight              float64
	Color               color.NRGBA
	Width               float64
}
```

ForceGraphEdge conecta dois IDs de nós. ID e Label são opcionais. Weight dimensiona a força da mola (0 usa 1); Width substitui a largura do traço da aresta.

### ForceGraph

```go
type ForceGraph struct {
	Element Element
	// contains filtered or unexported fields
}
```

ForceGraph mantém um componente de grafo e seus métodos de controle. Todos os métodos devem ser executados na goroutine da interface do usuário. Element monta o grafo em um layout normal.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewForceGraph` com qualquer um dos nomes acima.
