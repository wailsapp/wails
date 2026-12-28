---
title: "Botão"
description: "Um botão executa uma ação quando é pressionado com o ponteiro, Enter ou Espaço. Ele está disponível em seis variantes, pode conter ícones e pode consistir apenas em um ícone."
slug: "experimental/fluidui/reference/components/button"
sourcePath: "experimental/fluidui/reference/components/button.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/button-dark.webp?theme=dark" alt="Sete botões: Padrão, Secundário, Contorno, Fantasma, Destrutivo, um Link exibido como texto colorido e um botão Desabilitado esmaecido; em seguida, uma fileira de botões com ícones e uma linha informando quantas vezes um deles foi pressionado" width="772" height="270">
<img src="/assets/fluidui/reference/button-light.webp?theme=light" alt="Sete botões: Padrão, Secundário, Contorno, Fantasma, Destrutivo, um Link exibido como texto colorido e um botão Desabilitado esmaecido; em seguida, uma fileira de botões com ícones e uma linha informando quantas vezes um deles foi pressionado" width="772" height="270">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que pode ser colocado em qualquer parte da árvore de uma janela que aceite esse tipo de valor.

```go
func buttonExample() fluidui.Element {
	presses := 0
	status := fluidui.NewText("Press any button", fluidui.TextProps{})
	press := func() {
		presses++
		status.Widget.Text = fmt.Sprintf("Pressed %d times", presses)
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("Default", fluidui.ButtonProps{OnClick: press}),
			fluidui.NewButton("Secondary", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: press}),
			fluidui.NewButton("Outline", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: press}),
			fluidui.NewButton("Ghost", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: press}),
			fluidui.NewButton("Destructive", fluidui.ButtonProps{Variant: fluidui.Destructive, OnClick: press}),
			fluidui.NewButton("Link", fluidui.ButtonProps{Variant: fluidui.Link, OnClick: press}),
			fluidui.NewButton("Disabled", fluidui.ButtonProps{Disabled: true})),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("Download", fluidui.ButtonProps{Icons: fluidui.IconSlots{Leading: lucide.Download}, OnClick: press}),
			fluidui.NewButton("Next", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Trailing: lucide.ChevronRight}, OnClick: press}),
			// An icon-only button keeps its text as its tooltip and accessible name.
			fluidui.NewButton("Add", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Plus}, IconOnly: true, OnClick: press})),
		status)
}
```

## API

### NewButton

```go
func NewButton(text string, props ButtonProps) Element
```

NewButton é um botão com o rótulo text que executa props.OnClick quando é pressionado com o ponteiro, Enter ou Espaço. Com IconOnly, text é a dica de ferramenta e o nome anunciado por um leitor de tela.

### ButtonProps

```go
type ButtonProps struct {
	Variant  Variant
	Disabled bool
	// Icons place Lucide icons before and/or after the label.
	Icons IconSlots
	// IconOnly shows the icon and not the label, on a square button. The label is still
	// its name: the tooltip and what a screen reader says.
	IconOnly             bool
	Trigger, CloseTarget string
	OnClick              func()
}
```

ButtonProps configura uma ação. Trigger abre uma sobreposição ou alterna o estado de um elemento recolhível; CloseTarget fecha uma sobreposição. OnClick é executado após a ativação.

### Variant

```go
type Variant string
```

Variant seleciona a aparência de um controle. Seu valor zero equivale a Default.

```go
const (
	Default     Variant = "default"
	Secondary   Variant = "secondary"
	Outline     Variant = "outline"
	Destructive Variant = "destructive"
	Ghost       Variant = "ghost"
	Link        Variant = "link"
	// Line is the underlined style of tabs.
	Line Variant = "line"
)
```

### IconSlots

```go
type IconSlots struct {
	Leading, Trailing lucide.Icon
	Options           IconOptions
	// contains filtered or unexported fields
}
```

IconSlots combina ícones Lucide antes e depois do texto de um componente. Essa é a maneira recomendada de inserir um ícone em um componente: os ícones são valores lucide.Icon tipados, verificados durante a compilação do código. Element.Icon(name) faz o mesmo usando um nome em formato de string, e NewIcon cria um ícone independente. O componente controla o tamanho, o espaçamento, as cores de estado e a opacidade quando desabilitado. Para um controle que exiba apenas o ícone, defina IconOnly em ButtonProps ou ToggleProps. Options substitui a cor ou o traço dos ícones, não a aparência do rótulo. Ícones tipados exigem o IconBackend da GPU, assim como Renderer.DrawIcon.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewButton` com qualquer um dos nomes acima.
