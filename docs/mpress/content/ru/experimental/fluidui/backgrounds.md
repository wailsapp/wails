---
title: "Фоны"
description: "Задавайте любому контейнеру цвет, градиент или изображение из Go или JSON-представления, используя цвета темы, которые меняются вместе со светлой и тёмной темами"
slug: "experimental/fluidui/backgrounds"
sourcePath: "experimental/fluidui/backgrounds.md"
---

Любому элементу можно одной строкой задать цвет, градиент или фоновое изображение:

<!-- compile: note -->
```go
func note() fluidui.Element {
	return fluidui.Card(fluidui.Text("Notes")).Background(fluidui.Solid(fluidui.ColorMuted)).Radius(12)
}
```

@image{light="/assets/fluidui/bg-note-light.webp" dark="/assets/fluidui/bg-note-dark.webp" alt="Карточка на фоне приглушённого цвета" expand}

@note{type="caution" title="Экспериментальная возможность"}
FluidUI — экспериментальная возможность, которую нужно включить явно. Прежде чем следовать инструкциям на этой странице, [включите её](/experimental/fluidui/#turn-it-on).
@end

`Background` отвечает за отрисовку, а не за компоновку: он не изменяет размер элемента. `Fill` — модификатор компоновки, не имеющий к этому отношения.

Для `Card`, `Dialog`, `Sheet`, `Popover` или `HoverCard` значение `Background` заменяет только заливку. Рамка, тень и углы оформления сохраняются и меняются при смене оформления или темы.

## Полная программа

Ниже приведено полное приложение с двумя фонами: цветом темы на карточке и градиентом на баннере:

<!-- compile: background -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Card(fluidui.Text("A note").Weight(600)).Background(fluidui.Solid(fluidui.ColorMuted)).Radius(12),
			fluidui.FlexColumn().Height(fluidui.Px(120)).Fluid().Radius(16).
				Background(fluidui.LinearFill(135, fluidui.ColorPrimary, fluidui.RGB(0x7c3aed))).Shadow(fluidui.Elevation(2)...),
		).Padding(24).Gap(16)
	}

	app := application.New(application.Options{
		Name: "background",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "background", Width: 420, Height: 320,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/bg-background-light.webp" dark="/assets/fluidui/bg-background-dark.webp" alt="Запущенная полная программа: карточка приглушённого цвета темы и баннер с градиентом от основного цвета к фиолетовому и с тенью" expand}

### Функции заливки

`fluidui.Solid` задаёт один цвет, `fluidui.LinearFill` — градиент под углом CSS, а `fluidui.RadialFill` — градиент от центра. `fluidui.BitmapFill` покрывает блок изображением, а `fluidui.TileFill` повторяет изображение; в обоих случаях его можно наложить на цвет с помощью `Over`. `Background`, `Radius`, `Border` и `Shadow` можно применять в любом порядке, и ни одна из этих функций не изменяет компоновку. `fluidui.ColorPrimary` и другие цвета темы меняются вместе со светлой и тёмной темами, в том числе при использовании в качестве опорных цветов градиента. Значение `Background` для `Card` или `Dialog` заменяет его заливку, а рамка, тень и углы оформления сохраняются, если их также не переопределить. Дочерние элементы не обрезаются по скруглённым углам, пока вы не вызовете `ClipContent`.

### Запуск всех примеров

Чтобы увидеть всё содержимое этой страницы в одном окне, выполните следующую команду из `v3`:

```sh
go run ./internal/fluidui/examples/backgrounds
```

## Цвета

`fluidui.Solid` принимает любое значение `color.Color` или цвет темы, который меняется вместе с темой:

<!-- compile: solid -->
```go
func solid() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(80, 80).Background(fluidui.Solid(fluidui.RGB(0x1e3a8a))),
		fluidui.FlexColumn().Size(80, 80).Background(fluidui.Solid(fluidui.ColorPrimary)),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-solid-light.webp" dark="/assets/fluidui/bg-solid-dark.webp" alt="Два блока: один собственного цвета, другой — основного цвета темы" expand}

Цвет темы определяется заново при каждой отрисовке, поэтому для поддержки светлой и тёмной тем дополнительный код не нужен. Предусмотрено по одному цвету для каждого из следующих значений: `ColorBackground`, `ColorForeground`, `ColorCard`, `ColorPopover`, `ColorPrimary`, `ColorSecondary`, `ColorMuted`, `ColorMutedForeground`, `ColorAccent`, `ColorDestructive`, `ColorBorder` и `ColorSidebar`. Значение, полученное из темы в Go, например `theme.Primary`, является обычным цветом и не изменяется.

## Градиенты

`fluidui.LinearFill` принимает угол в градусах CSS: 0 направляет градиент вверх, 90 — вправо, 180 — вниз. `fluidui.RadialFill` создаёт стандартный для CSS эллипс от центра. Обе функции принимают от двух до восьми цветов, равномерно распределённых по градиенту; цвета темы также можно использовать как опорные цвета:

<!-- compile: gradients -->
```go
func gradients() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(160, 80).Background(fluidui.LinearFill(135, fluidui.ColorPrimary, fluidui.RGB(0x7c3aed))),
		fluidui.FlexColumn().Size(160, 80).Background(fluidui.RadialFill(fluidui.RGB(0xfde68a), fluidui.RGB(0xf97316))),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-gradients-light.webp" dark="/assets/fluidui/bg-gradients-dark.webp" alt="Линейный градиент от основного цвета к фиолетовому и радиальный градиент от янтарного цвета" expand}

### Опорные точки градиента

`fluidui.Stop` размещает цвет в позиции от 0 до 1, а окружающие его цвета распределяются по правилам CSS. Две опорные точки в одной позиции создают резкую границу:

<!-- compile: stops -->
```go
func stops() fluidui.Element {
	return fluidui.FlexColumn().Size(240, 40).Background(fluidui.LinearFill(90,
		fluidui.RGB(0x0ea5e9), fluidui.Stop(.4, fluidui.RGB(0x0ea5e9)), fluidui.Stop(.4, fluidui.ColorAccent), fluidui.ColorAccent))
}
```

@image{light="/assets/fluidui/bg-stops-light.webp" dark="/assets/fluidui/bg-stops-dark.webp" alt="Индикатор выполнения, нарисованный с помощью опорных точек градиента" expand}

Во всех остальных случаях задайте `fluidui.Paint{Gradient: &fluidui.Gradient{...}}` самостоятельно. `fluidui.Gradient` может начинаться и заканчиваться в любом месте блока, а его вариант `CircleGradient` образует правильную окружность в блоке любой формы.

## Изображения

`fluidui.BitmapFill` покрывает блок изображением, обрезая его с сохранением пропорций и располагая по центру, что подходит для фотографий. `fluidui.TileFill` повторяет изображение в его естественном размере, что подходит для узоров. Загрузите растровое изображение один раз и используйте его совместно:

<!-- compile: setup -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

var photo, paper *fluidui.Bitmap

func main() {
	var err error
	if photo, err = fluidui.LoadBitmap("photo.jpg"); err != nil {
		log.Fatal(err)
	}
	if paper, err = fluidui.LoadBitmap("paper.png"); err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Backgrounds",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Backgrounds", Width: 720, Height: 480,
		Content: window.Content(images),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

<!-- compile: images -->
```go
func images() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(240, 160).Background(fluidui.BitmapFill(photo)).Radius(16),
		fluidui.FlexColumn().Size(240, 160).Background(fluidui.TileFill(paper)),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-images-light.webp" dark="/assets/fluidui/bg-images-dark.webp" alt="Фотография, покрывающая блок со скруглёнными углами, и бумажный узор, заполняющий плитками другой блок" expand}

### Масштабирование, повторение и позиционирование

`Fit` принимает то же значение `fluidui.ImageFit`, что и изображение; `Repeat` принимает `fluidui.Repeat`, `fluidui.RepeatX`, `fluidui.RepeatY` или `fluidui.NoRepeat`; а `Position` размещает изображение аналогично процентным значениям CSS — от 0,0 в левом верхнем углу до 1,1 в правом нижнем. Каждая функция возвращает новый объект отрисовки, поэтому одно растровое изображение можно использовать разными способами:

<!-- compile: placed -->
```go
func placed() fluidui.Element {
	return fluidui.FlexColumn().Size(320, 80).Background(fluidui.BitmapFill(photo).Position(.5, 0))
}
```

@image{light="/assets/fluidui/bg-placed-light.webp" dark="/assets/fluidui/bg-placed-dark.webp" alt="Баннер, на котором показана верхняя часть фотографии" expand}

<!-- compile: band -->
```go
func band() fluidui.Element {
	return fluidui.FlexColumn().Size(320, 80).Background(fluidui.TileFill(paper).Repeat(fluidui.RepeatX))
}
```

@image{light="/assets/fluidui/bg-band-light.webp" dark="/assets/fluidui/bg-band-dark.webp" alt="Бумажный узор, повторяющийся только по полосе" expand}

### Изображения, встроенные в приложение

`fluidui.LoadBitmap` читает файл во время работы приложения, поэтому этот файл необходимо поставлять вместе с ним. Чтобы вместо этого встроить изображения в приложение, добавьте их с помощью пакета Go `embed` и декодируйте через `fluidui.DecodeBitmap`, который принимает любой источник чтения. После этого изображения будут находиться в исполняемом файле, куда бы его ни переместили:

<!-- compile: embedded -->
```go
package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// pictures is the images folder beside this file, built into the application.
//
//go:embed images
var pictures embed.FS

// picture decodes one of them. PNG, JPEG and GIF need nothing more.
func picture(name string) *fluidui.Bitmap {
	file, err := pictures.Open("images/" + name)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	bitmap, err := fluidui.DecodeBitmap(file)
	if err != nil {
		log.Fatalf("%s: %v", name, err)
	}
	return bitmap
}

func main() {
	photo, paper := picture("photo.jpg"), picture("paper.png")
	content := func() fluidui.Element {
		return fluidui.FlexRow(
			fluidui.FlexColumn().Size(240, 160).Background(fluidui.BitmapFill(photo)).Radius(16),
			fluidui.FlexColumn().Size(240, 160).Background(fluidui.TileFill(paper)),
		).Gap(8).Padding(24)
	}
	app := application.New(application.Options{
		Name: "Embedded",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Embedded", Width: 560, Height: 240,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Декодируйте каждое изображение один раз, как в этом примере, и совместно используйте полученное растровое изображение. Дополнительное значение `Background`, которое на него ссылается, ничего не стоит. Изображения представления встраиваются автоматически. См. раздел [В представлении](#--2).

### Как отрисовываются изображения

При использовании `fluidui.ImageNone` одному пикселю изображения соответствует один логический пиксель; именно так работает `TileFill`. Для большого изображения в маленьком блоке один раз загружается только уменьшенная версия нужного блоку размера, поэтому изображение остаётся неподвижным, а затраты определяются размером блока. Растровое изображение отрисовывается в размере, в котором его показывает блок. Уменьшенные версии создаются при первой необходимости и сохраняются.

## Слои

Как и в CSS, объект отрисовки содержит цвет, наложенный на него градиент и изображение поверх обоих. `Over` накладывает одно на другое, поэтому сквозь прозрачное изображение или опорную точку видно содержимое под ним:

<!-- compile: layers -->
```go
func layers() fluidui.Element {
	scrim := fluidui.LinearFill(180, color.NRGBA{}, color.NRGBA{A: 180})
	return fluidui.FlexColumn(fluidui.Text("Welcome")).Size(320, 120).Padding(16).
		Background(fluidui.BitmapFill(paper).Over(scrim.Over(fluidui.Solid(fluidui.ColorCard)))).Radius(16)
}
```

@image{light="/assets/fluidui/bg-layers-light.webp" dark="/assets/fluidui/bg-layers-dark.webp" alt="Изображение, послойно наложенное на цвет" expand}

## Рамка, тень и радиус скругления

`Border` и `Shadow` можно применять вместе с `Background` и `Radius` в любом порядке. Для рамки задаётся объект отрисовки, поэтому она может иметь градиент, но не изображение. Если указать изображение, `AddTree` возвращает соответствующую ошибку. `fluidui.Elevation` создаёт тень заданного уровня. Для виджета, который рисует панель, каждая из этих функций заменяет соответствующую часть панели, оставляя остальное оформлению.

<!-- compile: framed -->
```go
func framed() fluidui.Element {
	return fluidui.FlexColumn().Size(200, 120).
		Radius(14).
		Background(fluidui.Solid(fluidui.ColorCard)).
		Border(1, fluidui.Solid(fluidui.ColorBorder)).
		Shadow(fluidui.Elevation(2)...)
}
```

@image{light="/assets/fluidui/bg-framed-light.webp" dark="/assets/fluidui/bg-framed-dark.webp" alt="Карточка с собственной рамкой, тенью и скруглёнными углами" expand}

`WithSurface` задаёт целый `fluidui.SurfaceStyle` сразу и заменяет предыдущее значение, включая панель оформления.

## Обрезка дочерних элементов по углам

Без явного указания ничего не обрезается. `ClipContent` удерживает дочерние элементы внутри скруглённого блока элемента, чтобы изображение или дочерний элемент, занимающий всю доступную область, обрезался по углам:

<!-- compile: clipped -->
```go
func clipped() fluidui.Element {
	return fluidui.Card(
		fluidui.Image(photo).Fit(fluidui.ImageCover).Fluid().Height(fluidui.Px(120)),
		fluidui.Text("A long way down"),
	).Padding(0).ClipContent()
}
```

@image{light="/assets/fluidui/bg-clipped-light.webp" dark="/assets/fluidui/bg-clipped-dark.webp" alt="Фотография, обрезанная по скруглённым углам карточки, над подписью" expand}

Используются углы `Radius` элемента либо углы панели, которую рисует его оформление. Дочерние элементы заканчиваются с внутренней стороны рамки, поэтому она остаётся целой, а собственная тень элемента находится за пределами области обрезки. Щелчок по обрезанной части не достигает дочернего элемента. Компоновка не меняется, а дочерний элемент, открывающий наложение, по-прежнему открывает его поверх всего содержимого.

## В представлении

`background` в JSON-представлении принимает те же значения, что и аналогичное свойство CSS: цвета, `linear-gradient(...)`, `radial-gradient(...)` и `url(file)`:

<!-- view: gradient -->
```json
{ "id": "banner", "type": "column", "style": {
  "height": "120px", "border-radius": "12px",
  "background": "linear-gradient(135deg, var(--w-accent), #7c3aed)"
} }
```

### Изображения в представлении

`url(file)` указывает файл из папки представления. Храните изображения в папке проекта
`views/assets` и указывайте их как `url(assets/photo.jpg)`. Эта папка встраивается вместе с представлениями,
поэтому изображения также входят в собранное приложение. Файлы PNG, JPEG и GIF, расположенные непосредственно рядом с
представлениями, также включаются в сборку. Изображение из любого другого места может отображаться во время работы над представлением, но
не включается в исполняемый файл.

### Размер, повторение и позиционирование

Изображение располагается как в CSS: в естественном размере, начиная с левого верхнего угла, и повторяется, поэтому для фотографии следует использовать `background-size`:

<!-- view: photo -->
```json
{ "id": "hero", "type": "column", "style": {
  "height": "200px",
  "background": "url(assets/photo.jpg)",
  "background-size": "cover",
  "background-repeat": "no-repeat",
  "background-position": "center"
} }
```

| Свойство | Значения |
| --- | --- |
| `background` | Цвет, градиент, `url(file)` или их слои |
| `background-color` | Цвет под содержимым `background` |
| `background-size` | `auto`, `cover`, `contain` или `100% 100%` |
| `background-repeat` | `repeat`, `no-repeat`, `repeat-x` или `repeat-y` |
| `background-position` | Ключевые слова или проценты, например `center`, `top left` или `50% 25%` |
| `overflow` | `hidden` или `clip` удерживает дочерние элементы внутри скруглённой области, как и `ClipContent`. Значение по умолчанию — `visible` |

### Слои и градиенты

Слои задаются так же, как в CSS, причём в последнем указывается цвет. Изображение располагается поверх градиента:

<!-- view: layers -->
```json
{ "id": "layered", "type": "column", "style": {
  "height": "120px",
  "background": "url(assets/leaf.png), var(--w-surface) linear-gradient(90deg, #7c3aed88, #7c3aed00)"
} }
```

Для углов градиента используются `deg`, `grad`, `rad` или `turn`, а также `to right`, `to top left` и аналогичные значения. Положения цветовых точек задаются в процентах от 0% до 100%. Радиальные градиенты принимают `circle` или `ellipse`, а также `at` с указанием позиции. `conic-gradient`, `repeating-linear-gradient`, цветовые точки в пикселях и размеры наподобие `closest-side` не отрисовываются; представление, в котором используется одно из таких значений, сообщает об этом.

### Токены темы

Токены темы можно использовать везде, где допустим цвет, в том числе в цветовых точках градиента. Они реагируют на смену темы независимо от того, заданы ли в файле, в строке списка или через привязку:

| Токен | Цвета |
| --- | --- |
| `--w-bg` | фон страницы |
| `--w-surface` | фон карточки или панели |
| `--w-surface-2` | фон менее заметной панели, приглушённый фон |
| `--w-text` | текст |
| `--w-muted`, `--w-muted-foreground` | менее заметный текст, как его отображает свойство `muted` текста |
| `--w-accent` | фирменный цвет |
| `--w-border` | границы и разделительные линии |
| `--w-danger` | ошибки и необратимые действия |

`--w-muted` — это цвет текста, поэтому такой фон не будет отличаться от расположенного на нём текста. Используйте `--w-surface-2`, как рекомендует `wails3 edit check`.

### Карточки и файлы изображений

Для представления на `card`, `dialog` или `sheet` действует то же правило: `background` заменяет заливку, а граница, тень и углы берутся из оформления, если `border`, `box-shadow` или `border-radius` не задают иное. Чтобы прокручивать выходящее за границы содержимое, используйте компонент `scroll`: `overflow` только обрезает его.

`url` находит свой файл так же, как `src` компонента изображения: рядом с представлением или в `assets/`. Он таким же образом включается в пакет приложения; запущенный `wails3 dev` сразу отображает сохранённые изменения файла, а об отсутствующем файле сообщается теми же словами в `background`. Содержимое под отсутствующим изображением продолжает отрисовываться.

## Чего фон не делает

- **Дочерние элементы не обрезаются.** Дочерний элемент, доходящий до скруглённого угла, отрисовывается поверх него, если у элемента не задано `ClipContent`.
- **Элементы управления принимают цвета.** Кнопка, поле ввода и аналогичные элементы сами отрисовывают свою заливку, поэтому представление сообщает о градиенте или изображении на таком элементе и предлагает поместить его в контейнер. В Go заданное для такого элемента `Background` располагается под отрисованной им заливкой.
- **Одно изображение за одну отрисовку.** При морфинге между двумя изображениями первое постепенно исчезает, в середине перехода отображаются расположенные под ними цвет и градиент, а затем постепенно появляется следующее изображение. Сохранённый снимок морфинга хранит режим вписывания и положение изображения, но не его пиксели.
- **Окна FluidUI отрисовывают всё это.** В программном рендерере FluidUI градиент отрисовывается полностью, но изображение выводится один раз без замощения.

Далее: [Движение](/experimental/fluidui/motion/).
