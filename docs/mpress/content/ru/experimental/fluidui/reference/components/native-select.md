---
title: "Нативный список выбора"
description: "Нативный список выбора — это собственный раскрывающийся список платформы, отрисовываемый операционной системой. Используйте его, когда важны системный внешний вид или поведение на сенсорных устройствах."
slug: "experimental/fluidui/reference/components/native-select"
sourcePath: "experimental/fluidui/reference/components/native-select.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/native-select-dark.webp?theme=dark" alt="Раскрывающийся список с текстом-заполнителем «Выберите язык» и шевроном, расположенный над строкой «Выберите язык»" width="420" height="147">
<img src="/assets/fluidui/reference/native-select-light.webp?theme=light" alt="Раскрывающийся список с текстом-заполнителем «Выберите язык» и шевроном, расположенный над строкой «Выберите язык»" width="420" height="147">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой объект.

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

NativeSelectProps предоставляет семантику списка выбора в стиле платформы через нативное меню, отрисовываемое с помощью GPU. Это не всплывающее окно, принадлежащее операционной системе, и не элемент select HTML.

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

SelectOption отделяет значение, передаваемое в Go, от отображаемой метки.

Чтобы прочитать описание этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNativeSelect`, указав любое из приведённых выше имён.
