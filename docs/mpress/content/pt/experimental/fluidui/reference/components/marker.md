---
title: "Marcador"
description: "Um marcador é uma linha rotulada em um chat que o divide, como um cabeçalho de dia ou o ponto onde começam as mensagens não lidas."
slug: "experimental/fluidui/reference/components/marker"
sourcePath: "experimental/fluidui/reference/components/marker.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/marker-dark.webp?theme=dark" alt="Um marcador Hoje acima de uma mensagem e, abaixo dela, um marcador Mensagens não lidas com uma observação de que as novas atividades começam aqui" width="828" height="271">
<img src="/assets/fluidui/reference/marker-light.webp?theme=light" alt="Um marcador Hoje acima de uma mensagem e, abaixo dela, um marcador Mensagens não lidas com uma observação de que as novas atividades começam aqui" width="828" height="271">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar da árvore de uma janela que aceite esse tipo de elemento.

```go
func markerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		fluidui.NewMarker("Today", fluidui.MarkerProps{}),
		fluidui.NewMessage("Let's pick this up tomorrow.", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}).ID("message"),
		fluidui.NewMarker("Unread messages", fluidui.MarkerProps{Unread: true, Description: "New activity starts here."}))
}
```

## API

### NewMarker

```go
func NewMarker(text string, props MarkerProps) Element
```

### MarkerProps

```go
type MarkerProps struct {
	Description string
	Unread      bool
}
```

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMarker` usando qualquer um dos nomes acima.
