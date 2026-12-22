---
title: "FluidUI"
description: "Инструментарий Go для нативных пользовательских интерфейсов с отрисовкой на GPU, без HTML и JavaScript, для настольных компьютеров и телефонов."
slug: "experimental/fluidui"
sourcePath: "experimental/fluidui/index.md"
---

@image{light="/assets/fluidui/dashboard-light.webp" dark="/assets/fluidui/dashboard-dark.webp" alt="Панель продаж, отрисованная FluidUI в тёмной теме: карточки показателей, линейный график, кольцевая диаграмма, столбчатая диаграмма и таблица недавних заказов" expand}

*Пример `demo-dashboard` с отрисовкой на GPU.*

@note{type="caution" title="Экспериментальная функция"}
FluidUI — экспериментальная функция, которую нужно включить явно. По умолчанию она отключена, пока вы не [включите её](#heading), а её API и форматы файлов могут меняться между выпусками.

@end

FluidUI — инструментарий для создания пользовательских интерфейсов на Go. Вы описываете окно с помощью функций Go, а FluidUI отрисовывает его на GPU. Никаких HTML, JavaScript и веб-представлений.

Он входит в состав Wails v3. Окно FluidUI является окном Wails, поэтому меню, диалоговые окна, системный трей, события и сервисы работают так же, как в любом приложении Wails. Используйте FluidUI, если хотите написать всё приложение на Go.

## Небольшая программа

Это полноценное приложение: окно со строкой текста и кнопкой.

```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	greeting := fluidui.NewProperty("Hello")
	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(greeting).FontSize(24),
			fluidui.Button("Greet").Do(func() error {
				greeting.Set("Hello from Go")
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
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`greeting` — это `Property`: значение, за которым следит окно. При нажатии кнопки свойство меняется, а вместе с ним меняется и текст.

## Что вы получаете

- **Компоненты:** кнопки, поля, таблицы, списки, диаграммы, диалоговые окна и многое другое. См. [галерею компонентов](/experimental/fluidui/components/).
- **Темы:** два варианта оформления, каждый в светлом и тёмном исполнении, а также собственные цвета.
- **Анимация:** появление, исчезновение, переходы и трансформации любых элементов.
- **Конструктор:** необязательный [визуальный редактор](/experimental/constructor/) для экранов, описанных в файлах представлений.
- **Агенты:** ИИ-агент может сделать снимок вашего приложения и использовать его в процессе разработки.

FluidUI работает в macOS, Windows и Linux, а также в iOS и Android, поддержка которых [появилась позже поддержки настольных платформ](/experimental/fluidui/mobile/).

## Включение

[Установите](/experimental/fluidui/install/) Go и `wails3`. При создании проекта из шаблона FluidUI эта функция включается автоматически, поэтому дополнительно настраивать ничего не нужно. О переменной среды см. раздел [«Включение FluidUI»](/experimental/fluidui/install/#turn-fluidui-on).

## Создание приложения

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

При первом запуске разрешаются зависимости модулей Go и компилируется инструментарий, поэтому процесс занимает одну-две минуты. Затем откроется окно с вопросом о том, как вас зовут. Введите имя и нажмите **«Поприветствовать»**.

@image{light="/assets/fluidui/starter-light.webp" dark="/assets/fluidui/starter-dark.webp" alt="Начальное приложение: заголовок с вопросом о том, как вас зовут, поле имени и кнопка «Поприветствовать»" expand}

Проект содержит следующие файлы:

| Файл | Назначение |
| --- | --- |
| `main.go` | Всё приложение |
| `AGENTS.md` | Инструкции для ИИ-агентов, работающих над проектом |
| `wails.yaml`, `build/` | Порядок сборки и упаковки, а также используемые изображения |

Проект также содержит репозиторий Git и первый коммит. Добавьте `--no-git`, чтобы не создавать их, или `--look australis`, чтобы начать с другого варианта оформления.

### Начало работы с макетом

Также доступны шаблоны с боковой панелью, панелью в системном трее, мастером и другими распространёнными структурами. См. [«Начало работы с макетом»](/experimental/fluidui/reference/#start-from-a-layout).

## С чего начать

Читайте эти материалы по порядку.

**Начало работы**

1. [Установка](/experimental/fluidui/install/)
2. [Быстрый старт](/experimental/fluidui/first-app/)
3. [Руководство: приложение для заметок](/tutorials/05-notes-fluidui/)
4. [Как работает FluidUI](/experimental/fluidui/how-it-works/)

**Создание интерфейса**

- [Макет](/experimental/fluidui/layout/)
- [Состояние и привязка](/experimental/fluidui/state/)
- [События и действия](/experimental/fluidui/events/)
- [Списки, формы и данные](/experimental/fluidui/notes-app/)
- [Экраны и навигация](/experimental/fluidui/screens/)
- [Собственные компоненты](/experimental/fluidui/components-in-go/)
- [Окна](/experimental/fluidui/windows/)

**Внешний вид и поведение**

- [Темы и стили оформления](/experimental/fluidui/themes/)
- [Фоны](/experimental/fluidui/backgrounds/)
- [Анимация](/experimental/fluidui/motion/)

**Тестирование и выпуск**

- [Снимки экрана и ИИ-агенты](/experimental/fluidui/agents/)
- [Руководство: разработка с ИИ-агентом](/experimental/fluidui/agent-tutorial/)
- [Сборка и упаковка](/experimental/fluidui/build/)
- [Телефоны и планшеты](/experimental/fluidui/mobile/)

**Справочник**

- [Галерея компонентов](/experimental/fluidui/components/)
- [Компоненты](/experimental/fluidui/reference/components/)
- [Команды](/experimental/fluidui/reference/)
- [Состояние при повторной сборке](/experimental/fluidui/rebuild-state/)
- [Известные ограничения](/experimental/fluidui/what-to-expect/)

## Расскажите нам о результатах

FluidUI — экспериментальная функция, поэтому мы хотим узнать о вашем опыте. Опубликуйте сообщение в [категории Experiments в GitHub Discussions](https://github.com/wailsapp/wails/discussions/categories/experiments). Расскажите, что вы пробовали, что произошло и какую платформу использовали. Снимки экрана будут полезны. Нам особенно важно знать, на каком этапе инструкции на этих страницах перестали работать и что вы пытались создать, но не смогли.

Далее: [Установка](/experimental/fluidui/install/).
