---
title: "Флажок"
description: "Флажок позволяет выбрать один из двух вариантов: включено или выключено. Он также может находиться в неопределённом состоянии, если выбраны лишь некоторые дочерние элементы родительского элемента."
slug: "experimental/fluidui/reference/components/checkbox"
sourcePath: "experimental/fluidui/reference/components/checkbox.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/checkbox-dark.webp?theme=dark" alt="Три флажка с подписями: снятый «Принять условия», установленный «Присылать мне новости о продукте» и «Выбрать все» с чёрточкой, обозначающей неопределённое состояние; ниже расположена затенённая кнопка «Продолжить»" width="371" height="240">
<img src="/assets/fluidui/reference/checkbox-light.webp?theme=light" alt="Три флажка с подписями: снятый «Принять условия», установленный «Присылать мне новости о продукте» и «Выбрать все» с чёрточкой, обозначающей неопределённое состояние; ниже расположена затенённая кнопка «Продолжить»" width="371" height="240">
</figure>

## Пример

Этот код сформировал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, где принимается такой элемент.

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

Чтобы просмотреть документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCheckbox`, указав любое из приведённых выше имён.
