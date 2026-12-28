---
title: "Диалог предупреждения"
description: "Диалог предупреждения просит пользователя подтвердить необратимое действие. Он является модальным, не реагирует на щелчки за его пределами и, если CancelID указывает на кнопку отмены, устанавливает на неё фокус, чтобы нажатие Enter не привело к случайному подтверждению."
slug: "experimental/fluidui/reference/components/alert-dialog"
sourcePath: "experimental/fluidui/reference/components/alert-dialog.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/alert-dialog-dark.webp?theme=dark" alt="Открытый диалог предупреждения с вопросом «Удалить этот проект?», предупреждением о необратимости действия и кнопками «Отмена» и «Удалить» поверх затемнённого окна с кнопкой «Удалить проект»" width="840" height="324">
<img src="/assets/fluidui/reference/alert-dialog-light.webp?theme=light" alt="Открытый диалог предупреждения с вопросом «Удалить этот проект?», предупреждением о необратимости действия и кнопками «Отмена» и «Удалить» поверх затемнённого окна с кнопкой «Удалить проект»" width="840" height="324">
</figure>

## Пример

Этот код сформировал показанное выше изображение. Он возвращает `Element`, который можно поместить
в любое место дерева окна, где принимается такой объект.

```go
func alertDialogExample() fluidui.Element {
	status := fluidui.NewText("Project kept", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Delete project", fluidui.ButtonProps{Variant: fluidui.Destructive, Trigger: "confirm"}),
		status,
		// Cancel gets the focus first, so Enter never confirms by accident.
		fluidui.NewAlertDialog(fluidui.AlertDialogProps{
			Title:       "Delete this project?",
			Description: "This removes all 14 files and cannot be undone.",
			Options:     fluidui.AlertDialogOptions{CancelID: "cancel", FooterID: "confirm-footer"},
		},
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("Cancel", fluidui.ButtonProps{Variant: fluidui.Outline, CloseTarget: "confirm"}).ID("cancel"),
				fluidui.NewButton("Delete", fluidui.ButtonProps{Variant: fluidui.Destructive, CloseTarget: "confirm",
					OnClick: func() { status.Widget.Text = "Project deleted" }})).ID("confirm-footer")).ID("confirm"))
}
```

## API

### NewAlertDialog

```go
func NewAlertDialog(props AlertDialogProps, children ...Element) Element
```

NewAlertDialog создаёт диалог подтверждения с заголовком, описанием и кнопками. Если FooterID не задан, нижним колонтитулом становится единственная строка либо последняя строка с кнопками, а для кнопок без строки такая строка создаётся. См. AlertDialog.

### AlertDialogProps

```go
type AlertDialogProps struct {
	Title, Description string
	Options            AlertDialogOptions
	Open               bool
	OnOpenChange       func(bool)
}
```

### AlertDialogOptions

```go
type AlertDialogOptions struct {
	Small    bool
	CancelID string
	FooterID string
}
```

AlertDialogOptions настраивает модальный диалог подтверждения. CancelID указывает на активный дочерний элемент, который получает начальный фокус независимо от порядка добавления. Если доступного элемента отмены нет, фокус получает сам модальный диалог. Для закрытия кнопки могут использовать CloseTarget. Нажатия указателем за пределами диалога никогда его не закрывают. FooterID может указывать на непосредственный дочерний элемент FlexKind; его адаптивное расположение соответствует AlertDialogFooter. Параметр Small включает компактный центрированный вариант shadcn размером 320 пикселей.

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay показывает диалоговое или всплывающее окно, генерирует OpenChange и переводит фокус на первый активный дочерний элемент. При закрытии восстанавливается предыдущий фокус. Диалоговые окна удерживают фокус клавиатуры внутри себя.

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay закрывает оверлей и все вложенные оверлеи и элементы выбора, не активируя расположенный под ним элемент управления.

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAlertDialog`, указав любое из приведённых выше имён.
