---
title: "Exibição em árvore"
description: "Uma exibição em árvore mostra uma hierarquia, como uma pasta de arquivos. Os ramos podem ser abertos e fechados por uma seta ou pelo teclado, e cada linha pode conter um ícone, um detalhe discreto e emblemas."
slug: "experimental/fluidui/reference/components/tree-view"
sourcePath: "experimental/fluidui/reference/components/tree-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tree-view-dark.webp?theme=dark" alt="Uma árvore de um projeto Go com as pastas cmd e internal abertas, ícones de arquivo, o tamanho do arquivo após cada nome e o arquivo server selecionado" width="808" height="389">
<img src="/assets/fluidui/reference/tree-view-light.webp?theme=light" alt="Uma árvore de um projeto Go com as pastas cmd e internal abertas, ícones de arquivo, o tamanho do arquivo após cada nome e o arquivo server selecionado" width="808" height="389">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que pode ser colocado
em qualquer lugar onde a árvore de uma janela aceite um.

```go
func treeViewExample() fluidui.Element {
	status := fluidui.NewText("Choose a file", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewTreeView(fluidui.TreeViewOptions{
			Nodes: []fluidui.TreeNode{
				{ID: "cmd", Text: "cmd", Branch: true, Icon: lucide.Folder},
				{ID: "main", Parent: "cmd", Text: "main.go", Icon: lucide.File, Detail: "1.2 kB"},
				{ID: "internal", Text: "internal", Branch: true, Icon: lucide.Folder},
				{ID: "server", Parent: "internal", Text: "server.go", Icon: lucide.File, Detail: "4.8 kB"},
				{ID: "server-test", Parent: "internal", Text: "server_test.go", Icon: lucide.File, Detail: "2.1 kB"},
				{ID: "mod", Text: "go.mod", Icon: lucide.File, Detail: "312 B"},
				{ID: "readme", Text: "README.md", Icon: lucide.File, Detail: "1.8 kB"},
			},
			Expanded: []string{"cmd", "internal"},
			Selected: "server",
			Guides:   true,
			Flex:     &fluidui.FlexStyle{Height: fluidui.Px(220)},
			OnSelect: func(id string) { status.Widget.Text = "Selected " + id },
		}),
		status)
}
```

## API

### NewTreeView

```go
func NewTreeView(options TreeViewOptions) Element
```

NewTreeView é uma árvore expansível. Options.ID é substituído por id. Use Into para acessar seu \*TreeView.

### TreeViewOptions

```go
type TreeViewOptions struct {
	ID, Parent     string
	Bounds         Rect
	Flex           *FlexStyle
	Nodes          []TreeNode
	Selected       string
	Expanded       []string
	RowHeight      float64 // Defaults to 30 logical pixels, following text scale.
	FixedRowHeight bool    // keep an intentional fixed row height
	Indent         float64 // Each level's indent. Defaults to 18.
	TextSize       float64 // Defaults to 14.
	Guides         bool    // Draws lines connecting parents to their children.
	// ManualPress leaves selecting a pressed row to the owner, who has Widget.OnPointer
	// on Root, RowAt and SetMarked for selections of several rows or dragging them. The
	// disclosure arrows and the keyboard work as before.
	ManualPress bool
	RowTooltip  func(id string) string // what hovering a row says
	OnSelect    func(string)
	OnActivate  func(string)
	OnExpand    func(TreeExpansion)
}
```

### TreeNode

```go
type TreeNode struct {
	ID, Parent, Text string
	Branch, Disabled bool
	Icon             lucide.Icon   // shown before the text
	Detail           string        // quieter text after it, cut first when a row is short
	Badges           []lucide.Icon // at the row's end, for what state a node is in
	Muted            bool          // drawn quietly, without being disabled
}
```

TreeNode usa IDs estáveis e IDs de nós pais em vez de ponteiros. Nós irmãos mantêm a ordem de entrada. Branch permite expandir um nó vazio antes que os filhos sejam carregados. Nós desabilitados permanecem visíveis, mas o usuário não pode selecioná-los nem expandi-los.

### TreeExpansion

```go
type TreeExpansion struct {
	ID       string
	Expanded bool
}
```

### UI.AddTreeView

```go
func (ui *UI) AddTreeView(options TreeViewOptions) (*TreeView, error)
```

### TreeView

```go
type TreeView struct {
	// contains filtered or unexported fields
}
```

TreeView é uma árvore de seleção única com um único ponto de parada da tecla Tab. Ela renderiza apenas as linhas da área visível, independentemente do número de nós. Todos os métodos devem ser executados na goroutine da interface do usuário. Carregue os filhos em outro lugar e publique-os com SetNodes.

#### Métodos

```go
func (t *TreeView) Root() *Widget
```

```go
func (t *TreeView) RowAt(x, y float64) (string, bool)
```

RowAt encontra a linha sob um ponto nas coordenadas da interface do usuário.

```go
func (t *TreeView) RowBounds(id string) (Rect, bool)
```

RowBounds informa a posição de uma linha nas coordenadas da interface do usuário, esteja ela ou não na área visível após a rolagem. Retorna false para uma linha dentro de um ramo fechado.

```go
func (t *TreeView) Select(id string) error
```

Select revela um nó e o seleciona sem invocar OnSelect. Um valor vazio limpa a seleção. Os ancestrais são abertos silenciosamente; OnExpand relata apenas ações do usuário.

```go
func (t *TreeView) SetDrop(drop TreeDrop)
```

SetDrop mostra onde um item arrastado seria solto. O valor zero não mostra nada.

```go
func (t *TreeView) SetExpanded(id string, expanded bool) error
```

SetExpanded altera um ramo sem invocar OnExpand. Recolher um ramo preserva a seleção e move o foco de teclado oculto para o ancestral visível mais próximo.

```go
func (t *TreeView) SetMarked(ids []string)
```

SetMarked também desenha essas linhas como selecionadas, para representar uma seleção múltipla. A árvore não as escolhe: Selected continua sendo a linha a partir da qual o teclado se move.

```go
func (t *TreeView) SetNodes(input []TreeNode) error
```

SetNodes substitui atomicamente a floresta, preservando, quando possível, a seleção e a expansão por ID. Uma entrada inválida mantém a árvore atual inalterada. Ele não invoca callbacks de ação. A entrada é copiada.

```go
func (t *TreeView) SetTree(input []TreeNode, expanded []string) error
```

SetTree substitui os nós e define quais ramos estão abertos em uma única etapa, sem invocar OnExpand. Um ramo que não esteja em expanded permanece fechado.

```go
func (t *TreeView) State() TreeViewState
```


Para ler esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTreeView` com qualquer um dos nomes acima.
