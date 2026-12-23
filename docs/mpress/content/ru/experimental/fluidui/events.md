---
title: "События и действия"
description: "Обрабатывайте щелчки, изменения и нажатия клавиш, выполняйте длительные операции вне потока пользовательского интерфейса и сообщайте об ошибках."
slug: "experimental/fluidui/events"
sourcePath: "experimental/fluidui/events.md"
---

Реагировать на действия пользователя можно двумя способами. Обработчик, например `OnClick`, запускается сразу в потоке пользовательского интерфейса. Действие, переданное в `Do`, ждёт своей очереди и выполняется вне этого потока.

| | Где выполняется | Для чего использовать |
| --- | --- | --- |
| `OnClick`, `OnChange`, `OnCommit` | поток пользовательского интерфейса | быстрые изменения: задать свойство, открыть что-либо |
| `Do`, `DoWith` | очередь действий окна | операции, которые могут заблокировать выполнение: сохранение файла, вызов сервиса |

Поток пользовательского интерфейса отрисовывает окно и обрабатывает ввод. Блокирующий обработчик замораживает окно.

## Обработчики

```go
fluidui.Button("Add one").OnClick(func() { count.Set(count.Get() + 1) })

fluidui.Input().OnChange(func(text string) { log.Println("typing:", text) })
fluidui.Input().OnCommit(func(text string) { log.Println("Enter:", text) })
fluidui.Checkbox().OnChange(func(on bool) { log.Println("ticked:", on) })
```

- `OnClick` принимает `func()`.
- `OnChange` запускается при каждом изменении значения. Он принимает `func(string)`, `func(bool)` или `func(float64)` — в соответствии с элементом управления. Для вкладок требуется `func(string)`, а для аккордеона — `func([]string)`. Функция любого другого типа вызывает панику для большинства элементов управления.
- `OnCommit` запускается после завершения редактирования: при нажатии Enter в однострочном поле или отпускании ползунка.
- Некоторые элементы имеют собственные обработчики, например `OnScroll`, `OnOpenChange` и `OnFileDrop`. У списка есть `OnRow`. `OnFileDrop` и `OnRow` выполняются в очереди действий.

Обработчик запускается **до того, как** привязки запишут новое значение. В `OnChange` используйте аргумент. Свойство, привязанное к тому же элементу управления, всё ещё содержит старое значение. Действие выполняется после записи, поэтому считывает новое значение.

## Действия

```go
fluidui.Button("Save").Do(func() error {
	return saveFile(document.Get())
})
```

`Do` запускает свою функцию при использовании элемента управления: щелчке по кнопке, нажатии Enter в однострочном поле, отпускании ползунка либо изменении флажка, переключателя, списка выбора и подобных элементов. Если с элементом невозможно выполнить действие, как в случае со строкой текста, возникает ошибка.

- У каждого окна одна очередь. Действия выполняются по одному в порядке их возникновения. Медленное действие не замораживает окно, но следующие за ним действия ждут.
- Если действие всё ещё выполняется через 10 секунд, появляется всплывающее уведомление «Выполнение продолжается». Само действие продолжает выполняться.
- Если в очереди ожидают 256 действий, новые действия отклоняются.

Действие считывает значения при запуске, а к этому моменту пользователь уже мог ввести что-то другое. `DoWith` принимает значение, которое было актуально в момент нажатия кнопки:

```go
fluidui.Button("Save").DoWith(fluidui.With(title, func(text string) error {
	return saveFile(text)
}))
```

## Возврат к пользовательскому интерфейсу

Чтобы из действия или любой горутины изменить содержимое экрана, задайте свойство. Остальное сделают привязки.

Если требуемое изменение нельзя выразить свойством, например при перемещении фокуса, используйте `Post`. Этот метод запускает функцию в потоке пользовательского интерфейса, и его можно вызывать из любой горутины:

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

После закрытия окна `Post` возвращает `false`.

### Доступ к окну из кода

`ui` — это `*fluidui.UI` окна. `window.WithView` передаёт его вам до показа окна:

```go
var ui *fluidui.UI

content := window.Content(form, window.WithView(func(v *window.View) {
	ui = v.UI
}))
```

У каждого окна он свой, поэтому используйте отдельную переменную для каждого окна.

## Ошибки

Верните ошибку из действия, и пользователь увидит всплывающее уведомление с заголовком «Не удалось выполнить действие» и текстом ошибки. Последующие действия продолжат выполняться. Паника в действии обрабатывается таким же образом.

Чтобы обрабатывать сбои самостоятельно, задайте `OnActionError` и верните `true`, если вы уже сообщили пользователю. Верните `false`, чтобы сохранить всплывающее уведомление. Задайте этот обработчик до показа окна:

```go
window.Content(form, window.WithView(func(v *window.View) {
	v.UI.OnActionError = func(failure *fluidui.ActionError) bool {
		log.Print(failure)
		status.Set("Could not save: " + failure.Err.Error())
		return true
	}
}))
```

Он может выполняться в любой горутине, поэтому внутри него только задавайте свойства или вызывайте `Post`. Он также получает сообщение по истечении 10 секунд: `errors.Is(failure, fluidui.ErrActionStalled)` позволяет определить, какое именно сообщение получено.

Обработчики, например `OnClick`, ничего не возвращают. Сообщайте об их сбоях с помощью свойства.

Операция, не являющаяся действием, например ваша собственная горутина, может сообщать об ошибках тем же способом с помощью `ReportError`, который безопасно вызывать из любой горутины. `ui` — это пользовательский интерфейс окна из раздела [Доступ к окну из кода](#----):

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

Привязка клавиш выполняется в собственной горутине, а не в потоке пользовательского интерфейса. `Enqueue` помещает операцию в ту же очередь, что и `Do`, и должен вызываться в потоке пользовательского интерфейса, поэтому здесь используется `Post`. `app.KeyBinding` и клавиши быстрого доступа меню также поддерживаются. Если клавиша используется для ввода в поле, её обрабатывает само поле.

`UI.OnKey` получает нажатия клавиш в потоке пользовательского интерфейса до привязок клавиш окна. Если нажатие обработано, верните `true`. Задайте этот обработчик в `window.WithView`:

```go
v.UI.OnKey = func(key fluidui.Key, mods fluidui.Modifiers) bool {
	if key == fluidui.KeyF5 {
		refresh.Set(true)
		return true
	}
	return false
}
```

Открытое меню или диалоговое окно получает нажатие первым; то же относится к находящемуся в фокусе виджету, который обрабатывает эту клавишу. Если вернуть `true` для такой клавиши, как Enter или Backspace, находящееся в фокусе поле её не получит.

## События Wails

Окну FluidUI не нужны события, чтобы изменять своё содержимое: для этого служит свойство. События Wails по-прежнему доступны для происходящего за пределами окна, как и в любом приложении Wails. `app.Event.On` получает пользовательское событие от сервиса, другого окна или веб-страницы, а `OnWindowEvent` — собственные события окна, например событие получения фокуса:

```go
status := fluidui.NewProperty("Waiting")

app.Event.On("sync-finished", func(e *application.CustomEvent) {
	status.Set("Synced")
})

w := app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title:   "events",
	Content: window.Content(func() fluidui.Element { return fluidui.Text("").BindText(status) }),
})
w.OnWindowEvent(events.Common.WindowFocus, func(*application.WindowEvent) {
	status.Set("Focused")
})
```

Функция обратного вызова выполняется в собственной горутине, а не в потоке пользовательского интерфейса, поэтому задавайте в ней свойство, как в этом примере, либо используйте `Post`. Чтобы уведомить другие компоненты, вызовите `app.Event.Emit("name", data)` из действия или обработчика. Его также получит веб-окно того же приложения: см. раздел [Совместное использование веб-окон и окон FluidUI](/experimental/fluidui/windows/#web-and-fluidui-windows-together).

## Длительные операции, ход выполнения и отмена

`fluidui.Job` выполняет длительную операцию как отменяемое действие и отображает ход её выполнения. `job.Run` создаёт действие для `Do`. Ваша операция получает `context.Context`, который завершается методом `job.Cancel`, и функцию, задающую `job.Progress` в диапазоне от 0 до 1. Во время выполнения `job.Running` имеет значение true. Привяжите оба значения.

Кнопка отмены должна использовать `OnClick`. Действие ожидало бы в очереди после операции, которую оно должно остановить. Если операция прекращается из-за отмены и возвращает ошибку контекста, это не считается сбоем, поэтому всплывающее уведомление не появляется.

Эта программа имитирует экспорт файла. Чтобы увидеть сбой, сначала установите флажок.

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

- Операция выполняется вне потока пользовательского интерфейса, поэтому может ждать, а окно остаётся отзывчивым.
- `job.Running` включает кнопку **Отмена** на время выполнения, а `idle` отключает кнопку **Экспорт**.
- Операция ожидает с помощью `select`, поэтому обнаруживает отмену сразу, а не после следующего шага.
- Возвращённая ошибка отображается во всплывающем уведомлении. При отмене уведомление не появляется.

Задача является действием, поэтому последующие действия окна ждут, пока она выполняется, а через десять секунд об этом сообщает всплывающее уведомление «Выполнение продолжается». Поэтому `idle` отключает кнопку **Экспорт**: повторное нажатие ожидало бы в очереди и снова запустило бы экспорт после завершения первого. Закрытие окна не отменяет операцию: если она должна остановиться, вызовите `job.Cancel` при закрытии окна.

Операцию, которая не должна задерживать другие действия, можно выполнять в собственной горутине, запущенной из `OnClick`. Сообщайте о её ошибках с помощью `ReportError`, как показано выше.

Далее: [Списки, формы и данные](/experimental/fluidui/notes-app/)
