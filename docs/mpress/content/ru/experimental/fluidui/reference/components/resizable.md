---
title: "Изменяемые размеры"
description: "Панели с изменяемыми размерами располагаются рядом или одна над другой, а между ними находятся перетаскиваемые разделители. Для панелей можно задать ограничения размеров и возможность сворачивания; разделителем также можно управлять с клавиатуры."
slug: "experimental/fluidui/reference/components/resizable"
sourcePath: "experimental/fluidui/reference/components/resizable.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/resizable-dark.webp?theme=dark" alt="Две карточки рядом: «Папки» слева и «Сообщение» справа; между ними — разделитель с ручкой для перетаскивания" width="828" height="308">
<img src="/assets/fluidui/reference/resizable-light.webp?theme=light" alt="Две карточки рядом: «Папки» слева и «Сообщение» справа; между ними — разделитель с ручкой для перетаскивания" width="828" height="308">
</figure>

## Пример

Ниже приведён код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить
в любое место дерева окна, где принимается такой элемент.

```go
func resizableExample() fluidui.Element {
	return fluidui.NewResizable(fluidui.ResizableProps{
		Options: fluidui.ResizableOptions{
			WithHandle: true,
			// Sizes are percentages, keyed by the panel's ID.
			Panels: map[string]fluidui.ResizablePanelOptions{
				"folders": {Size: 35, MinSize: 20, MaxSize: 60},
			},
		},
	},
		fluidui.NewCard(fluidui.CardProps{Title: "Folders", Description: "Drag the divider."},
			fluidui.NewText("Inbox, Sent, Drafts", fluidui.TextProps{})),
		fluidui.NewCard(fluidui.CardProps{Title: "Message", Description: "Or focus it and use the arrow keys."},
			fluidui.NewText("Hello, the new build is ready for review.", fluidui.TextProps{})).ID("message")).
		WithFlex(fluidui.FlexStyle{Height: fluidui.Px(180)})
}
```

## API

### NewResizable

```go
func NewResizable(props ResizableProps, panels ...Element) Element
```

### ResizableProps

```go
type ResizableProps struct {
	Options            ResizableOptions
	OnChange, OnCommit func([]ResizablePanelSize)
}
```

### ResizableOptions

```go
type ResizableOptions struct {
	Vertical, WithHandle bool
	KeyboardStep         float64
	Panels               map[string]ResizablePanelOptions
	// contains filtered or unexported fields
}
```

ResizableOptions размещает непосредние дочерние элементы группы как панели с обрезкой содержимого. Ключами Panels служат идентификаторы дочерних элементов; для неуказанных дочерних элементов автоматически назначаются одинаковые размеры без ограничений. При изменении размера группы или окна размеры сохраняются в процентах. Разделителями можно управлять перетаскиванием указателем, клавишами со стрелками (шаг KeyboardStep%, по умолчанию 5), клавишами Home/End и клавишей Enter, которая сворачивает или восстанавливает предшествующую панель. Клавиша Escape отменяет активное перетаскивание.

### ResizablePanelOptions

```go
type ResizablePanelOptions struct {
	Size, MinSize, MaxSize float64
	Collapsible, Collapsed bool
	CollapsedSize          float64
}
```

ResizablePanelOptions описывает процентные доли пространства группы за вычетом её разделителей шириной в один пиксель. Size=0 означает автоматический размер; MaxSize=0 означает 100. Свёрнутая панель использует CollapsedSize, а в остальных случаях её размер остаётся в диапазоне от MinSize до MaxSize.

### ResizablePanelSize

```go
type ResizablePanelSize struct {
	ID        string
	Size      float64
	Collapsed bool
}
```

ResizablePanelSize — один элемент скопированного \[]ResizablePanelSize, передаваемого событиями Change и Commit. Событие Change следует за новой компоновкой; событие Commit завершает изменение размера с помощью указателя или клавиатуры. CancelPointer/Escape восстанавливает исходную компоновку, существовавшую до перетаскивания.

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewResizable`, указав любое из приведённых выше имён.
