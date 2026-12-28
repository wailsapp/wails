---
title: "Клавиша клавиатуры"
description: "Kbd отображает клавишу, чтобы в справочном тексте и меню можно было показать сочетание клавиш в виде клавиш, которые нажимает пользователь. Используйте отдельный Kbd для каждой клавиши."
slug: "experimental/fluidui/reference/components/kbd"
sourcePath: "experimental/fluidui/reference/components/kbd.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/kbd-dark.webp?theme=dark" alt="Две строки текста, после каждой из которых показаны клавиши: «Сохранить» с клавишами Ctrl и S, а также «Палитра команд» с клавишами Command, Shift и P" width="308" height="118">
<img src="/assets/fluidui/reference/kbd-light.webp?theme=light" alt="Две строки текста, после каждой из которых показаны клавиши: «Сохранить» с клавишами Ctrl и S, а также «Палитра команд» с клавишами Command, Shift и P" width="308" height="118">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, где принимается такой объект.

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

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewKbd`, указав любое из приведённых выше имён.
