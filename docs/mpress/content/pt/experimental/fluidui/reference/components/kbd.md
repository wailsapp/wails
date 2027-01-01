---
title: "Tecla do teclado"
description: "Kbd desenha a superfície de uma tecla, permitindo que textos de ajuda e menus exibam um atalho como as teclas que uma pessoa pressiona. Use um Kbd para cada tecla."
slug: "experimental/fluidui/reference/components/kbd"
sourcePath: "experimental/fluidui/reference/components/kbd.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/kbd-dark.webp?theme=dark" alt="Duas linhas de texto, cada uma seguida por superfícies de teclas: Salvar com Ctrl e S, e Paleta de comandos com as teclas Command, Shift e P" width="308" height="118">
<img src="/assets/fluidui/reference/kbd-light.webp?theme=light" alt="Duas linhas de texto, cada uma seguida por superfícies de teclas: Salvar com Ctrl e S, e Paleta de comandos com as teclas Command, Shift e P" width="308" height="118">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar em que a árvore de uma janela aceite um.

```go
func kbdExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Save", fluidui.TextProps{}),
			fluidui.NewKbd("Ctrl"), fluidui.NewKbd("S")).ID("save"),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Command palette", fluidui.TextProps{}),
			fluidui.NewKbd("⌘").ID("cmd"), fluidui.NewKbd("⇧"), fluidui.NewKbd("P")))
}
```

## API

### NewKbd

```go
func NewKbd(text string) Element
```

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewKbd` com qualquer nome acima.
