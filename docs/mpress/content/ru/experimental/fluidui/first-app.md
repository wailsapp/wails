---
title: "Быстрый старт"
description: "Соберите приложение fluid-starter по частям: приложение Wails, окно FluidUI, компоновку, состояние и действие."
slug: "experimental/fluidui/first-app"
sourcePath: "experimental/fluidui/first-app.md"
---

Если вы уже писали приложение Wails, почти всё это вам знакомо. FluidUI изменяет содержимое окна, но не окружающее его приложение. На этой странице приложение `fluid-starter` собирается по частям и объясняется назначение каждой строки.

`wails3 init -n hello -t fluid-starter` предоставляет готовый файл `main.go`. Чтобы выполнять инструкции по ходу чтения, очистите `main` и добавляйте каждую часть по очереди.

## Приложение

```go
app := application.New(application.Options{
	Name: "hello",
	Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
})
if err := app.Run(); err != nil {
	log.Fatal(err)
}
```

- `application.New` и `app.Run` такие же, как в любом приложении Wails. Меню, диалоговые окна, сервисы и события работают как обычно.
- `Assets` не задан. Окно FluidUI самостоятельно отрисовывает свои виджеты, поэтому обслуживать веб-интерфейс не требуется.
- Строка `Mac` предписывает macOS завершить приложение после закрытия последнего окна. Windows и Linux и без этого работают так же.

## Окно

Перед `app.Run` создайте окно:

```go
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "hello", Width: 420, Height: 220,
	Content: window.Content(func() fluidui.Element {
		return fluidui.Text("Who are you?")
	}),
})
```

- `NewFluidUIWindow` заменяет `NewWithOptions`. Здесь используются знакомые вам параметры из `WebviewWindowOptions`, кроме тех, которые имеют смысл только для веб-страницы.
- `Content` заменяет `URL`. Это функция, которая возвращает содержимое окна. `window.Content` запускает её один раз для каждого окна перед первым кадром.
- `fluidui.Text` — это элемент: один виджет, в данном случае строка текста.

Запустите `wails3 dev` — откроется окно с вопросом.

## Компоновка

Замените `Text` столбцом из трёх виджетов:

```go
return fluidui.FlexColumn(
	fluidui.Text("Who are you?").FontSize(24).Weight(600),
	fluidui.Input().Placeholder("Your name").Fluid(),
	fluidui.Button("Greet"),
).Padding(24).Gap(12)
```

- Каждый конструктор принимает содержимое виджета и возвращает `Element`.
- Методы элемента настраивают его внешний вид и поведение, а затем возвращают сам элемент, поэтому вызовы можно объединять в цепочку. `FontSize` и `Weight` задают стиль текста, `Placeholder` задаёт подсказку для пустого поля, а `Fluid` растягивает поле на всю ширину столбца.
- Для компоновки используется flexbox. `FlexColumn` располагает дочерние элементы друг над другом, `Padding` создаёт отступы от краёв, а `Gap` задаёт интервалы между элементами.

Сохраните файл, и `wails3 dev` пересоберёт приложение с полем и кнопкой.

## Состояние

Пока поле ничего не делает. В верхней части `main` создайте два свойства:

```go
name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?")
```

Затем привяжите к ним заголовок и поле:

```go
fluidui.Text("").BindText(greeting).FontSize(24).Weight(600),
fluidui.Input().Placeholder("Your name").BindValue(name).Fluid(),
```

- `fluidui.Property` хранит значение, и всё привязанное к нему изменяется вслед за ним. Его можно безопасно использовать из любой горутины. Состояние остаётся в Go: не нужны ни сгенерированные привязки, ни JavaScript, который пришлось бы с ним синхронизировать.
- `BindText` — односторонняя привязка: при изменении `greeting` изменяется и заголовок. Собственный текст заголовка теперь пуст, поскольку его задаёт свойство.
- `BindValue` — двусторонняя привязка: ввод текста изменяет `name`, а присваивание значения `name` изменяет поле.

## Действие

Назначьте кнопке действие:

```go
fluidui.Button("Greet").Do(func() error {
	greeting.Set("Hello, " + name.Get())
	return nil
}),
```

- `Do` запускает свою функцию при нажатии кнопки. Функция выполняется вне потока пользовательского интерфейса; действия запускаются по одному в порядке их поступления, поэтому функция может выполняться долго, не блокируя окно.
- При присваивании значения свойству обновляется всё, что к нему привязано, независимо от того, выполняется присваивание в действии или где-либо ещё.
- Возвращённая вами ошибка отображается пользователю.

Введите имя и нажмите **Greet**.

## Файл целиком

Вот файл `main.go` в том виде, в котором его создаёт `wails3 init`. Функция, формирующая содержимое, называется `hello` и передаётся в `window.Content`:

<!-- compile: hello -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?")
	hello := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(greeting).FontSize(24).Weight(600),
			fluidui.Input().Placeholder("Your name").BindValue(name).Fluid(),
			fluidui.Button("Greet").Do(func() error {
				greeting.Set("Hello, " + name.Get())
				return nil
			}),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "hello",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "hello", Width: 420, Height: 220,
		Content: window.Content(hello),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/greeted-light.webp" dark="/assets/fluidui/greeted-dark.webp" alt="Начальное приложение после ввода Ada Lovelace и нажатия Greet: в заголовке написано Hello, Ada Lovelace" expand}

## Изменение и пересборка

Введите своё имя, затем замените `"Greet"` на `"Say hello"` и сохраните файл. `wails3 dev` пересоберёт и перезапустит приложение, но ваше имя останется в поле: выполнявшаяся сборка передаст своё состояние той, которая её заменит. Если код не компилируется, ошибка появится в терминале, а приложение останется открытым, пока вы её не исправите.

Ваше имя восстановилось, потому что при привязке поля его свойство получило имя, а именованное свойство сохраняется. Присвойте имя свойству, к которому ничего не привязано, с помощью `Named`, как в `fluidui.NewProperty(0).Named("count")`, и оно также восстановится. Если изменить начальное значение свойства в коде, например `""` в `fluidui.NewProperty("")`, вместо прежнего значения появится новое. Чтобы начать без сохранённого состояния, введите `n` и нажмите Enter в терминале `wails3 dev`. Остальные сведения приведены в разделе [Сохранение состояния при пересборке](/experimental/fluidui/rebuild-state/).

## Назначение идентификатора элементу

Ни у одного элемента этого приложения нет идентификатора, и он им не нужен. Окно именует каждый виджет по его расположению, например `@flex1/input1` для первого поля в первом столбце. Назначьте элементу идентификатор с помощью `ID`, если его потребуется найти снова:

- из вашего кода — через `Focus`, `Lookup`, `ScrollTo` и другие методы `UI`;
- из другого элемента: `Trigger`, `CloseTarget` и `For` указывают, что они открывают, закрывают или обозначают;
- из ИИ-агента или теста, который взаимодействует с виджетами по идентификаторам;
- при пересборке после перемещения элемента. Расположение поля изменится, если добавить над ним другое поле, и его текст восстановится только при наличии идентификатора.

Объявляйте идентификаторы как константы, чтобы опечатка приводила к ошибке компиляции, а не к безрезультатному поиску:

```go
const nameField = "name"

fluidui.Input().ID(nameField).Placeholder("Your name").BindValue(name).Fluid()
```

Идентификатор уникален в пределах окна; он не может быть пустым или начинаться с `@`.

## Дополнительные возможности

Спросите у Go:

```sh
go doc github.com/wailsapp/wails/v3/pkg/fluidui
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element.BindValue
go doc github.com/wailsapp/wails/v3/pkg/fluidui/window
```

Далее: [руководство по созданию приложения для заметок](/tutorials/05-notes-fluidui/) или, если вы хотите сначала разобраться в основных принципах, [обзор работы FluidUI](/experimental/fluidui/how-it-works/).
