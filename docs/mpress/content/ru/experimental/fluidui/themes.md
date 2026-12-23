---
title: "Темы и стили оформления"
description: "Изменяйте внешний вид приложения с помощью стиля оформления, собственной темы, светлого и тёмного режимов и анимации."
slug: "experimental/fluidui/themes"
sourcePath: "experimental/fluidui/themes.md"
---

Набор виджетов един. Стиль оформления меняет только их внешний вид и движение, но не поведение,
и у каждого стиля есть светлая и тёмная темы. Окно следует системным настройкам оформления,
в том числе когда они меняются при открытом окне, а в macOS им соответствует и строка заголовка. В Linux
для этого нужен портал рабочего стола, сообщающий настройки оформления; среды рабочего стола его предоставляют. Для представления
можно зафиксировать тему с помощью `"mode": "light"` или `"dark"` в его `theme`; новые представления указывают `"system"`.

## Встроенные стили оформления

Доступны два встроенных варианта оформления: `borealis`, используемый по умолчанию, и `australis`. Чтобы попробовать второй,
добавьте параметр в `window.Content` и импортируйте
`github.com/wailsapp/wails/v3/pkg/fluidui/skins`:

```go
Content: window.Content(notes, window.Skin(skins.Australis)),
```

## Создание собственной темы

Чтобы создать собственную тему, опишите изменения и используйте `window.Theme`. Замените `main` в
приложении заметок следующим кодом:

<!-- compile: theme -->
```go
func main() {
	brand, err := skins.ParseTheme("brand", []byte(`{
		"extends": "australis",
		"tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
		"dark": { "primary": "#a78bfa" },
		"metrics": { "buttonHeight": 40 }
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

@image{light="/assets/fluidui/themed-light.webp" dark="/assets/fluidui/themed-dark.webp" alt="Приложение заметок с собственной темой: фиолетовые кнопки, более скруглённые углы и более высокие элементы управления" expand}

### Как применяется тема

Оформление относится к содержимому, а не к окну, поэтому задаётся параметром
`window.Content`, и два окна могут иметь разное оформление. Ему следуют все элементы управления, поскольку
тема изменяет одни и те же виджеты, а не заменяет их. При опечатке в токене выводятся допустимые имена. Используется тот же формат, что и
у файлов тем в [представлениях JSON](/experimental/constructor/components-themes/#make-your-own-theme), поэтому тему также можно хранить во встраиваемом файле.

## Насыщенность текста

На всех платформах текст отрисовывается одинаково — так же, как браузеры отрисовывают его в macOS с
`-webkit-font-smoothing: antialiased`. Эту настройку используют VS Code и многие веб-приложения. Чтобы получить
более насыщенные штрихи, характерные для собственного сглаживания шрифтов macOS, которое по умолчанию используется в нативных приложениях Mac, Safari и
Chrome, добавьте `window.FontSmoothing`:

```go
Content: window.Content(notes, window.FontSmoothing(fluidui.FontSmoothingMacOS)),
```

Эта настройка сильнее всего утолщает светлый текст на тёмном фоне, а крупный текст — немного сильнее,
чем мелкий, как в macOS. Она изменяет только насыщенность штрихов: шрифт, его размер и положение каждого
глифа остаются прежними, поэтому макет не смещается. Настройка подобрана в соответствии с отрисовкой комплектного шрифта Inter
в macOS. Окно считывает её один раз при открытии.

## Добавление движения

Анимация встроена в каждый элемент любого оформления и не требует настройки. Быстрее всего познакомиться со всеми её возможностями поможет обзор, который можно читать и использовать как образец; он доступен как `main.go`. В нём рассматриваются предустановки 97, появление и исчезновение, переходы компонентов и шейдеры, морфинг, текст, частицы и стекло:

```sh
wails3 init -n tour -t fluid-motion
```

### Полный пример

Это полноценная программа. Плитка плавно появляется и поднимается, при наведении приподнимается ещё выше, а кнопки скрывают её с помощью анимации исчезновения и посредством морфинга изменяют её размер:

<!-- compile: motion -->
```go
package main

import (
	"image/color"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func content() fluidui.Element {
	shown, look := fluidui.NewProperty(true), fluidui.NewProperty("small")
	spec := &fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithY(24),
		Animate:    animations.NewProps().WithOpacity(1),
		Exit:       animations.NewProps().WithOpacity(0).WithScale(.8),
		WhileHover: animations.NewProps().WithScale(1.04),
		Transition: animations.TweenTransition(.3, animations.EaseOut),
	}
	fill := fluidui.Paint{Color: color.NRGBA{R: 82, G: 104, B: 232, A: 255}}
	return fluidui.FlexColumn(
		fluidui.Card(fluidui.Text("Hello").Weight(600)).ID("tile").
			WithSurface(fluidui.SurfaceStyle{Radius: 14, Fill: fill}).Width(fluidui.Px(200)).
			WithMotion(spec).BindVisible(shown).
			WithMorphStates(fluidui.MorphStates{
				Initial: "small",
				States: map[string]func(*fluidui.ComponentMorph){
					"small": nil,
					"large": func(m *fluidui.ComponentMorph) {
						m.Part("tile").Flex.Width = fluidui.Px(360)
						m.Part("tile").Surface.Radius = 40
					},
				},
			}).BindMorphState(look),
		fluidui.Button("Show or hide").OnClick(func() { shown.Set(!shown.Get()) }),
		fluidui.Button("Morph").Variant(fluidui.Outline).OnClick(func() {
			look.Set(map[string]string{"small": "large", "large": "small"}[look.Get()])
		}),
	).Padding(24).Gap(12)
}

func main() {
	app := application.New(application.Options{
		Name: "Motion",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Motion", Width: 480, Height: 340,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/motion-light.webp" dark="/assets/fluidui/motion-dark.webp" alt="Пример анимации: плитка с кнопками «Показать или скрыть» и «Морфинг»" expand}

### Что изменяет анимация

Анимация изменяет отрисовку, поэтому макет и области нажатия остаются на месте до завершения анимации исчезновения. Морфинг
изменяет сам компонент, а его элементы управления продолжают работать во время движения. Окно следует системной
настройке **уменьшения движения**; когда она включена, всё сразу переходит в конечное состояние.

`wails3 shot` показывает конечное состояние анимации. В представлениях JSON такая же анимация задаётся
ключом [`motion`](/experimental/constructor/more/#make-it-move-in-a-view). Полное описание приведено в
[руководстве по анимации](/experimental/fluidui/motion/), а файл `AGENTS.md` каждого проекта объясняет агенту,
как её использовать.

Далее: [Фоны](/experimental/fluidui/backgrounds/).
