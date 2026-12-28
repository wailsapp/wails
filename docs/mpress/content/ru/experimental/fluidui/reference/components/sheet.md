---
title: "Боковая панель"
description: "Боковая панель выдвигается от одного из краёв окна для выполнения дополнительной задачи, например настройки параметров, а страница остаётся позади неё. Панель является модальной и закрывается клавишей Escape, кнопкой закрытия или щелчком за её пределами."
slug: "experimental/fluidui/reference/components/sheet"
sourcePath: "experimental/fluidui/reference/components/sheet.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/sheet-dark.webp?theme=dark" alt="Открытая у правого края боковая панель с заголовком «Настройки», описанием, полем ввода отображаемого имени, включённым переключателем уведомлений по электронной почте и кнопкой «Сохранить изменения» поверх затемнённого окна" width="475" height="475">
<img src="/assets/fluidui/reference/sheet-light.webp?theme=light" alt="Открытая у правого края боковая панель с заголовком «Настройки», описанием, полем ввода отображаемого имени, включённым переключателем уведомлений по электронной почте и кнопкой «Сохранить изменения» поверх затемнённого окна" width="475" height="475">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

```go
func sheetExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Open settings", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "settings"}).ID("open"),
		// The children stack under the title and scroll if they need to; a last
		// row of buttons stays at the foot.
		fluidui.NewSheet(fluidui.SheetProps{
			Title:       "Settings",
			Description: "Change how the app looks and behaves.",
			Options:     fluidui.SheetOptions{Side: fluidui.SheetRight, Extent: 320},
		},
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Display name"}),
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
				fluidui.NewSwitch(fluidui.SwitchProps{Checked: true}).ID("notify"),
				fluidui.NewText("Email notifications", fluidui.TextProps{})),
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("Save changes", fluidui.ButtonProps{CloseTarget: "settings"}).ID("save"))).ID("settings"))
}
```

## API

### NewSheet

```go
func NewSheet(props SheetProps, children ...Element) Element
```

NewSheet — это панель, которая выдвигается от края окна. Её обычные дочерние элементы располагаются вертикально под заголовком и описанием с интервалом 16 пикселей и прокручиваются, если их высота превышает доступное пространство. Последний дочерний элемент, представляющий собой строку кнопок, либо дочерний элемент, указанный в FooterID, становится нижним колонтитулом в нижней части панели. Чтобы самостоятельно расположить содержимое, укажите область прокрутки в Options.ContentID. Чтобы разместить дочерние элементы в точных позициях, задайте им Bounds.

### SheetProps

```go
type SheetProps struct {
	Title, Description string
	Options            SheetOptions
	Open, HideClose    bool
	OnOpenChange       func(bool)
}
```

### SheetOptions

```go
type SheetOptions struct {
	Side     SheetSide
	Extent   float64
	FooterID string
	// ContentID names a direct ScrollArea child that the sheet gives the room under
	// its header and above its footer. What it holds is laid out across the sheet,
	// and scrolls when it is taller than that room.
	ContentID string
	// StayOpen ignores presses outside the sheet. Escape still closes it.
	StayOpen bool
}
```

SheetOptions управляет привязанной к области просмотра модальной панелью. По умолчанию Side имеет значение right. Extent необязательно задаёт ширину (для left/right) или высоту (для top/bottom); при нулевом значении используется адаптивная ширина боковой панели из shadcn либо высота содержимого горизонтальной панели. FooterID необязательно указывает непосредственный дочерний элемент FlexKind. Дочерние элементы располагаются вертикально с интервалом 8 пикселей, а нижний колонтитул остаётся на расстоянии 16 пикселей от краёв панели. Text и Content задают заголовок и описание; не указывайте их, если используются собственные дочерние элементы заголовка. Координаты обычных дочерних элементов отсчитываются от внутренней стороны одинарной границы.

### SheetSide

```go
type SheetSide string
```

SheetSide задаёт край области просмотра, к которому прикрепляется боковая панель.

```go
const (
	SheetRight  SheetSide = "right"
	SheetLeft   SheetSide = "left"
	SheetTop    SheetSide = "top"
	SheetBottom SheetSide = "bottom"
)
```

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay отображает диалоговое окно или всплывающую панель, инициирует событие OpenChange и переводит фокус на первый включённый дочерний элемент. При закрытии восстанавливается предыдущий фокус. В диалоговых окнах клавиатурный фокус не может выйти за их пределы.

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay закрывает наложение и все вложенные наложения и списки выбора, не активируя расположенный под ним элемент управления.

Чтобы прочитать описание этого API в терминале, выполните команду `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSheet`, указав любое из приведённых выше имён.
