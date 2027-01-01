---
title: "Caixa de seleção"
description: "Uma caixa de seleção representa uma escolha entre ativado e desativado. Ela também pode ficar em estado indeterminado, no caso de um item pai cujos filhos estejam apenas parcialmente selecionados."
slug: "experimental/fluidui/reference/components/checkbox"
sourcePath: "experimental/fluidui/reference/components/checkbox.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/checkbox-dark.webp?theme=dark" alt="Três caixas de seleção com rótulos: Aceitar os termos e condições, desmarcada; Enviar novidades sobre o produto, marcada; e Selecionar tudo, com um traço indicando o estado indeterminado, acima de um botão Continuar esmaecido" width="371" height="240">
<img src="/assets/fluidui/reference/checkbox-light.webp?theme=light" alt="Três caixas de seleção com rótulos: Aceitar os termos e condições, desmarcada; Enviar novidades sobre o produto, marcada; e Selecionar tudo, com um traço indicando o estado indeterminado, acima de um botão Continuar esmaecido" width="371" height="240">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar da árvore de uma janela que aceite esse tipo de elemento.

```go
func checkboxExample() fluidui.Element {
	next := fluidui.NewButton("Continue", fluidui.ButtonProps{Disabled: true})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox(fluidui.CheckboxProps{
				OnChange: func(accepted bool) { next.Widget.Disabled = !accepted },
			}).ID("terms"),
			fluidui.NewLabel("Accept the terms and conditions").For("terms")),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox(fluidui.CheckboxProps{Checked: true}).ID("news"),
			fluidui.NewLabel("Send me product news").For("news")),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox(fluidui.CheckboxProps{Indeterminate: true}).ID("some"),
			fluidui.NewLabel("Select all (some chosen)").For("some")),
		next)
}
```

## API

### NewCheckbox

```go
func NewCheckbox(props CheckboxProps) Element
```

### CheckboxProps

```go
type CheckboxProps struct {
	Checked, Disabled, Invalid bool
	// Indeterminate displays a mixed selection. Activation checks the checkbox
	// and clears this state. Ignored by switches.
	Indeterminate bool
	OnChange      func(bool)
}
```

Para consultar essa API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCheckbox` com qualquer um dos nomes acima.
