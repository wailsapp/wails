---
title: "Progresso"
description: "Uma barra de progresso mostra o andamento de uma tarefa como uma fração de 0 a 1. Altere Widget.Value à medida que o trabalho avançar ou vincule-o a um número."
slug: "experimental/fluidui/reference/components/progress"
sourcePath: "experimental/fluidui/reference/components/progress.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/progress-dark.webp?theme=dark" alt="Duas barras de progresso com legendas: Enviando fotos, 60 por cento, parcialmente preenchida; e Backup concluído, preenchida até o fim" width="560" height="184">
<img src="/assets/fluidui/reference/progress-light.webp?theme=light" alt="Duas barras de progresso com legendas: Enviando fotos, 60 por cento, parcialmente preenchida; e Backup concluído, preenchida até o fim" width="560" height="184">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar da árvore de uma janela que aceite esse tipo de elemento.

```go
func progressExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(360)},
		fluidui.NewText("Uploading photos, 60%", fluidui.TextProps{}),
		fluidui.NewProgress(0.6),
		fluidui.NewText("Backup complete", fluidui.TextProps{}),
		fluidui.NewProgress(1))
}
```

## API

### NewProgress

```go
func NewProgress(value float64) Element
```

NewProgress mostra o andamento de uma tarefa como um valor de 0 (nada) a 1 (concluída). Altere Widget.Value à medida que o trabalho avançar ou vincule-o com BindNumber.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewProgress` usando qualquer um dos nomes acima.
