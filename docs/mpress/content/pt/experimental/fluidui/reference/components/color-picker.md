---
title: "Seletor de cores"
description: "Um seletor de cores permite escolher uma cor em um quadrado de saturação e brilho e em um controle deslizante de matiz, com um campo hexadecimal e canal alfa opcional. NewColorPicker retorna um controlador que você transforma em um elemento."
slug: "experimental/fluidui/reference/components/color-picker"
sourcePath: "experimental/fluidui/reference/components/color-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/color-picker-dark.webp?theme=dark" alt="Um seletor de cores com um quadrado de saturação roxo, um controle deslizante de matiz e um campo hexadecimal exibindo 7C3AED, acima da linha Destaque #7C3AED" width="403" height="408">
<img src="/assets/fluidui/reference/color-picker-light.webp?theme=light" alt="Um seletor de cores com um quadrado de saturação roxo, um controle deslizante de matiz e um campo hexadecimal exibindo 7C3AED, acima da linha Destaque #7C3AED" width="403" height="408">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode colocar em qualquer lugar que aceite um elemento na árvore de uma janela.

```go
func colorPickerExample() fluidui.Element {
	status := fluidui.NewText("Accent #7C3AED", fluidui.TextProps{})
	picker := fluidui.NewColorPicker(fluidui.ColorPickerOptions{
		Color: color.NRGBA{R: 0x7c, G: 0x3a, B: 0xed, A: 0xff},
		OnCommit: func(c color.NRGBA) {
			status.Widget.Text = fmt.Sprintf("Accent #%02X%02X%02X", c.R, c.G, c.B)
		},
	})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		picker.Element("accent"),
		status)
}
```

## API

### NewColorPicker

```go
func NewColorPicker(options ColorPickerOptions) *ColorPicker
```

NewColorPicker é um seletor de matiz, saturação e valor com um campo hexadecimal, iniciado com options.Color. Coloque-o em uma árvore usando Element ou, no caso de AddTree, usando Widgets; leia ou defina sua cor com Color e SetColor.

### ColorPickerOptions

```go
type ColorPickerOptions struct {
	Color              color.NRGBA
	Alpha, Compact     bool
	OnChange, OnCommit func(color.NRGBA)
}
```

ColorPickerOptions configura um seletor HSV renderizado pela GPU. Alpha habilita uma escala de opacidade e valores hexadecimais de oito dígitos. Compact exibe uma amostra de cor e um campo hexadecimal que abre o seletor em uma janela pop-up. OnChange informa as alterações em tempo real; OnCommit informa a conclusão de um gesto do ponteiro, um incremento pelo teclado ou uma edição hexadecimal válida. O cancelamento do ponteiro restaura a cor inicial do gesto sem confirmá-la.

### ColorPicker

```go
type ColorPicker struct {
	// contains filtered or unexported fields
}
```

ColorPicker é o estado independente do renderizador de um seletor montado. Widgets o associa a uma única árvore de interface do usuário. Todos os métodos e callbacks usam a goroutine dessa interface.

#### Métodos

```go
func (p *ColorPicker) BindValue(r Ref[string]) (unbind func(), err error)
```

BindValue conecta o seletor a r como uma cor hexadecimal, nos dois sentidos, assim como Element.BindValue faz com um controle. Um seletor não é um Element: ele acessa a árvore por meio de Widgets; portanto, chame este método depois que eles forem registrados e na thread da interface do usuário. Um valor vazio mantém a cor inalterada.

```go
func (p *ColorPicker) Color() color.NRGBA
```

```go
func (p *ColorPicker) Element(id string) Element
```

Element representa o seletor como um elemento que pode ser colocado em uma árvore como qualquer outro, usando id como seu ID; o seletor se associa à interface do usuário à qual a árvore é adicionada. Assim como Widgets, ele deve ser usado com apenas uma árvore montada por vez.

```go
func (p *ColorPicker) Open()
```

Open exibe a janela pop-up de um seletor Compact abaixo de sua amostra de cor (ou a fecha).

```go
func (p *ColorPicker) SetColor(value color.NRGBA)
```

SetColor atualiza o seletor sem invocar callbacks. Cores acromáticas preservam a última matiz, portanto arrastar passando pelo branco ou pelo preto não a redefine.

```go
func (p *ColorPicker) Widgets(app *UI, id, parent string) []*Widget
```

Widgets retorna definições em ordem de pai para filho para AddTree ou Replace. O primeiro widget é um contêiner flexível cuja posição e largura podem ser alteradas pelo chamador. Associe cada instância de ColorPicker a apenas uma árvore montada por vez.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewColorPicker` usando qualquer nome acima.
