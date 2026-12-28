---
title: "Comando"
description: "Uma paleta de comandos é uma caixa de pesquisa sobre uma lista de ações. A digitação filtra a lista, as teclas de seta percorrem os itens e Enter executa a ação escolhida."
slug: "experimental/fluidui/reference/components/command"
sourcePath: "experimental/fluidui/reference/components/command.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/command-dark.webp?theme=dark" alt="Uma paleta de comandos com uma caixa de pesquisa que exibe Digite um comando ou pesquise e dois grupos de ações, Arquivo e Exibir, com um atalho de teclado para cada ação" width="644" height="567">
<img src="/assets/fluidui/reference/command-light.webp?theme=light" alt="Uma paleta de comandos com uma caixa de pesquisa que exibe Digite um comando ou pesquise e dois grupos de ações, Arquivo e Exibir, com um atalho de teclado para cada ação" width="644" height="567">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que pode ser inserido em qualquer lugar da árvore de uma janela que aceite esse tipo.

```go
func commandExample() fluidui.Element {
	status := fluidui.NewText("Type to search, Enter to run", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewCommand(fluidui.CommandProps{
			Options: fluidui.CommandOptions{
				Placeholder: "Type a command or search...",
				EmptyText:   "No results found.",
				Groups: []fluidui.CommandGroup{
					{ID: "file", Heading: "File"},
					{ID: "view", Heading: "View", SeparatorBefore: true},
				},
				Items: []fluidui.CommandItem{
					{ID: "new", Text: "New file", Group: "file", Shortcut: "Ctrl+N"},
					{ID: "open", Text: "Open folder", Group: "file", Shortcut: "Ctrl+O"},
					{ID: "save", Text: "Save all", Group: "file", Shortcut: "Ctrl+Shift+S"},
					{ID: "sidebar", Text: "Toggle sidebar", Group: "view", Shortcut: "Ctrl+B"},
					{ID: "zoom", Text: "Zoom in", Group: "view", Keywords: []string{"bigger"}},
				},
			},
			OnSelect: func(selection fluidui.CommandSelection) { status.Widget.Text = "Ran " + selection.Text },
		}).WithWidth(fluidui.Px(420)),
		status)
}
```

## API

### NewCommand

```go
func NewCommand(props CommandProps) Element
```

### CommandProps

```go
type CommandProps struct {
	Options  CommandOptions
	Disabled bool
	OnChange func(CommandState)
	OnSelect func(CommandSelection)
}
```

### CommandOptions

```go
type CommandOptions struct {
	Items                                       []CommandItem
	Groups                                      []CommandGroup
	Query, Selected, Placeholder, EmptyText     string
	Loop, DisableFiltering                      bool
	DisablePointerSelection, DisableVimBindings bool
	Filter                                      func(value, search string, keywords []string) float64
	// contains filtered or unexported fields
}
```

CommandOptions configura uma lista pesquisável de ações. Seu filho InputKind gerado, ID+"::input", controla o foco do teclado e oferece suporte às APIs comuns de edição de texto e da área de transferência. Selected é o ID de um item. Query e Selected podem ser alterados com SetCommandQuery e SetCommandSelected. Filter retorna uma pontuação positiva quando há correspondência (pontuações maiores aparecem primeiro); nil usa o algoritmo padrão de pontuação por correspondência aproximada do cmdk. DisableFiltering exibe todos os itens na ordem de declaração.

### CommandItem

```go
type CommandItem struct {
	ID, Text, Value, Group, Icon, Shortcut string
	Icons                                  IconSlots
	Keywords                               []string
	Disabled                               bool
	// PaintIcon draws custom content in the 16px icon slot. When present it
	// takes precedence over Icons.Leading and Icon and inherits clipping and opacity.
	PaintIcon func(*Renderer, Rect)
}
```

CommandItem é uma ação em um menu de comandos. ID deve ser exclusivo no menu. Por padrão, Value usa Text; Keywords contém aliases de pesquisa adicionais. Group indica o ID de um CommandGroup ou fica vazio para uma ação sem grupo. Shortcut é uma indicação visual, não um atalho de teclado global registrado automaticamente.

### CommandGroup

```go
type CommandGroup struct {
	ID, Heading     string
	SeparatorBefore bool
}
```

CommandGroup fornece um cabeçalho e, opcionalmente, um separador antes de um grupo. Sem uma consulta, os grupos mantêm a ordem de declaração; durante a filtragem, eles são classificados pelo item com a melhor correspondência. Os separadores ficam ocultos durante a filtragem.

### CommandSelection

```go
type CommandSelection struct {
	ID, Value, Text, Query string
}
```

CommandSelection é emitido com Commit ao pressionar Enter ou concluir o clique em um item. Apenas mover o resultado ativo ou editar a consulta não invoca ações.

### CommandState

```go
type CommandState struct {
	Query, Selected string
	VisibleIDs      []string
}
```

CommandState é emitido com Change quando a consulta ou o resultado ativo muda. VisibleIDs é uma cópia na ordem de exibição; os resultados desabilitados permanecem visíveis.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCommand` com qualquer um dos nomes acima.
