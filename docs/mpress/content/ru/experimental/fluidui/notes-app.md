---
title: "Списки, формы и данные"
description: "Списки записей, форма для редактирования одной из них и хранение на диске или в базе данных — на примере приложения для заметок в одном файле Go."
slug: "experimental/fluidui/notes-app"
sourcePath: "experimental/fluidui/notes-app.md"
---

В этом руководстве показаны компоненты, необходимые большинству приложений: список записей, форма для редактирования одной из них и место для их хранения — на диске или в базе данных. Здесь приведено полноценное приложение для заметок в одном файле, после чего каждая его часть объясняется отдельно. Замените им всё содержимое `main.go` и сохраните файл.

Предполагается, что вы уже знакомы с разделами [«Состояние и привязка»](/experimental/fluidui/state/) и
[«События и действия»](/experimental/fluidui/events/). Если вы предпочитаете создавать похожее приложение пошагово и хранить данные в SQLite, следуйте руководству [«Заметки на Go с FluidUI»](/tutorials/05-notes-fluidui/).
Чтобы создать приложение для заметок без написания кода на Go, см.
[«Приложение для заметок из файла данных»](/experimental/constructor/notes-app/).

## Приложение целиком

<!-- compile: notes -->
```go
// Command notes is a notes application in one file: a list of structs, a form on a
// struct, and JSON kept under the user's config directory.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

func noteID(n Note) string { return n.ID }

// The IDs of what a test presses, types into and reads. Nothing else needs one: a
// window names the rest by their place.
const (
	newButton    = "new"
	noteList     = "notes"
	noteCount    = "count"
	hint         = "nothing"
	noteForm     = "note"
	titleField   = "title"
	titleInput   = "title-input"
	bodyInput    = "body-input"
	saveButton   = "save"
	deleteButton = "delete"
)

func load(file string) ([]Note, error) {
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var notes []Note
	return notes, json.Unmarshal(data, &notes)
}

// store replaces the file in one step, so a failed write loses nothing.
func store(file string, notes []Note) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(notes, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(file+".tmp", data, 0o644); err != nil {
		return err
	}
	return os.Rename(file+".tmp", file)
}

// notes is the window. It reads the notes first, so a file it cannot read stops here.
func notes() fluidui.Element {
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	file := filepath.Join(dir, "wails-notes", "notes.json")
	stored, err := load(file)
	if err != nil {
		log.Fatal(err)
	}
	rows := fluidui.NewProperty(stored)
	current := fluidui.NewProperty(Note{})
	fluidui.Keep(rows, func(all []Note) error { return store(file, all) })

	save := func(n Note) error {
		all := rows.Get()
		if i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID }); i >= 0 {
			all[i] = n
		} else {
			all = append(all, n)
		}
		rows.Set(all)
		return nil
	}
	remove := func(n Note) error {
		rows.Set(slices.DeleteFunc(rows.Get(), func(o Note) bool { return o.ID == n.ID }))
		return nil
	}
	row := func(n Note) fluidui.Element {
		return fluidui.FlexColumn(fluidui.Text(n.Title).Weight(600), fluidui.Text(n.Body).FontSize(12)).Gap(2)
	}
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })
	count := fluidui.Computed(rows, func(all []Note) string {
		if len(all) == 1 {
			return "1 note"
		}
		return fmt.Sprint(len(all), " notes")
	})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").ID(newButton).OnClick(func() {
				current.Set(Note{ID: strconv.FormatInt(time.Now().UnixNano(), 36)})
			}),
			fluidui.List(rows, row).ID(noteList).Key(noteID).Select(current).Grow(1),
			fluidui.Text("").ID(noteCount).BindText(count).FontSize(12),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").ID(hint).BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().ID(titleInput).BindValue(title)).ID(titleField).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().ID(bodyInput).BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save").ID(saveButton),
				fluidui.Button("Delete").ID(deleteButton).Variant(fluidui.Destructive).DoWith(fluidui.With(current, remove)),
			).Gap(8),
		).ID(noteForm).BindVisible(editing).Grow(1).Padding(24),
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

@image{light="/assets/fluidui/notes-light.webp" dark="/assets/fluidui/notes-dark.webp" alt="Приложение с тремя заметками: в списке выбрана заметка «Покупки», а её заголовок и текст открыты для редактирования рядом с кнопками «Сохранить» и «Удалить»" expand}

## Как работает приложение для заметок

### Один тип для всего

`Note` выполняет четыре задачи: представляет строку списка, значение формы, аргумент сохранения и данные на диске. Поля не копируются из одной структуры в другую.

### Окно и состояние

`notes` — это окно, а `window.Content` принимает его, поскольку окну достаточно функции, возвращающей `Element`. `rows` содержит все заметки. `current` содержит редактируемую заметку, то есть черновик. Изменения в нём попадают в `rows` при выполнении `save`.

### Список

`fluidui.List` отображает `rows` — по одному `Element` на строку. Существуют только видимые строки, поэтому десять тысяч заметок требуют столько же ресурсов, сколько помещается на одном экране. `Key` определяет идентификатор строки. `Select` копирует выбранную строку в `current`, поэтому при нажатии на строку заполняется форма. Значение с ключом, которого нет ни у одной строки, означает отсутствие выбора. Благодаря этому **Новая заметка** создаёт заметку, которой ещё нет в списке, а удаление строки очищает `current`.

### Идентификаторы

Идентификатор есть только у того, на что тест нажимает, куда вводит текст или откуда считывает данные. Идентификаторы объявлены константами, поэтому опечатка приводит к ошибке компиляции. Остальным элементам они не нужны: окно находит их по расположению, а строки списка — по расположению внутри строки.

### Поля и производные значения

`fluidui.FieldOf` представляет одно поле `current` в виде значения, к которому можно привязать элемент управления. Поэтому ввод текста в поле **Заголовок** изменяет `Title`, не затрагивая `Body`. `fluidui.Computed` вычисляет производное значение, которое всегда остаётся актуальным: здесь это количество заметок и выбор между отображением формы и подсказки.

### Форма и её действия

`fluidui.FormOf` — это форма для `current`. Достаточно одного `Required`: если нажать **Сохранить** при пустом заголовке, поле сообщит причину и получит фокус. Последняя кнопка формы с вариантом по умолчанию отправляет форму; то же происходит при нажатии Enter в однострочном поле. Затем `save` выполняется с заметкой в том состоянии, в котором она находилась в этот момент. Действия выполняются по одному, последовательно и вне потока пользовательского интерфейса, поэтому `save` и `remove` могут читать и изменять `rows` без блокировки. `DoWith` и `fluidui.With` обеспечивают такое же поведение для кнопки **Удалить**.

### Сохранение на диск

После каждого изменения `fluidui.Keep` вызывает `store` вне потока пользовательского интерфейса, поэтому интерфейс никогда не ждёт завершения записи на диск. Если во время сохранения поступают новые изменения, записывается только последнее из них. `store` записывает новый файл и переименовывает его, поэтому при сбое записи ничего не теряется. Храните сохраняемые данные в `os.UserConfigDir()`, а не рядом с приложением: оно может находиться в каталоге, недоступном для записи.

### Ошибки

Если действие или `Keep` возвращает ошибку, она отображается во всплывающем уведомлении, поэтому `store` достаточно сообщить, что пошло не так. Поведение по умолчанию можно заменить. `UI.OnActionError` получает сведения о каждом сбое.

## Списки записей

Список записей — это `fluidui.Property` среза, функция создания строки и `Key`. Замените `main.go` следующим кодом и запустите его. В нём есть две заметки с одинаковым заголовком:

<!-- compile: rows -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

type Note struct {
	ID, Title, Body string
}

func main() {
	notes := fluidui.NewProperty([]Note{
		{"1", "Shopping list", "Milk and eggs"},
		{"2", "Shopping list", "Flour and butter"},
	})
	current, opened := fluidui.NewProperty(Note{}), fluidui.NewProperty("Nothing opened yet")
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	records := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.List(notes, func(n Note) fluidui.Element { return fluidui.Text(n.Title) }).
				Key(func(n Note) string { return n.ID }).
				Select(current).
				OnRow(func(n Note) error {
					opened.Set("Opened note " + n.ID)
					return nil
				}).Height(fluidui.Px(120)),
			fluidui.Input().BindValue(body).Fluid(),
			fluidui.Text("").BindText(opened).Muted(),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "Records",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Records", Width: 420, Height: 300,
		Content: window.Content(records),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/rows-light.webp" dark="/assets/fluidui/rows-dark.webp" alt="Две записи с одинаковым заголовком; выбрана вторая, а расположенное ниже поле показывает её текст и то, какая заметка была открыта" expand}

### Зачем строкам нужны ключи

Нажмите вторую строку — появится **Мука и масло**, поскольку `Key` указывает, что строка определяется своим `ID` независимо от отображаемого содержимого. Благодаря этому выбранную строку можно безопасно сохранить или удалить. Ключи должны быть уникальными и непустыми и не должны изменяться при редактировании записи, поэтому используйте идентификатор, а не заголовок. Для `Select` требуется `Key`; без него запуск невозможен.

### Выбор и открытие строк

`Select` хранит в `current` копию всей строки, которую и редактирует форма. `OnRow` выполняется в очереди действий с выбранной строкой, поэтому операция может быть длительной; ей передаётся строка в том состоянии, в котором она находилась в момент выбора.

### Высота списка

Список заполняет родительский элемент, если ему не задана высота. Внутри прокручиваемого элемента заполнять по высоте нечего, поэтому высота списка определяется его строками, но не превышает высоту окна, а оставшееся содержимое он прокручивает самостоятельно.

## Хранение в базе данных

### Определение таблицы

`pkg/data` хранит структуры в SQLite и реализован полностью на Go, поэтому при сборке не добавляется библиотека C. Структура служит схемой, а SQL не используется, поэтому форма, строка и запись представлены одним значением:

```go
type Note struct {
	ID    string
	Title string
	Body  string
}

db, err := data.OpenApp("notes") // data.db in the user's config folder
if err != nil {
	log.Fatal(err)
}
store, err := data.Open[Note](db) // makes the table, or adds what is new
if err != nil {
	log.Fatal(err)
}
all, err := store.Rows(data.OrderBy("Title")) // a live list, loaded before the window opens
if err != nil {
	log.Fatal(err)
}
```

### Привязка к интерфейсу

`all` привязывается так же, как любой `Ref`, а `store.Put` и `store.Delete` — это функции, которые непосредственно принимают форма и действие. `fields` обозначает поля формы, как и в приведённом выше полном приложении:

```go
fluidui.List(all, row).ID(noteList).Key(noteID).Select(current)
fluidui.FormOf(current, store.Put, fields...).ID(noteForm)
fluidui.Button("Delete").ID(deleteButton).DoWith(fluidui.With(current, store.Delete))
fluidui.Button("New note").ID(newButton).OnClick(func() { current.Set(Note{ID: data.NewID()}) })
```

Запись, как и любое действие, выполняется вне потока пользовательского интерфейса, а к моменту завершения действия список уже отражает изменения. Сбой становится ошибкой действия. Присваивайте черновику идентификатор при создании, чтобы повторное сохранение обновляло одну и ту же запись.

### Зависимости и переименование

После первого импорта выполните `go mod tidy` — эта команда добавит драйвер в `go.mod`. Проект, который ни разу не импортирует `pkg/data`, не содержит SQLite. Чтобы переименовать поле, сохраните его идентификатор с помощью тега со старым именем, как в ``Heading string `data:"Title"` ``, — тогда столбец и его значения сохранятся. Остальное описано в `go doc github.com/wailsapp/wails/v3/pkg/data`.

Далее: [Экраны и навигация](/experimental/fluidui/screens/).
