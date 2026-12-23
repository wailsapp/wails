---
title: "Диалоговое окно"
description: "Диалог — это окно поверх приложения, которое удерживает фокус до закрытия. Кнопка открывает диалог, если он указан в её свойстве Trigger, а клавиша Escape, кнопка закрытия или кнопка, в свойстве CloseTarget которой указан этот диалог, закрывает его. Нажатие за пределами диалога также закрывает его, если не задано свойство StayOpen."
slug: "experimental/fluidui/reference/components/dialog"
sourcePath: "experimental/fluidui/reference/components/dialog.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/dialog-dark.webp?theme=dark" alt="Открытое диалоговое окно с заголовком «Редактирование профиля», описанием, текстовым полем и кнопкой «Готово» поверх затемнённого окна с открывшей его кнопкой «Открыть диалоговое окно»" width="840" height="319">
<img src="/assets/fluidui/reference/dialog-light.webp?theme=light" alt="Открытое диалоговое окно с заголовком «Редактирование профиля», описанием, текстовым полем и кнопкой «Готово» поверх затемнённого окна с открывшей его кнопкой «Открыть диалоговое окно»" width="840" height="319">
</figure>

## Пример

Ниже приведён код, создавший изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

```go
func dialogExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Open dialog", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "dialog"}).ID("open"),
		fluidui.NewDialog(fluidui.DialogProps{
			Title:       "Edit profile",
			Description: "Make changes to your profile, then choose Done.",
			Options:     fluidui.DialogOptions{ContentID: "dialog-body"},
		},
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(280)},
				fluidui.NewInput(fluidui.InputProps{Placeholder: "Your name"}).ID("name"),
				fluidui.NewButton("Done", fluidui.ButtonProps{CloseTarget: "dialog"})).ID("dialog-body")).ID("dialog"))
}
```

## API

### NewDialog

```go
func NewDialog(props DialogProps, children ...Element) Element
```

NewDialog размещает диалоговое окно по центру области просмотра. Обычные дочерние элементы образуют вертикальный стек содержимого с промежутком 16 px. ContentID задаёт пользовательский контейнер содержимого; FooterID оставляет именованный нижний колонтитул за пределами этого стека. Если FooterID не задан, нижним колонтитулом становится последний дочерний элемент, представляющий собой ряд кнопок. При использовании ManualPosition дочерние элементы и Bounds применяются в переданном виде.

Высота диалогового окна определяется его заголовком, содержимым и нижним колонтитулом, но не превышает высоту окна за вычетом отступа 16 px. При превышении этой высоты содержимое прокручивается внутри области прокрутки ID::scroll, которая становится Options.ContentID, а заголовок и нижний колонтитул остаются на месте. Если для диалогового окна задано свойство Height, вместо этого используется указанная высота.

### DialogProps

```go
type DialogProps struct {
	Title, Description string
	Options            DialogOptions
	Open, HideClose    bool
	OnOpenChange       func(bool)
}
```

### DialogOptions

```go
type DialogOptions struct {
	ContentID      string
	FooterID       string
	ManualPosition bool
	// StayOpen ignores presses outside the dialog. Escape still closes it.
	StayOpen bool
}
```

DialogOptions использует центрированное позиционирование shadcn относительно области просмотра. Начиная с точки останова 640 px ширина по умолчанию ограничена 512 px, а ниже этой точки по бокам остаются поля 16 px. Height охватывает заголовок, дочерние элементы и необязательный гибкий дочерний элемент FooterID. ContentID может задавать имя непосредственного дочернего flex-элемента или области прокрутки; такой элемент заполняет пространство между заголовком и нижним колонтитулом, имеет боковые внутренние отступы 24 px и промежутки 16 px. Область прокрутки без собственного Height принимает высоту своего содержимого, а диалоговое окно увеличивается вместе с ней, но не превышает высоту окна за вычетом полей 16 px. При превышении этой высоты область прокрутки прокручивается, а заголовок и нижний колонтитул остаются на месте. Если высота диалогового окна задана через Height, MinHeight, MaxHeight или высоту Bounds, вместо этого используется заданная высота. Пока диалоговое окно открыто, при изменении высоты его содержимого оно плавно принимает новый размер, сохраняя положение своего центра. Координаты дочерних элементов отсчитываются от внутренней стороны границы, как у панелей и предупреждающих диалоговых окон. ManualPosition сохраняет переданные Bounds и координаты относительно предка.

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay показывает диалоговое окно или всплывающий элемент, генерирует событие OpenChange и переводит фокус на первый включённый дочерний элемент. При закрытии восстанавливается предыдущий фокус. Диалоговые окна удерживают клавиатурный фокус в своих пределах.

Чтобы прочитать описание этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDialog`, указав любое из приведённых выше имён.
