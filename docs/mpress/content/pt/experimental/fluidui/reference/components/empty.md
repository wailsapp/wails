---
title: "Estado vazio"
description: "Um estado vazio preenche um espaço que ainda não contém nada, indicando o que está faltando e o que fazer a respeito. Combine-o com um botão que inicie a primeira ação."
slug: "experimental/fluidui/reference/components/empty"
sourcePath: "experimental/fluidui/reference/components/empty.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/empty-dark.webp?theme=dark" alt="Um ícone de pasta acima do título Nenhum projeto ainda, uma linha de descrição e um botão Criar projeto, centralizados" width="337" height="340">
<img src="/assets/fluidui/reference/empty-light.webp?theme=light" alt="Um ícone de pasta acima do título Nenhum projeto ainda, uma linha de descrição e um botão Criar projeto, centralizados" width="337" height="340">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir
em qualquer lugar em que a árvore de uma janela aceite esse elemento.

```go
func emptyExample() fluidui.Element {
	status := fluidui.NewText("", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewEmpty("No projects yet", fluidui.EmptyProps{Description: "Create a project to get started.", Icon: "folder"}),
		fluidui.NewButton("Create project", fluidui.ButtonProps{OnClick: func() { status.Widget.Text = "Creating a project…" }}),
		status)
}
```

## API

### NewEmpty

```go
func NewEmpty(title string, props EmptyProps) Element
```

### EmptyProps

```go
type EmptyProps struct{ Description, Icon string }
```

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewEmpty` com qualquer um dos nomes acima.
