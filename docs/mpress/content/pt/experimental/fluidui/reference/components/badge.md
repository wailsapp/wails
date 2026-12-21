---
title: "Badge"
description: "Um badge é uma pequena cápsula que identifica algo com uma ou duas palavras, como um status ou uma contagem. Sua variante define a aparência, e um tom aplica uma cor de acordo com o significado."
slug: "experimental/fluidui/reference/components/badge"
sourcePath: "experimental/fluidui/reference/components/badge.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/badge-dark.webp?theme=dark" alt="Uma fileira de quatro badges, Padrão, Secundário, Contorno e Destrutivo, acima de uma fileira de três badges com tons: Enviado em verde, Em análise em âmbar e Beta em roxo" width="485" height="134">
<img src="/assets/fluidui/reference/badge-light.webp?theme=light" alt="Uma fileira de quatro badges, Padrão, Secundário, Contorno e Destrutivo, acima de uma fileira de três badges com tons: Enviado em verde, Em análise em âmbar e Beta em roxo" width="485" height="134">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode colocar em qualquer lugar em que a árvore de uma janela aceite um.

```go
func badgeExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter},
			fluidui.NewBadge("Default", fluidui.Default),
			fluidui.NewBadge("Secondary", fluidui.Secondary),
			fluidui.NewBadge("Outline", fluidui.Outline),
			fluidui.NewBadge("Destructive", fluidui.Destructive)),
		// A tone colours a badge by what it means, in light and dark themes alike.
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter},
			fluidui.NewBadge("Shipped", fluidui.Secondary).Tone(fluidui.ToneSuccess),
			fluidui.NewBadge("In review", fluidui.Secondary).Tone(fluidui.ToneWarning),
			fluidui.NewBadge("Beta", fluidui.Secondary).Tone(fluidui.TonePurple)))
}
```

## API

### NewBadge

```go
func NewBadge(text string, variant Variant) Element
```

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

### Tone

```go
type Tone string
```

Tone é uma cor nomeada para um componente, independente de sua Variant: um badge Success, um alerta Warning, um botão de alternância Purple, texto Muted. Cada tom tem um valor claro e um escuro, selecionados do tema ativo. Use Element.Color para definir sua própria cor.

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive é a cor destrutiva do tema, a mesma usada por um botão Destructive, em cada esquema, claro e escuro. Ela serve para um estado de erro, como o StatusDot de uma tarefa que falhou. Tones não a inclui, pois a Variant Destructive já confere essa aparência a um controle.

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted é a cor de texto mais discreta do tema, em cada esquema, claro e escuro. Destina-se a texto e tipografia e não possui um destaque para aplicar a um controle.

```go
const ToneNone Tone = ""
```

```go
const TonePink Tone = "pink"
```

```go
const TonePurple Tone = "purple"
```

```go
const ToneSuccess Tone = "success"
```

```go
const ToneTeal Tone = "teal"
```

```go
const ToneWarning Tone = "warning"
```

### Element.Tone

```go
func (e Element) Tone(t Tone) Element
```

Tone recolore um elemento com um destaque nomeado: Badge, Button, Toggle, ToggleGroup, Alert, Checkbox, Switch, Radio, Slider, Progress, Text e Typography o respeitam.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBadge` com qualquer um dos nomes acima.
