---
title: "Seleção nativa"
description: "Um seletor nativo é uma lista suspensa que recebe uma lista simples de opções e se comporta como um seletor da plataforma. É um menu renderizado pela GPU junto com o restante da janela, e não pelo sistema operacional."
slug: "experimental/fluidui/reference/components/native-select"
sourcePath: "experimental/fluidui/reference/components/native-select.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/native-select-dark.webp?theme=dark" alt="Uma caixa de seleção suspensa com o texto indicativo Escolha um idioma e uma seta, acima da linha Selecione um idioma" width="420" height="147">
<img src="/assets/fluidui/reference/native-select-light.webp?theme=light" alt="Uma caixa de seleção suspensa com o texto indicativo Escolha um idioma e uma seta, acima da linha Selecione um idioma" width="420" height="147">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que você pode inserir
em qualquer lugar da árvore de uma janela que aceite esse tipo.

```go
func nativeSelectExample() fluidui.Element {
	status := fluidui.NewText("Pick a language", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(260)},
		fluidui.NewNativeSelect(fluidui.NativeSelectProps{
			Placeholder: "Choose a language",
			Options: []fluidui.SelectOption{
				{Value: "go", Label: "Go"},
				{Value: "rust", Label: "Rust"},
				{Value: "ts", Label: "TypeScript"},
			},
			OnChange: func(language string) { status.Widget.Text = "Selected: " + language },
		}),
		status)
}
```

## API

### NewNativeSelect

```go
func NewNativeSelect(props NativeSelectProps) Element
```

### NativeSelectProps

```go
type NativeSelectProps struct {
	Options            []SelectOption
	Value, Placeholder string
	Disabled, Invalid  bool
	OnChange           func(string)
}
```

NativeSelectProps disponibiliza a semântica de seleção no estilo da plataforma por meio do menu nativo renderizado pela GPU. Não se trata de um menu pop-up controlado pelo sistema operacional nem de um elemento select do HTML.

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

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNativeSelect` usando qualquer um dos nomes acima.
