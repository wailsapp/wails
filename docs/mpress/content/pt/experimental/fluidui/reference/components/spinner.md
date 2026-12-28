---
title: "Indicador de atividade"
description: "Um indicador de atividade é um arco giratório que mostra que algo está em andamento quando não é possível determinar quanto falta. Para um progresso conhecido, use uma barra de progresso."
slug: "experimental/fluidui/reference/components/spinner"
sourcePath: "experimental/fluidui/reference/components/spinner.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/spinner-dark.webp?theme=dark" alt="Um pequeno indicador de atividade ao lado do texto Sincronizando sua biblioteca" width="289" height="84">
<img src="/assets/fluidui/reference/spinner-light.webp?theme=light" alt="Um pequeno indicador de atividade ao lado do texto Sincronizando sua biblioteca" width="289" height="84">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que pode ser inserido em qualquer lugar da árvore de uma janela que aceite esse tipo de valor.

```go
func spinnerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewSpinner().WithWidth(fluidui.Px(24)).WithHeight(fluidui.Px(24)),
		fluidui.NewText("Syncing your library…", fluidui.TextProps{}))
}
```

## API

### NewSpinner

```go
func NewSpinner() Element
```

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSpinner` com qualquer um dos nomes acima.
