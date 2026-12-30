---
title: "Выбор цвета"
description: "Компонент выбора цвета позволяет выбрать цвет с помощью квадрата насыщенности и яркости и ползунка оттенка; также доступны поле шестнадцатеричного значения и необязательный альфа-канал. NewColorPicker возвращает контроллер, который можно преобразовать в элемент."
slug: "experimental/fluidui/reference/components/color-picker"
sourcePath: "experimental/fluidui/reference/components/color-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/color-picker-dark.webp?theme=dark" alt="Компонент выбора цвета с фиолетовым квадратом насыщенности, ползунком оттенка и полем шестнадцатеричного значения 7C3AED, над строкой Accent #7C3AED" width="403" height="408">
<img src="/assets/fluidui/reference/color-picker-light.webp?theme=light" alt="Компонент выбора цвета с фиолетовым квадратом насыщенности, ползунком оттенка и полем шестнадцатеричного значения 7C3AED, над строкой Accent #7C3AED" width="403" height="408">
</figure>

## Пример

Это код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить в любое место, где дерево окна принимает такой элемент.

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

NewColorPicker создаёт компонент выбора оттенка, насыщенности и значения с полем шестнадцатеричного значения; начальный цвет задаётся в options.Color. Поместите его в дерево с помощью Element или Widgets для AddTree, а для чтения и задания цвета используйте Color и SetColor.

### ColorPickerOptions

```go
type ColorPickerOptions struct {
	Color              color.NRGBA
	Alpha, Compact     bool
	OnChange, OnCommit func(color.NRGBA)
}
```

ColorPickerOptions настраивает отрисовываемый на GPU компонент выбора цвета HSV. Alpha включает шкалу непрозрачности и восьмизначные шестнадцатеричные значения. Compact отображает образец цвета и поле шестнадцатеричного значения, по нажатию на которые компонент выбора открывается во всплывающем окне. OnChange сообщает об изменениях в реальном времени; OnCommit — о завершённом жесте указателя, шаге с клавиатуры или допустимом изменении шестнадцатеричного значения. Отмена действия указателя восстанавливает цвет, с которого начался жест, без его фиксации.

### ColorPicker

```go
type ColorPicker struct {
	// contains filtered or unexported fields
}
```

ColorPicker хранит независимое от средства отрисовки состояние одного подключённого компонента выбора цвета. Widgets связывает его с одним деревом пользовательского интерфейса. Все методы и обратные вызовы выполняются в горутине этого пользовательского интерфейса.

#### Методы

```go
func (p *ColorPicker) BindValue(r Ref[string]) (unbind func(), err error)
```

BindValue устанавливает двустороннюю связь между компонентом выбора и r, содержащим цвет в шестнадцатеричном формате, аналогично тому, как Element.BindValue связывает элемент управления. Компонент выбора не является Element: он получает доступ к дереву через Widgets, поэтому вызывайте этот метод после их регистрации и в потоке пользовательского интерфейса. Пустое значение не изменяет цвет.

```go
func (p *ColorPicker) Color() color.NRGBA
```

```go
func (p *ColorPicker) Element(id string) Element
```

Element представляет компонент выбора как элемент, который можно поместить в дерево подобно любому другому; id используется как его ID. Компонент выбора связывается с тем пользовательским интерфейсом, в который добавлено дерево. Как и Widgets, одновременно он предназначен только для одного подключённого дерева.

```go
func (p *ColorPicker) Open()
```

Open открывает всплывающее окно Compact-компонента выбора под его образцом цвета (или закрывает его).

```go
func (p *ColorPicker) SetColor(value color.NRGBA)
```

SetColor обновляет компонент выбора без вызова обратных функций. Для ахроматических цветов сохраняется последний оттенок, поэтому перетаскивание через белый или чёрный цвет не сбрасывает его.

```go
func (p *ColorPicker) Widgets(app *UI, id, parent string) []*Widget
```

Widgets возвращает определения в порядке от родителя к дочерним элементам для AddTree или Replace. Первый виджет — это flex-контейнер, положение и ширину которого может изменить вызывающий код. Одновременно связывайте каждый экземпляр ColorPicker только с одним подключённым деревом.

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewColorPicker`, указав любое из приведённых выше имён.
