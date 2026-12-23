---
title: "Barra de caminho"
description: "Uma barra de caminho mostra a sequência de um caminho de arquivo ou de outro local em uma hierarquia profunda, como em um gerenciador de arquivos. Ela mantém o final visível quando o caminho é maior que o espaço disponível, e cada etapa pode ser selecionada."
slug: "experimental/fluidui/reference/components/path-bar"
sourcePath: "experimental/fluidui/reference/components/path-bar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/path-bar-dark.webp?theme=dark" alt="Uma sequência de cinco etapas — Home, Projects, website, assets e images — separadas por divisas, com a última etapa destacada, acima de uma linha que instrui a clicar em uma pasta" width="505" height="122">
<img src="/assets/fluidui/reference/path-bar-light.webp?theme=light" alt="Uma sequência de cinco etapas — Home, Projects, website, assets e images — separadas por divisas, com a última etapa destacada, acima de uma linha que instrui a clicar em uma pasta" width="505" height="122">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir
em qualquer lugar da árvore de uma janela que aceite esse tipo.

```go
func pathBarExample() fluidui.Element {
	status := fluidui.NewText("Click a folder", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPathBar(&fluidui.PathBar{
			Items: []fluidui.PathStep{
				{ID: "home", Text: "Home"},
				{ID: "projects", Text: "Projects"},
				{ID: "website", Text: "website"},
				{ID: "assets", Text: "assets"},
				{ID: "images", Text: "images"},
			},
			Active:   "images",
			OnSelect: func(id string) { status.Widget.Text = "Open " + id },
		}),
		status)
}
```

## API

### NewPathBar

```go
func NewPathBar(b *PathBar) Element
```

NewPathBar fornece um ponto de tabulação. As teclas de seta para a esquerda e para a direita e as teclas Home e End movem o cursor do teclado; Enter e Espaço o ativam por meio de OnSelect. Cada etapa também expõe ações nativas de foco e ativação para acessibilidade.

### PathBar

```go
type PathBar struct {
	Items    []PathStep
	Active   string
	OnSelect func(id string)
	// contains filtered or unexported fields
}
```

PathBar representa o estado de uma sequência: a aplicação altera Items e Active no próprio objeto e, em seguida, invalida o host. A sequência mantém o final visível quando seu comprimento ultrapassa sua largura. O foco do teclado revela a etapa em foco.

### PathStep

```go
type PathStep struct{ ID, Text string }
```

PathStep representa uma etapa de uma trilha de navegação. Os IDs identificam etapas lógicas e devem ser exclusivos dentro da sequência.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPathBar` com qualquer um dos nomes acima.
