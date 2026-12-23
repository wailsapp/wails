---
title: "Удержание для подтверждения"
description: "Кнопка с удержанием для подтверждения защищает от случайного выполнения разрушительного действия: пользователь должен нажать и удерживать её указателем либо клавишей Enter или Пробел, пока индикатор выполнения не заполнится. Если отпустить кнопку раньше, действие отменяется."
slug: "experimental/fluidui/reference/components/hold-to-confirm"
sourcePath: "experimental/fluidui/reference/components/hold-to-confirm.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/hold-to-confirm-dark.webp?theme=dark" alt="Красная кнопка «Удалить проект» над строкой «Нажмите и удерживайте, чтобы удалить»" width="263" height="137">
<img src="/assets/fluidui/reference/hold-to-confirm-light.webp?theme=light" alt="Красная кнопка «Удалить проект» над строкой «Нажмите и удерживайте, чтобы удалить»" width="263" height="137">
</figure>

## Пример

Этот код создаёт показанное выше изображение. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

```go
func holdToConfirmExample() fluidui.Element {
	status := fluidui.NewText("Press and hold to delete", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewHoldToConfirm("Delete project", fluidui.HoldToConfirmProps{
			Variant:   fluidui.Destructive,
			Duration:  1500 * time.Millisecond,
			OnConfirm: func() { status.Widget.Text = "Project deleted" },
			OnCancel:  func() { status.Widget.Text = "Released too soon, nothing deleted" },
		}),
		status)
}
```

## API

### NewHoldToConfirm

```go
func NewHoldToConfirm(text string, props HoldToConfirmProps) Element
```

NewHoldToConfirm создаёт компактную кнопку с подтверждением посредством удержания. Видимый текст кнопки используется как её доступное имя, а также добавляются инструкции по активации указателем, клавиатурой и вспомогательными технологиями.

Сгенерированное состояние является внутренним; смонтируйте Element один раз и вызывайте методы контроллера в UI-горути́не. Используйте Into, чтобы получить доступ к его \*HoldToConfirm.

### HoldToConfirmProps

```go
type HoldToConfirmProps struct {
	Variant     Variant
	Disabled    bool
	Duration    time.Duration
	Description string
	OnConfirm   func()
	OnCancel    func()
}
```

HoldToConfirmProps настраивает разрушительное действие или действие с серьёзными последствиями, которое выполняется только после продолжительного нажатия.

По умолчанию Duration составляет 1.5 с. Нулевое или отрицательное значение выбирает значение по умолчанию; положительная длительность используется в точности как указано. OnConfirm вызывается один раз для каждого удержания по истечении заданной длительности. OnCancel вызывается один раз, если до завершения пользователь отпускает указатель или выводит его за пределы элемента управления, отпускает соответствующую клавишу, переводит фокус, либо если элемент управления становится отключённым, скрытым или переходит в состояние загрузки.

Description переопределяет доступное описание. Сгенерированное описание поясняет как длительность удержания, так и поведение при отмене.

### HoldToConfirm

```go
type HoldToConfirm struct {
	// contains filtered or unexported fields
}
```

HoldToConfirm — сохраняемое действие. Element монтирует его; Progress и Holding предоставляют текущее состояние приложениям и тестам. Нажатия указателем и клавиатурой используют одни и те же часы UI.AnimationTime, поэтому в обоих случаях действие завершается точно по истечении настроенной длительности.

Указатель: нажмите и удерживайте внутри элемента управления; выход за его границы или преждевременное отпускание отменяет действие. Клавиатура: переведите на него фокус и удерживайте Enter или Пробел; отпускание соответствующей клавиши отменяет действие. Потеря фокуса, отключение и скрытые родительские элементы также приводят к отмене.

Во время удержания кнопка визуально заполняется слева направо и показывает процент прошедшего времени. При UI.ReducedMotion заполнение переключается между восьмыми долями вместо непрерывного движения, но длительность удержания и порог завершения не изменяются. После каждого отменённого удержания кратковременно отображается состояние «Отменено». Активация с помощью вспомогательных технологий запускает тот же таймер удержания, а не обходит его.

#### Методы

```go
func (h *HoldToConfirm) Holding() bool
```

Holding сообщает, активно ли сейчас удержание указателем или клавиатурой.

```go
func (h *HoldToConfirm) Progress() float64
```

Progress возвращает текущую долю удержания в диапазоне \[0, 1]. При подтверждении действия значение достигает единицы, а после отпускания или отмены возвращается к нулю.

```go
func (h *HoldToConfirm) Root() *Widget
```

Root возвращает сохраняемый виджет кнопки.

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoldToConfirm`, указав любое из приведённых выше имён.
