---
title: "Resizable"
description: "Os painéis redimensionáveis são dispostos lado a lado ou um acima do outro, com divisores arrastáveis entre eles. Os painéis podem ter limites de tamanho e ser recolhidos, e o divisor também pode ser operado pelo teclado."
slug: "experimental/fluidui/reference/components/resizable"
sourcePath: "experimental/fluidui/reference/components/resizable.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/resizable-dark.webp?theme=dark" alt="Dois cartões lado a lado, Pastas à esquerda e Mensagem à direita, com um divisor dotado de uma alça entre eles" width="828" height="308">
<img src="/assets/fluidui/reference/resizable-light.webp?theme=light" alt="Dois cartões lado a lado, Pastas à esquerda e Mensagem à direita, com um divisor dotado de uma alça entre eles" width="828" height="308">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir
em qualquer lugar da árvore de uma janela que aceite esse tipo.

```go
func resizableExample() fluidui.Element {
	return fluidui.NewResizable(fluidui.ResizableProps{
		Options: fluidui.ResizableOptions{
			WithHandle: true,
			// Sizes are percentages, keyed by the panel's ID.
			Panels: map[string]fluidui.ResizablePanelOptions{
				"folders": {Size: 35, MinSize: 20, MaxSize: 60},
			},
		},
	},
		fluidui.NewCard(fluidui.CardProps{Title: "Folders", Description: "Drag the divider."},
			fluidui.NewText("Inbox, Sent, Drafts", fluidui.TextProps{})),
		fluidui.NewCard(fluidui.CardProps{Title: "Message", Description: "Or focus it and use the arrow keys."},
			fluidui.NewText("Hello, the new build is ready for review.", fluidui.TextProps{})).ID("message")).
		WithFlex(fluidui.FlexStyle{Height: fluidui.Px(180)})
}
```

## API

### NewResizable

```go
func NewResizable(props ResizableProps, panels ...Element) Element
```

### ResizableProps

```go
type ResizableProps struct {
	Options            ResizableOptions
	OnChange, OnCommit func([]ResizablePanelSize)
}
```

### ResizableOptions

```go
type ResizableOptions struct {
	Vertical, WithHandle bool
	KeyboardStep         float64
	Panels               map[string]ResizablePanelOptions
	// contains filtered or unexported fields
}
```

ResizableOptions organiza os filhos diretos do grupo como painéis recortados. Panels usa o ID do filho como chave; os filhos omitidos recebem tamanhos automáticos iguais e não têm restrições. Os tamanhos são preservados como porcentagens quando o grupo ou a janela é redimensionado. Os separadores permitem arrastar com o ponteiro e usar as setas (KeyboardStep%, padrão 5), Home/End e Enter para recolher ou restaurar o painel anterior. Escape cancela um arraste ativo.

### ResizablePanelOptions

```go
type ResizablePanelOptions struct {
	Size, MinSize, MaxSize float64
	Collapsible, Collapsed bool
	CollapsedSize          float64
}
```

ResizablePanelOptions descreve as proporções percentuais do espaço do grupo após os separadores de um pixel. Size=0 indica tamanho automático; MaxSize=0 significa 100. Um painel recolhido usa CollapsedSize; caso contrário, permanece entre MinSize e MaxSize.

### ResizablePanelSize

```go
type ResizablePanelSize struct {
	ID        string
	Size      float64
	Collapsed bool
}
```

ResizablePanelSize é uma entrada do \[]ResizablePanelSize copiado, transportado pelos eventos Change e Commit. Change ocorre após um novo layout; Commit encerra um redimensionamento feito com o ponteiro ou o teclado. CancelPointer/Escape restaura o layout original do arraste.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewResizable` com qualquer um dos nomes acima.
