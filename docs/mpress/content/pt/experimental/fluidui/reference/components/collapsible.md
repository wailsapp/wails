---
title: "Recolhível"
description: "Um recolhível mostra ou oculta uma região de conteúdo quando seu acionador é pressionado. Enquanto permanece oculto, o conteúdo mantém seu estado, como o texto digitado."
slug: "experimental/fluidui/reference/components/collapsible"
sourcePath: "experimental/fluidui/reference/components/collapsible.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/collapsible-dark.webp?theme=dark" alt="Um botão contornado com o rótulo Mostrar arquivos alterados e um ícone de expansão; abaixo dele, uma lista aberta com três nomes de arquivo" width="308" height="214">
<img src="/assets/fluidui/reference/collapsible-light.webp?theme=light" alt="Um botão contornado com o rótulo Mostrar arquivos alterados e um ícone de expansão; abaixo dele, uma lista aberta com três nomes de arquivo" width="308" height="214">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode colocar em qualquer lugar da árvore de uma janela que aceite esse tipo de elemento.

```go
func collapsibleExample() fluidui.Element {
	return fluidui.NewCollapsible(fluidui.CollapsibleProps{Open: true},
		fluidui.NewButton("Show changed files", fluidui.ButtonProps{
			Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.ChevronsUpDown}, Trigger: "repo-files",
		}).WithFlex(fluidui.FlexStyle{AlignSelf: fluidui.AlignStart}),
		// The content keeps its state while it is closed.
		fluidui.NewCollapsibleContent(
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6, Padding: fluidui.AllEdges(8)},
				fluidui.NewText("README.md", fluidui.TextProps{}),
				fluidui.NewText("docs/install.md", fluidui.TextProps{}),
				fluidui.NewText("cmd/server/main.go", fluidui.TextProps{})))).ID("repo-files")
}
```

## API

### NewCollapsible

```go
func NewCollapsible(props CollapsibleProps, children ...Element) Element
```

### NewCollapsibleContent

```go
func NewCollapsibleContent(children ...Element) Element
```

### CollapsibleProps

```go
type CollapsibleProps struct {
	Open         bool
	OnOpenChange func(bool)
}
```

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCollapsible` com qualquer um dos nomes acima.
