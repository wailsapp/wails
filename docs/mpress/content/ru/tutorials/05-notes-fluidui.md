---
title: "Заметки на Go с FluidUI"
description: "Создайте вручную приложение для заметок в одном файле Go: интерфейс отрисовывается GPU, данные хранятся в SQLite, а веб-фронтенд не используется"
slug: "tutorials/05-notes-fluidui"
sourcePath: "tutorials/05-notes-fluidui.md"
---

В этом руководстве вы создадите приложение для заметок в одном файле Go. Здесь нет ни HTML, ни JavaScript, ни веб-представления: каждый виджет отрисовывается GPU, а весь интерфейс реализован на Go.

![Готовое приложение для заметок](/assets/tutorials/notes-fluidui/finished.png)

@note{type="caution" title="Экспериментальная возможность"}
FluidUI — экспериментальная возможность, которую нужно включить отдельно. Прежде чем выполнять это руководство, [включите её](/experimental/fluidui/#turn-it-on).

@end

@note{type="tip"}
Описание похожего приложения, создаваемого за один шаг и сохраняющего данные в файл JSON, см. в разделе [«Списки, формы и данные»](/experimental/fluidui/notes-app/). Чтобы создать такое приложение без написания кода на Go, см. раздел [«Приложение для заметок из файла данных»](/experimental/constructor/notes-app/).

@end

## Что вы создадите

- Список заметок слева и форму для редактирования выбранной заметки справа
- Создание, сохранение и удаление
- Хранение данных в SQLite без использования SQL
- Упакованное приложение, которое можно передать другому человеку
- То же приложение на iOS и Android

## Чему вы научитесь

- Почему одной структуры достаточно для строки списка, формы и сохранённой записи
- Как свойства связывают состояние с виджетами
- Как действия не допускают, чтобы медленные операции выполнялись в потоке интерфейса
- Как устроено приложение Wails: `application.New`, окна из `app.Window` и `app.Run`
- Как один макет адаптируется и к окну, и к телефону
- Как просматривать приложение из терминала — так же, как это делает агент

## Установка FluidUI

Вам потребуются [Go 1.26](https://go.dev/dl/) или более поздней версии, Git и необходимые для вашей системы компоненты. Установите `wails3`. FluidUI будет включён для проекта на следующем шаге, когда вы создадите его из шаблона FluidUI, как описано в разделе [«Включение»](/experimental/fluidui/#turn-it-on):

@tabs{sync-key="platform"}
[macOS]
Также необходимы инструменты командной строки Xcode, доступные через `xcode-select --install`.

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

[Windows]
В PowerShell:

```powershell
$env:Path = "$(go env GOPATH)\bin;$env:Path"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

[Linux]
Также необходимы компилятор C и пакеты для разработки GTK 4 и WebKitGTK 6.0. В Ubuntu или Debian: `sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev`.

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

@end

Если `wails3` выводит что-то неожиданное, возможно, более старая версия `wails3` указана в `PATH` раньше новой. Команда `which -a wails3` (`where.exe wails3` в PowerShell) показывает все копии в том порядке, в котором система пытается их запустить.

@note{type="tip" title="В виртуальной машине без GPU"}
В Windows или Linux выполняйте `export WAILS_FLUIDUI_SOFTWARE=1` в каждом используемом терминале, иначе приложение остановится и сообщит причину. В PowerShell используйте `$env:WAILS_FLUIDUI_SOFTWARE = "1"`.

@end

## Создание приложения

@steps
### Создание проекта

Укажите шаблон Go по имени. Если не указать `-t`, команда `wails3 init` создаст веб-фронтенд.

```bash
wails3 init -n notes -t fluid-starter
cd notes
wails3 dev
```

При первом запуске подготавливается средство отрисовки и компилируется набор компонентов, поэтому процесс занимает одну-две минуты. Затем откроется окно с вопросом о вашем имени. Введите имя и нажмите **Greet**.

![Начальное приложение](/assets/tutorials/notes-fluidui/hello.png)

Оставьте `wails3 dev` запущенным. При каждом сохранении файла `.go` приложение будет пересобираться и перезапускаться. Если код не компилируется, ошибка появится в терминале, а приложение останется открытым, пока вы её не исправите.

Откройте `main.go`. Этот единственный файл содержит всё приложение.

### Отображение списка заметок

Замените всё содержимое `main.go` следующим кодом и сохраните файл:

<!-- compile: list -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.List(rows, noteRow).Key(noteID).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

![Три заметки в списке](/assets/tutorials/notes-fluidui/list.png)

Начните с `main`, поскольку эта часть одинакова во всех приложениях Wails. `application.New` создаёт приложение, которому принадлежит всё, что не относится к содержимому окна: имя приложения, меню, диалоговые окна, сервисы и события. Окна создаются с помощью `app.Window`, а `NewFluidUIWindow` запрашивает создание одного окна с заданными заголовком и размером. `app.Run` запускает приложение, которое работает до завершения; в macOS этот вызов не возвращает управление. В macOS приложение продолжает работать после закрытия последнего окна, если не указано обратное; строка `Mac` как раз указывает завершить работу. В Windows и Linux приложение завершается автоматически.

`window.Content` определяет содержимое окна. Он принимает вашу функцию, которая выполняется перед отрисовкой первого кадра и возвращает всё содержимое окна.

`fluidui.Property` представляет состояние, которое можно безопасно использовать из любой горутины. Каждый виджет — это `Element`: конструктор с последующей цепочкой модификаторов. Компоновка основана на flexbox, поэтому `FlexRow` располагает дочерние элементы рядом, а `Grow(1)` отдаёт списку оставшуюся высоту.

`fluidui.List` отрисовывает по одному `Element` для каждой заметки. Существуют только видимые строки, поэтому десять тысяч заметок требуют столько же ресурсов, сколько заметки, помещающиеся на экране. `Key` указывает, что идентифицирует строку. Поэтому две заметки могут иметь одинаковый заголовок «Покупки» и при этом оставаться двумя разными заметками.

### Редактирование заметки в форме

Снова замените `main.go`. Этот вариант добавляет `current` — редактируемую заметку — и связанную с ней форму:

<!-- compile: form -->
```go
package main

import (
	"log"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })

	save := func(n Note) error {
		all := slices.Clone(rows.Get())
		i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID })
		if i < 0 {
			all = append(all, n)
		} else {
			all[i] = n
		}
		rows.Set(all)
		return nil
	}

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(fluidui.Button("Save")),
		).Grow(1).Padding(24),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Нажмите вторую строку «Покупки». В форме появится «Хлеб». Измените текст и нажмите **Save** — строка обновится. Очистите заголовок и нажмите **Save** — поле сообщит, почему сохранить заметку нельзя.

![Заметка, открытая в форме](/assets/tutorials/notes-fluidui/form.png)

`Select` копирует выбранную строку в `current`. `current` — это черновик: вводимый текст изменяет его, а список остаётся неизменным до выполнения `save`.

`fluidui.FieldOf` представляет одно поле структуры в виде значения, с которым может связаться элемент управления. Поэтому ввод в **Title** изменяет `Title`, не затрагивая `Body`. `BindValue` создаёт двустороннюю связь с элементом управления.

`fluidui.FormOf` — это форма для `current`. Для всей проверки достаточно `Required`. Последняя кнопка формы, назначенная кнопкой по умолчанию, отправляет форму; то же происходит при нажатии Enter в однострочном поле. `save` получает заметку в том состоянии, в котором она находилась в этот момент.

### Добавление и удаление заметок

Ещё раз замените `main.go`:

<!-- compile: actions -->
```go
package main

import (
	"log"
	"slices"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	save := func(n Note) error {
		all := slices.Clone(rows.Get())
		i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID })
		if i < 0 {
			all = append(all, n)
		} else {
			all[i] = n
		}
		rows.Set(all)
		return nil
	}
	remove := func(n Note) error {
		rows.Set(slices.DeleteFunc(slices.Clone(rows.Get()), func(o Note) bool { return o.ID == n.ID }))
		return nil
	}

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: strconv.FormatInt(time.Now().UnixNano(), 36)})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, remove)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Нажмите **New note**, заполните заметку и сохраните её. Затем выберите её и нажмите **Delete**.

![Приложение без выбранной заметки](/assets/tutorials/notes-fluidui/actions.png)

`fluidui.Computed` вычисляет значение и поддерживает его актуальность. Здесь оно определяет, что показывать: форму или подсказку. Новая заметка сразу получает идентификатор, но ещё не добавляется в список, поскольку значение с ключом, которого нет ни у одной строки, ничего не выбирает. При удалении выбранной строки `current` очищается, и подсказка появляется снова.

Действия выполняются по одному, последовательно и вне потока пользовательского интерфейса. Поэтому `save` и `remove` могут читать и изменять `rows` без блокировки, а их выполнение может занимать сколько угодно времени. `DoWith` и `fluidui.With` передают обработчику **Delete** заметку в том состоянии, в котором она находилась при нажатии кнопки.

Если действие возвращает ошибку, приложение показывает её во всплывающем уведомлении.

### Хранение заметок в базе данных

После закрытия приложения заметки исчезают. Чтобы это исправить, замените `main.go` следующим кодом:

<!-- compile: data -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	db, err := data.OpenApp("notes")
	if err != nil {
		log.Fatal(err)
	}
	store, err := data.Open[Note](db)
	if err != nil {
		log.Fatal(err)
	}
	rows, err := store.Rows(data.OrderBy("Title"))
	if err != nil {
		log.Fatal(err)
	}

	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`pkg/data` — новый импорт, поэтому для `go.mod` требуется его драйвер. Один раз выполните следующую команду во втором терминале, открытом в той же папке:

```bash
go mod tidy
```

`wails3 dev` обнаружит изменение `go.mod` и пересоберёт приложение. В проекте, созданном более старой версией `wails3`, отслеживаются только файлы Go, поэтому снова сохраните `main.go`. Приложение запустится с пустым списком. Добавьте заметку, закройте окно и снова запустите приложение — заметка останется на месте.

Сравните этот вариант с предыдущим шагом. `save` и `remove` исчезли вместе с демонстрационными данными. Структура служит схемой: `data.Open` создаёт таблицу или добавляет в неё новые элементы — писать SQL не требуется. `store.Rows` — это обновляемый в реальном времени список, который привязывается так же, как любое свойство, поэтому список отражает каждую запись. `store.Put` и `store.Delete` имеют формат, который принимают `FormOf` и `With`, поэтому их можно подключить напрямую.

`data.OpenApp("notes")` хранит `data.db` в папке пользовательской конфигурации, а не рядом с приложением, которое может находиться там, где у него нет прав на запись. Это реализация SQLite на чистом Go, поэтому при сборке не добавляется библиотека на C, а проект, который не импортирует `pkg/data`, её не содержит.

### Изменение внешнего вида

Набор виджетов один. Оформление меняет только их внешний вид и движение, но не поведение. Внешний вид относится к содержимому, а не к окну, поэтому он задаётся параметром `window.Content`. Добавьте `"github.com/wailsapp/wails/v3/pkg/fluidui/skins"` в список импортов и замените `main` следующим кодом:

<!-- compile: theme -->
```go
func main() {
	brand, err := skins.ParseTheme("brand", []byte(`{
		"extends": "australis",
		"tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
		"dark": { "primary": "#a78bfa" }
	}`))
	if err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes, window.Theme(brand)),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Все элементы управления изменятся, поскольку тема меняет существующие виджеты, а не заменяет их. Если в токене допущена опечатка, сообщение об ошибке перечислит допустимые имена. Окно следует системной светлой или тёмной теме.

### Открытие второго окна

Чтобы создать второе окно, достаточно ещё одного вызова. В нём отображается количество заметок из того же обновляемого в реальном времени списка, поэтому счётчик меняется после каждого сохранения. База данных переносится в `main`, чтобы оба окна могли использовать её совместно, а `OnShutdown` закрывает её. В macOS `app.Run` не возвращает управление при завершении приложения, поэтому `defer` в `main` может не выполниться. К моменту вызова `OnShutdown` все выполняющиеся сохранения уже завершены. Замените `main.go` следующим кодом:

<!-- compile: windows -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes(store *data.Store[Note], rows fluidui.Ref[[]Note]) fluidui.Element {
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
	)
}

func stats(rows fluidui.Ref[[]Note]) fluidui.Element {
	count := fluidui.Computed(rows, func(all []Note) string {
		if len(all) == 1 {
			return "1 note"
		}
		return fmt.Sprint(len(all), " notes")
	})
	return fluidui.Text("").BindText(count).FontSize(24).Weight(600).Padding(24)
}

func main() {
	db, err := data.OpenApp("notes")
	if err != nil {
		log.Fatal(err)
	}
	store, err := data.Open[Note](db)
	if err != nil {
		log.Fatal(err)
	}
	rows, err := store.Rows(data.OrderBy("Title"))
	if err != nil {
		log.Fatal(err)
	}

	app := application.New(application.Options{
		Name:       "Notes",
		Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		OnShutdown: func() { db.Close() },
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(func() fluidui.Element { return notes(store, rows) }),
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Name: "stats", Title: "Stats", Width: 260, Height: 120,
		Content: window.Content(func() fluidui.Element { return stats(rows) }),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Оба окна открываются в центре экрана, причём последнее созданное окно оказывается поверх остальных, поэтому отодвиньте Stats в сторону. Сохраните заметку в одном окне — счётчик в другом изменится. У каждого окна собственные виджеты, но значение, привязанное в обоих окнах, остаётся одним и тем же значением.

`NewFluidUIWindow` можно вызвать в любой момент, поэтому окно также можно открыть из обработчика `Do` кнопки. Вместо `Width` и `Height` небольшое окно, подобное этому, может задать `SizeToContent: true` — тогда оно откроется с размером, соответствующим содержимому. Указанный `Width` остаётся фиксированным, а высота вычисляется автоматически, поэтому текст из `fluidui.Text` или `fluidui.NewTypography` переносится в пределах этой ширины, если только `.Truncate()` не ограничивает его одной строкой. Возвращается окно Wails, поэтому доступны `SetTitle`, `Close` и остальные возможности API окон, а `app.Window.GetByName("stats")` позволяет его найти. Параметры называются так же, как у веб-окна, например `MinWidth`, `X`, `Frameless` и `Mac`. С помощью `app.Window.NewWithOptions` в том же приложении рядом с такими окнами можно разместить и веб-окно.

Это обычное приложение Wails, поэтому в нём доступны и остальные возможности Wails. Меню задаётся в `app.Menu.Set`, а `UseApplicationMenu: true` применяется к окну, которое отображает его в Windows и Linux. Сервис задаётся в `application.Options`, а события передаются через `app.Event` — так же, как в остальных руководствах этой серии.

### Просмотр из терминала

Остановите `wails3 dev` сочетанием Ctrl+C. Агент проверяет свою работу следующим образом — вы можете сделать то же самое:

```bash
wails3 shot --out notes.png
wails3 shot --dark --width 800 --height 600 --out dark.png
```

`wails3 shot` собирает и запускает проект, отрисовывает его первое окно за пределами экрана, а затем останавливается. Ошибка сборки возвращается в виде текста. `go doc` — это справочник, охватывающий все виджеты:

```bash
go doc github.com/wailsapp/wails/v3/pkg/fluidui
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element
go doc github.com/wailsapp/wails/v3/pkg/data Store
```

Файл `AGENTS.md` проекта сообщает агенту те же сведения, поэтому вы можете попросить его внести изменение, например: «добавь количество слов под заметкой». Чтобы он также мог управлять запущенным приложением, запустите приложение, указав адрес:

@tabs{sync-key="platform"}
[macOS]
```bash
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

[Windows]
В PowerShell:

```powershell
$env:WAILS_FLUIDUI_MCP = "127.0.0.1:8765"; wails3 dev
```

[Linux]
```bash
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

После этого [MCP](https://modelcontextprotocol.io) становится доступен по адресу `http://127.0.0.1:8765/mcp` и предоставляет инструменты для получения списка всех виджетов, щелчков, ввода текста, создания снимков экрана и просмотра результатов действий. Сервер отключён, пока вы не зададите адрес, а собранное приложение вообще не может его предоставлять.

### Запуск на телефоне

Тот же файл работает на iOS и Android. На телефоне есть два отличия: экран узкий, и отображается только первое окно приложения, поэтому окно Stats не появляется.

Ширина списка составляет 280 пикселей, а форма занимает всё оставшееся пространство, поэтому на телефоне для неё почти не остаётся места. Разрешите вместо этого переносить элементы строки. `Basis` задаёт желаемую ширину части, `Grow` — её долю оставшегося пространства, а `Wrap` переносит не поместившуюся часть на отдельную строку. В широком окне список и форма по-прежнему располагаются рядом, а на телефоне список размещается над формой. Замените функцию `notes` следующим кодом:

<!-- compile: phone -->
```go
func notes(store *data.Store[Note], rows fluidui.Ref[[]Note]) fluidui.Element {
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Basis(fluidui.Px(280)).Grow(1).Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Basis(fluidui.Px(320)).Grow(2).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Basis(fluidui.Px(320)).Grow(2).Padding(24),
	).Wrap()
}
```

Изменились четыре вещи: значение `.Width(fluidui.Px(280)).NoShrink()` для списка теперь равно `.Basis(fluidui.Px(280)).Grow(1)`, для текста и формы вместо `.Grow(1)` указано `.Basis(fluidui.Px(320)).Grow(2)`, а строка заканчивается на `.Wrap()`. Запустите `wails3 dev` и сузьте окно — форма переместится под список.

Чтобы установить приложение на телефон, установите компоненты, перечисленные в разделе [Телефоны и планшеты](/experimental/fluidui/mobile/#what-you-need): Xcode на Mac для iPhone, а для Android — Android SDK вместе с NDK. Затем выполните из каталога проекта:

```bash
# The iOS Simulator
wails3 run --target ios/arm64
# The Android Emulator on a Mac with Apple silicon, or an Android phone (not yet tried)
wails3 run --target android/arm64
# The Android Emulator on a Linux or Windows PC, or an Intel Mac
wails3 run --target android/amd64
```

Каждая из этих команд собирает приложение, устанавливает и запускает его. Заметки хранятся на телефоне в собственном хранилище приложения.

Эмулятор Android на ПК запускает x86_64-версию Android, которая останавливает приложение, если оно выполняет некоторые системные вызовы, сохранённые в x86_64 со времён до появления их более новых вариантов; именно такие вызовы выполняет SQLite, используемый `data`. Пока проблема не будет исправлена в исходном проекте, перед запуском `android/amd64` укажите проекту исправленную копию:

```bash
go mod edit -replace modernc.org/libc=github.com/wailsapp/libc@v1.67.6-wails.1
go mod tidy
```

Телефон и эмулятор на компьютере Mac с процессором Apple silicon запускают arm64-версию Android, поэтому всё это для них не требуется.

@video{src="/assets/videos/notes-phones-av1.mp4, /assets/videos/notes-phones-h264.mp4" poster="/assets/videos/notes-phones-poster.webp" title="Приложение заметок в симуляторе iOS и эмуляторе Android: добавлены и открыты две заметки, затем одна из них удалена" width="1248" height="1320"}

@image{light="/assets/tutorials/notes-fluidui/phones-light.webp" dark="/assets/tutorials/notes-fluidui/phones-dark.webp" alt="Приложение для заметок в симуляторе iOS и эмуляторе Android: над формой отображается список из двух заметок, а в форме — первая из них"}

На iPhone коснитесь пустой области экрана, чтобы скрыть клавиатуру; на клавиатуре Android для этого есть отдельная клавиша. `wails3 shot` и адрес MCP предназначены для настольной версии: в сборке для телефона нет ни того ни другого.

### Сборка и передача приложения

```bash
wails3 build
wails3 package
```

`wails3 build` помещает приложение в `bin/`, и ему не нужны никакие другие файлы. `wails3 package` добавляет то, что можно передать другому пользователю: `.dmg` для macOS, установщик для Windows, которому не требуется устанавливать ничего дополнительно, а также пакеты `.deb`, `.rpm`, Arch и AppImage для Linux — всё в `bin/`. Команда создаёт всё, что `wails.yaml` перечисляет в разделе `formats`, а всё, что невозможно создать на этом компьютере, пропускает с указанием причины.

Откройте упакованное приложение в файловом менеджере, добавьте заметку, закройте приложение и откройте его снова.

@end

## Если что-то пошло не так

| Что отображается | Что это означает |
| --- | --- |
| `invalid remote git URL` из `wails3 init` | Ваша версия `wails3` не распознаёт `fluid-starter`, поэтому она устарела. Проверьте `wails3 version` |
| `wails3` выводит справку и больше ничего не делает | Используется та же устаревшая версия, которая не распознаёт команду |
| `no required module provides package` или `missing go.sum entry` для `pkg/data` | Выполните `go mod tidy` в проекте. Предложенная Go строка с `go get` здесь не подходит |
| Приложение сразу же открывается и закрывается в эмуляторе Android, а в его журнале указано `hardware GPU required` | Эмулятор использует программный рендеринг. Запустите его с использованием графического процессора компьютера: `emulator -avd <name> -gpu host` |
| `requires an Android NDK` из `wails3 run` | Установите NDK, как показано в разделе [Телефоны и планшеты](/experimental/fluidui/mobile/#android-tools), и задайте `ANDROID_HOME` |
| Приложение не запускается и сообщает об отрисовке | На этом компьютере нет графического процессора, который может использовать инструментарий. В Windows или Linux задайте `WAILS_FLUIDUI_SOFTWARE=1`, чтобы запустить приложение один раз; для macOS требуется графический процессор |

## Следующие шаги

- [Принципы работы FluidUI](/experimental/fluidui/how-it-works/) объясняет концепции, использованные в этом руководстве, а следующие за ним руководства подробнее рассматривают каждую из них
- Выполните `wails3 docs`, чтобы открыть сайт документации в браузере
- В [руководстве по Windows](/experimental/fluidui/windows/) описаны меню, диалоговые окна и область уведомлений — они работают так же, как в любом приложении Wails
- Визуальный редактор Constructor создаёт те же виджеты методом перетаскивания: выполните `wails3 constructor`
- [Расскажите нам о своих находках](https://github.com/wailsapp/wails/discussions/categories/experiments), в том числе обо всех местах этого руководства, где вам пришлось догадываться
