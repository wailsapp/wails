---
title: "Анимация"
description: "Анимация нативного интерфейса на Go: готовые эффекты, появление и исчезновение, переходы и шейдеры, морфинг, текст, частицы и стекло"
slug: "experimental/fluidui/motion"
sourcePath: "experimental/fluidui/motion/index.md"
---

FluidUI отрисовывает каждый виджет на GPU, поэтому всё на экране может двигаться: карточка может появиться с именованным готовым эффектом, панель — преобразоваться в более крупную с сохранением работоспособности элементов управления, а компонент — исчезнуть с эффектом ряби или с вашим собственным шейдером. Всё это реализуется на Go, для тех же виджетов и во всех темах оформления. Вам не придётся осваивать отдельную систему анимации для представлений, и CSS не нужен.

@image{src="/assets/guides/motion/glass.webp" alt="Панель из матового стекла поверх волны частиц, которая поворачивается в 3D и меняет цвет с золотого на бирюзовый; панель размывает волну, когда та проходит позади неё" expand}

@note{type="caution" title="Экспериментальная возможность"}
FluidUI — экспериментальная возможность, которую нужно включить самостоятельно. Прежде чем следовать инструкциям на этой странице, [включите её](/experimental/fluidui/#turn-it-on).

@end

## Сначала посмотрите

Самый быстрый способ увидеть всё это — обзор, который представляет собой один `main.go`, доступный для чтения и копирования:

```sh
wails3 init -n tour -t fluid-motion
cd tour
wails3 dev
```

@image{src="/assets/guides/motion/tour.png" alt="Обзор анимации" expand}

## Выберите нужный вариант

| Что требуется | Что использовать | Компоновка |
| --- | --- | --- |
| Именованная анимация | [Готовые эффекты](/experimental/fluidui/motion/enter-and-exit/#presets) | Остаётся неподвижной |
| Появление, исчезновение или реакция на наведение и нажатие | [`MotionSpec`](/experimental/fluidui/motion/enter-and-exit/) | Остаётся неподвижной до завершения |
| Вытеснение, диафрагма, растворение, рябь или собственный шейдер | [Переходы компонентов](/experimental/fluidui/motion/transitions/) | Сохраняет своё место |
| Одновременное изменение размера, цвета и радиуса | [Состояния морфинга](/experimental/fluidui/motion/morphing/) | Перемещается вместе с ним |
| Перемещение элемента управления к другому родительскому элементу | [Общие элементы](/experimental/fluidui/motion/morphing/#shared-elements) | Перемещается вместе с ним |
| Объединение двух элементов управления в один | [Структурный морфинг](/experimental/fluidui/motion/morphing/#structural-morphs) | Перемещается вместе с ним |
| Переход между экранами с перелётом совпадающих элементов | [Переходы между сценами](/experimental/fluidui/motion/scenes/) | Новая страница занимает её место |
| Последовательное перемещение букв текста | [Анимация текста](/experimental/fluidui/motion/text-and-effects/#text) | Остаётся неподвижной |
| Частицы, стекло, вытеснения и фильтры | [Эффекты](/experimental/fluidui/motion/text-and-effects/) | Остаётся неподвижной |
| Любой из этих вариантов без написания кода на Go | [Анимация в представлениях](/experimental/fluidui/motion/views/) | |

Различие в последнем столбце имеет значение. Большинство видов анимации меняют отрисовку, но не расположение элементов: анимируемый при появлении виджет уже находится на своём месте в компоновке и принимает там щелчки. Морфинг изменяет саму компоновку, а окружающие виджеты следуют за ним.

## UI окна

Для декларативной анимации не требуется ничего, кроме элемента. Операции с виджетом по его ID выполняются через `fluidui.UI` окна, который `window.WithView` предоставляет при открытии окна:

<!-- compile: setup -->
```go
package main

import (
	"image/color"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// screen is the window's UI. Use it from OnClick, which runs on the UI thread.
var screen *fluidui.UI

// tile is a coloured box, which the examples in this guide animate.
func tile(id, label string) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(180), Height: fluidui.Px(96), Padding: fluidui.AllEdges(14), NoShrink: true},
		fluidui.Text(label).ID(id+"-label").Weight(600),
	).ID(id).WithSurface(fluidui.SurfaceStyle{Radius: 14, Fill: fluidui.Paint{Color: color.NRGBA{R: 82, G: 104, B: 232, A: 255}}})
}

func content() fluidui.Element {
	return fluidui.FlexColumn(tile("first", "Hello").WithAnimationPreset("fadeInUp")).Padding(24)
}

func main() {
	app := application.New(application.Options{
		Name: "Motion",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Motion", Width: 640, Height: 400,
		Content: window.Content(content, window.WithView(func(v *window.View) { screen = v.UI })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Действие из `Do` выполняется вне потока UI, поэтому обращается к этим вызовам через `screen.Post(func() { ... })`. Задавать `fluidui.Property` безопасно из любого места, поэтому `BindVisible` и `BindMorphState` обычно являются более простым способом запустить что-либо из действия.

## Уменьшение движения

Пользователям, включившим **уменьшение движения** в системных настройках, не следует задавать этот параметр отдельно в каждом приложении. При открытии окно считывает эту настройку и записывает её в `UI.ReducedMotion`, а затем отслеживает её изменения. Задайте это поле самостоятельно, чтобы предоставить такой выбор в настройках приложения. При следующем изменении системной настройки заданное вами значение будет заменено.

Когда уменьшение движения включено, ничто не движется, но всё по-прежнему оказывается там, где должно было завершить движение:

| Возможность | При уменьшении движения |
| --- | --- |
| Готовые эффекты и `MotionSpec` появления | Конечное состояние отображается сразу. Зацикленные анимации остаются неподвижными |
| `RemoveAnimated` | Удаляет сразу |
| `BindVisible` с исчезновением | Скрывает сразу |
| Переходы компонентов | Показывает или скрывает сразу |
| `MorphComponent`, состояния морфинга, общие элементы, структурный морфинг | Сразу отображается конечное состояние |
| Переходы между сценами | Новая страница отображается сразу |
| Анимация текста | Обычный текст |
| Переходы элементов управления, индикаторы вкладок, всплывающие элементы | Сразу |
| `OnFrame` | Перестаёт вызываться, поэтому часы останавливаются, а окно переходит в режим ожидания |
| Перетаскивание с помощью `MotionSpec.Drag` | По-прежнему работает, поскольку движение выполняет пользователь |

Функция отрисовки, считывающая показания часов, должна сама проверять, включено ли уменьшение движения. `OnFrame` делает это за вас. Если вы используете `Widget.OnStep`, проверяйте `UI.ReducedMotion` — пользовательский элемент может сделать это с помощью `CustomElementContext.ReducedMotion`.

## Проверьте результат

`wails3 shot` выполняет отрисовку с включённым уменьшением движения, поэтому показывает конечное состояние анимации, а не само движение. Чтобы увидеть движение, запустите приложение с адресом и запишите его:

```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

Инструменты `start_video` и `stop_video` записывают кадры по мере их отрисовки, а `input` нажимает кнопки. Сначала включите `show_input`, и запись покажет выполненные действия: указатель, который перемещается в соответствии с событиями `move` (при использовании `duration_ms` он движется плавно), собственные состояния наведения и нажатия приложения под ним, кольцо при каждом щелчке и вводимые клавиши. Именно так `v3/internal/fluidui/scripts/motion-gifs.py` создал иллюстрации для этого руководства на реальном GPU.

## Дальнейшие шаги

- [Готовые эффекты, появления и исчезновения](/experimental/fluidui/motion/enter-and-exit/)
- [Переходы и шейдеры](/experimental/fluidui/motion/transitions/)
- [Морфинг между состояниями](/experimental/fluidui/motion/morphing/)
- [Переход между экранами](/experimental/fluidui/motion/scenes/)
- [Анимация текста, частицы и стекло](/experimental/fluidui/motion/text-and-effects/)
- [Анимация в представлениях](/experimental/fluidui/motion/views/)
