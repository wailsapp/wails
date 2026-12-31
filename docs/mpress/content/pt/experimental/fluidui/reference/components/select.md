---
title: "Seleção"
description: "Um controle de seleção mostra a opção escolhida em um botão e lista as opções em uma janela pop-up. Ele oferece suporte a grupos, ícones e pesquisa pelo teclado."
slug: "experimental/fluidui/reference/components/select"
sourcePath: "experimental/fluidui/reference/components/select.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/select-dark.webp?theme=dark" alt="Um controle de seleção mostrando Banana com a janela pop-up aberta abaixo dele, listando Maçã, Banana (marcada), Cereja e Uva" width="436" height="312">
<img src="/assets/fluidui/reference/select-light.webp?theme=light" alt="Um controle de seleção mostrando Banana com a janela pop-up aberta abaixo dele, listando Maçã, Banana (marcada), Cereja e Uva" width="436" height="312">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que pode ser colocado em qualquer lugar da árvore de uma janela que aceite esse tipo de elemento.

```go
func selectExample() fluidui.Element {
	status := fluidui.NewText("Pick a fruit", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(260)},
		fluidui.NewSelect(fluidui.SelectProps{
			Placeholder: "Select a fruit",
			Value:       "banana",
			Options: []fluidui.SelectOption{
				{Value: "apple", Label: "Apple"},
				{Value: "banana", Label: "Banana"},
				{Value: "cherry", Label: "Cherry"},
				{Value: "grape", Label: "Grape"},
			},
			OnChange: func(fruit string) { status.Widget.Text = "You picked " + fruit },
		}).ID("fruit"),
		status)
}
```

## API

### NewSelect

```go
func NewSelect(props SelectProps) Element
```

### SelectProps

```go
type SelectProps struct {
	Value, Placeholder string
	Options            []SelectOption
	Disabled, Invalid  bool
	// PopupAnimation overrides the entrance of this select's menu.
	PopupAnimation PopupAnimation
	OnChange       func(string)
}
```

### SelectOption

```go
type SelectOption struct {
	Value, Label string
	// Icons occupies the label row; selection marks, shortcuts and submenu arrows retain their own slots.
	Icons    IconSlots
	Disabled bool
	Kind     MenuItemKind
	Checked  bool
	Group    string
	Variant  Variant
	// Children turn an action into a submenu trigger. Values are unique across
	// the whole menu tree so Click and Change identify a single item.
	Children     []SelectOption
	SubmenuWidth float64
	Shortcut     string
	Inset        bool
}
```

SelectOption separa o valor enviado ao Go do rótulo exibido.

### UI.OpenSelect

```go
func (ui *UI) OpenSelect(id string) error
```

OpenSelect abre a lista de um controle de seleção habilitado. PopupBounds pode substituir o posicionamento padrão abaixo do elemento acionador; as opções são exibidas em linhas de 32 px.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSelect` usando qualquer um dos nomes acima.
