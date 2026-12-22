---
title: "События и действия"
description: "Обрабатывайте щелчки, изменения и нажатия клавиш, выполняйте длительные операции вне потока пользовательского интерфейса и сообщайте об ошибках."
slug: "experimental/fluidui/events"
sourcePath: "experimental/fluidui/events.md"
---

Есть два способа реагировать на действия пользователя. Обработчик, например `OnClick`, запускается сразу в потоке пользовательского интерфейса. Действие, переданное в `Do`, ждёт своей очереди и выполняется вне этого потока.

| | Где выполняется | Для чего использовать |
| --- | --- | --- |
| `OnClick`, `OnChange`, `OnCommit` | поток пользовательского интерфейса | быстрые изменения: задать свойство, открыть что-либо |
| `Do`, `DoWith` | очередь действий окна | операции, которые могут заблокировать выполнение: сохранение файла, вызов сервиса |

Поток пользовательского интерфейса отрисовывает окно и обрабатывает ввод. Если обработчик блокирует этот поток, окно зависает.

## Обработчики

```go
fluidui.Button("Add one").OnClick(func() { count.Set(count.Get() + 1) })

fluidui.Input().OnChange(func(text string) { log.Println("typing:", text) })
fluidui.Input().OnCommit(func(text string) { log.Println("Enter:", text) })
fluidui.Checkbox().OnChange(func(on bool) { log.Println("ticked:", on) })
```

- `OnClick` принимает `func()`.
- `OnChange` запускается при каждом изменении значения. В зависимости от элемента управления он принимает `func(string)`, `func(bool)` или `func(float64)`. Вкладки принимают `func(string)`, а аккордеон — `func([]string)`. Для большинства элементов управления функция любого другого типа вызывает панику.
- `OnCommit` запускается по завершении редактирования: при нажатии Enter в однострочном поле или при отпускании ползунка.
- У некоторых элементов есть собственные обработчики, например `OnScroll`, `OnOpenChange` и `OnFileDrop`. У списка есть `OnRow`. `OnFileDrop` и `OnRow` выполняются в очереди действий.

Обработчик запускается **до того, как** привязки запишут новое значение. В `OnChange` используйте аргумент. Свойство, привязанное к тому же элементу управления, всё ещё содержит старое значение. Действие запускается после записи, поэтому считывает новое значение.

## Действия

```go
fluidui.Button("Save").Do(func() error {
	return saveFile(document.Get())
})
```

`Do` запускает свою функцию при использовании элемента управления: при щелчке по кнопке, нажатии Enter в однострочном поле, отпускании ползунка либо изменении флажка, переключателя, списка выбора и подобных элементов. Применение к элементу, с которым нечего делать, например к строке текста, является ошибкой.

- У каждого окна одна очередь. Действия выполняются по одному в порядке возникновения. Медленное действие не замораживает окно, но следующие за ним действия ждут.
- Если действие продолжает выполняться спустя 10 секунд, появляется всплывающее уведомление «Выполнение продолжается». Действие при этом не прекращается.
- Если в очереди ожидают 256 действий, новые действия отклоняются.

Действие считывает значения в момент запуска, то есть уже после того, как пользователь мог ввести что-то другое. `DoWith` получает значение, которое было задано в момент нажатия кнопки:

```go
fluidui.Button("Save").DoWith(fluidui.With(title, func(text string) error {
	return saveFile(text)
}))
```

## Возврат к пользовательскому интерфейсу

Чтобы изменить содержимое экрана из действия или любой горутины, задайте свойство. Всё остальное сделают привязки.

Если требуемое изменение нельзя выразить свойством, например при перемещении фокуса, используйте `Post`. Он выполняет функцию в потоке пользовательского интерфейса, и его можно вызвать из любой горутины:

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

После закрытия окна `Post` возвращает `false`.

### Доступ к окну из кода

`ui` — это `*fluidui.UI` окна. `window.WithView` передаёт его вам до отображения окна:

```go
var ui *fluidui.UI

content := window.Content(form, window.WithView(func(v *window.View) {
	ui = v.UI
}))
```

У каждого окна он свой, поэтому используйте отдельную переменную для каждого окна.

## Ошибки

Верните ошибку из действия, и пользователь увидит всплывающее уведомление с заголовком «Не удалось выполнить операцию» и текстом ошибки. Последующие действия продолжат выполняться. Паника в действии обрабатывается таким же образом.

Чтобы обрабатывать сбои самостоятельно, задайте `OnActionError` и верните `true`, если вы уже уведомили пользователя. Верните `false`, чтобы сохранить всплывающее уведомление. Задайте его до отображения окна:

```go
window.Content(form, window.WithView(func(v *window.View) {
	v.UI.OnActionError = func(failure *fluidui.ActionError) bool {
		log.Print(failure)
		status.Set("Could not save: " + failure.Err.Error())
		return true
	}
}))
```

Он может выполняться в любой горутине, поэтому внутри него только задавайте свойства или вызывайте `Post`. Он также получает отчёт через 10 секунд: `errors.Is(failure, fluidui.ErrActionStalled)` указывает, что именно произошло.

Обработчики, например `OnClick`, ничего не возвращают. Сообщайте об их сбоях с помощью свойства.

Работа, не являющаяся действием, например запущенная вами горутина, может сообщать об ошибках таким же
образом с помощью `ReportError`, который безопасно вызывать из любой горутины. `ui` — это пользовательский интерфейс окна из раздела
[Доступ к окну из вашего кода](#----):

```go
go func() {
	if err := syncNow(); err != nil {
		ui.ReportError("sync", err) // OnActionError hears it, or a toast shows it
	}
}()
```

## Сочетания клавиш

Чтобы сочетание клавиш запускало ваш код, добавьте `KeyBindings` в параметры окна:

```go
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "form", Width: 420, Height: 220,
	Content: content,
	KeyBindings: map[string]func(application.Window){
		"CmdOrCtrl+S": func(application.Window) {
			ui.Post(func() {
				ui.Enqueue(fluidui.Action{Name: "save", Run: save})
			})
		},
	},
})
```

Привязка клавиш выполняется в отдельной горутине, а не в потоке пользовательского интерфейса. `Enqueue` помещает работу в ту же очередь, что и `Do`, и должен вызываться в потоке пользовательского интерфейса — поэтому используется `Post`. `app.KeyBinding` и клавиши быстрого доступа меню тоже работают. Если клавишу вводят в поле, её обрабатывает само поле.

`UI.OnKey` получает нажатия клавиш в потоке пользовательского интерфейса до привязок клавиш окна. Верните `true`, если вы обработали нажатие. Задайте его в `window.WithView`:

```go
v.UI.OnKey = func(key fluidui.Key, mods fluidui.Modifiers) bool {
	if key == fluidui.KeyF5 {
		refresh.Set(true)
		return true
	}
	return false
}
```

Открытое меню или диалоговое окно получает нажатие первым; то же относится к виджету в фокусе, если он обрабатывает эту клавишу. Если для такой клавиши, как Enter или Backspace, вернуть `true`, поле в фокусе её не получит.

## Длительные операции, прогресс и отмена

`fluidui.Job` выполняет длительную работу как отменяемое действие и отображает ход её выполнения. `job.Run` создаёт действие для `Do`. Ваша функция получает `context.Context`, который завершается при вызове `job.Cancel`, и функцию, задающую `job.Progress` в диапазоне от 0 до 1. Пока действие выполняется, `job.Running` имеет значение true. Привяжите оба свойства.

Кнопка отмены должна использовать `OnClick`. В противном случае действие ожидало бы в очереди за работой, которую оно должно остановить. Если работа прекращается из-за отмены и возвращает ошибку контекста, это не считается сбоем, поэтому всплывающее уведомление не появляется.

Эта программа имитирует экспорт файла. Сначала установите флажок, чтобы увидеть ошибку.

<!-- compile: events -->
```go
package main

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const failBox = "fail"

func main() {
	job := fluidui.NewJob()
	fail := fluidui.NewProperty(false)
	status := fluidui.NewProperty("Ready")
	idle := fluidui.Computed(job.Running, func(b bool) bool { return !b })

	export := job.Run(func(ctx context.Context, progress func(float64)) error {
		status.Set("Exporting")
		const steps = 20
		for step := 1; step <= steps; step++ {
			select {
			case <-ctx.Done():
				status.Set("Cancelled")
				return ctx.Err()
			case <-time.After(200 * time.Millisecond): // the slow part
			}
			if step == steps/2 && fail.Get() {
				status.Set("Failed")
				return errors.New("the disk is full")
			}
			progress(float64(step) / steps)
		}
		status.Set("Exported")
		return nil
	})

	exporter := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(status).FontSize(24),
			fluidui.NewProgress(0).BindNumber(job.Progress).Fluid(),
			fluidui.FlexRow(
				fluidui.Button("Export").BindEnabled(idle).Do(export),
				fluidui.Button("Cancel").Variant(fluidui.Outline).BindEnabled(job.Running).
					OnClick(job.Cancel),
			).Gap(8),
			fluidui.FlexRow(
				fluidui.Checkbox().ID(failBox).BindChecked(fail),
				fluidui.NewLabel("Make it fail").For(failBox),
			).Gap(8),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "export",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "export", Width: 420, Height: 260,
		Content: window.Content(exporter),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- Работа выполняется вне потока пользовательского интерфейса, поэтому она может ожидать, а окно при этом остаётся отзывчивым.
- `job.Running` включает **Отмена** на время выполнения, а `idle` отключает **Экспорт**.
- Работа ожидает с помощью `select`, поэтому отмена обнаруживается сразу, а не после следующего шага.
- Возвращённая ошибка отображается как всплывающее уведомление. Отмена — нет.

Задача является действием, поэтому последующие действия окна ожидают, пока она выполняется, а через десять секунд
появляется всплывающее уведомление «Работа продолжается». Поэтому `idle` отключает **Экспорт**: повторное нажатие
ожидало бы в очереди, а после завершения первого экспорта запустило бы его снова. Закрытие окна
не отменяет работу: если при закрытии окна её нужно остановить, вызовите `job.Cancel`.

Работу, которая не должна задерживать другие действия, можно выполнять в собственной горутине, запущенной из `OnClick`. Сообщайте о её ошибках с помощью `ReportError`, как описано выше.

Далее: [Списки, формы и данные](/experimental/fluidui/notes-app/)
