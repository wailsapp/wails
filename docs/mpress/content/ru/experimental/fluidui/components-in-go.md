---
title: "Собственные компоненты"
description: "Повторно используйте части интерфейса FluidUI, создавая функции Go, которые возвращают элемент."
slug: "experimental/fluidui/components-in-go"
sourcePath: "experimental/fluidui/components-in-go.md"
---

Собственный компонент — это функция Go, которая возвращает `fluidui.Element`. Ничего регистрировать или генерировать не нужно.

## Функция, возвращающая элемент

```go
// statTile is a caption over a large number.
func statTile(caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).FontSize(12).Muted(),
		fluidui.Text("").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}
```

При каждом использовании меняются только параметры. `caption` — фиксированный текст. `value` — это `fluidui.Ref`, как и `fluidui.Property`, поэтому при изменении числа оно обновляется следом. `Grow(1).Basis(fluidui.Px(0))` назначает плиткам в строке [одинаковую ширину](/experimental/fluidui/layout/#growing-and-shrinking).

Функция возвращает обычный элемент, поэтому вызывающий код может продолжить цепочку вызовов, как в `statTile("Visits", visits).Width(fluidui.Px(200))`. Если параметров много, вместо них передавайте структуру.

Вызывайте функцию каждый раз, когда нужен новый экземпляр. `Element` может находиться в окне только один раз, поэтому не сохраняйте его в переменной для двукратного использования.

## Состояние

Место создания свойства определяет, кто получает к нему общий доступ.

- **Передано извне**, как `value` выше: свойство принадлежит вызывающему коду, который может читать и изменять его. Используйте этот вариант, если значение важно чему-либо за пределами компонента.
- **Создано внутри** функции: каждый вызов получает собственное свойство, недоступное остальному коду. Используйте этот вариант для состояния, относящегося только к самому компоненту.

```go
// tally counts presses. Each tally has a count of its own.
func tally(label string) fluidui.Element {
	count := fluidui.NewProperty(0)
	shown := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("%s: %d", label, n)
	})
	return fluidui.Button("").BindText(shown).Variant(fluidui.Outline).OnClick(func() {
		count.Set(count.Get() + 1)
	})
}
```

Функция содержимого окна выполняется один раз, поэтому при изменении счётчика `tally` не вызывается повторно, а счётчик не сбрасывается.

## Программа целиком

Одна плитка, использованная три раза, и два счётчика:

<!-- compile: components -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// statTile is a caption over a large number.
func statTile(caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).FontSize(12).Muted(),
		fluidui.Text("").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}

// tally counts presses. Each tally has a count of its own.
func tally(label string) fluidui.Element {
	count := fluidui.NewProperty(0)
	shown := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("%s: %d", label, n)
	})
	return fluidui.Button("").BindText(shown).Variant(fluidui.Outline).OnClick(func() {
		count.Set(count.Get() + 1)
	})
}

func main() {
	visits := fluidui.NewProperty("1,204")
	signups := fluidui.NewProperty("87")
	revenue := fluidui.NewProperty("£3,420")

	dashboard := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.FlexRow(
				statTile("Visits", visits),
				statTile("Sign-ups", signups),
				statTile("Revenue", revenue),
			).Gap(12),
			fluidui.FlexRow(tally("Coffee"), tally("Tea")).Gap(8),
			fluidui.Button("Refresh").OnClick(func() {
				visits.Set("1,311")
				signups.Set("92")
				revenue.Set("£3,610")
			}),
		).Padding(24).Gap(16)
	}

	app := application.New(application.Options{
		Name: "Dashboard",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Dashboard", Width: 600, Height: 280,
		Content: window.Content(dashboard),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

## Идентификаторы в компоненте

Компоненту не нужны собственные идентификаторы, поэтому его можно использовать сколько угодно раз. Окно определяет каждый виджет по его расположению.

Назначайте виджету идентификатор, только если его должно находить что-либо: ваш код, ИИ-агент, тест или другой элемент через `Trigger`, `CloseTarget` или `For`. Идентификатор уникален в пределах окна, поэтому никогда не задавайте фиксированный идентификатор внутри функции, которую вызываете дважды. Передавайте его как параметр:

```go
// setting is a switch with a caption. Pressing the caption flips the switch.
func setting(id, label string, on fluidui.Ref[bool]) fluidui.Element {
	return fluidui.FlexRow(
		fluidui.Switch().ID(id).BindChecked(on),
		fluidui.NewLabel(label).For(id),
	).Gap(8).Align(fluidui.AlignCenter)
}
```

Чтобы назначить имя всему компоненту, вызовите `ID` для значения, возвращённого функцией.

## Последующее управление виджетом

У некоторых виджетов, содержащих данные, например таблицы или всплывающего уведомления, есть контроллер. `Into` сохраняет его в переменной, и вы можете вернуть что-либо, что его использует:

```go
// notices returns a place for toasts, and a function that shows one.
func notices() (fluidui.Element, func()) {
	var toasts *fluidui.Toaster
	element := fluidui.NewToaster(fluidui.ToasterOptions{}).Into(&toasts)
	return element, func() { toasts.Add(fluidui.ToastOptions{Title: "Saved"}) }
}
```

Поместите элемент в дерево и вызывайте функцию из обработчика, например `OnClick`, который выполняется в потоке пользовательского интерфейса. `Into` вызывает панику для виджета без контроллера.

## Самостоятельное рисование

Большинство компонентов создаётся из других виджетов. Если нужна фигура, которую ни один из них не рисует, `fluidui.NewCustom` принимает функцию, которая её отрисовывает:

```go
// meter is a bar filled to share, from 0 to 1.
func meter(share float64) fluidui.Element {
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 4, r.Theme.Muted)
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W * share, H: b.H}, 4, r.Theme.Primary)
	}).Height(fluidui.Px(8))
}
```

`b` — это пространство, выделенное элементу компоновкой, поэтому рисуйте от `b.X` до `b.Y`. У пользовательского элемента нет собственного размера, поэтому задайте его. Получайте цвета из `r.Theme`, чтобы элемент соответствовал светлой и тёмной темам. `Renderer` общедоступен, но [пока нестабилен](/experimental/fluidui/what-to-expect/), поэтому будьте готовы изменять код отрисовки.

## Расширенные точки расширения

Следующие три точки расширения общедоступны и предназначены для случаев, не охваченных выше. Те из них, которые выполняют отрисовку, используют `Renderer`, который может измениться.

**Пользовательский элемент.** `fluidui.NewCustomElement` принимает определённый вами тип с методами `Measure`, `Layout` и `Paint`, благодаря чему элемент может запрашивать собственный размер. Тип также может реализовать необязательные интерфейсы для приёма ввода с указателя и клавиатуры, обновления с течением времени и получения уведомления об удалении. Для каждого элемента создавайте отдельное значение этого типа. Элемент, получающий фокус, должен также описывать себя для программ экранного доступа через `CustomElementOptions`. См. `go doc github.com/wailsapp/wails/v3/pkg/fluidui CustomElement`.

**Встроенная поверхность.** `fluidui.NewEmbeddedSurface` размещает другой средство визуализации внутри компоновки FluidUI. Вы передаёте функции обратного вызова для отрисовки и приёма ввода с указателя, колеса мыши и клавиатуры, а также текстового ввода; FluidUI управляет расположением, обрезкой и фокусом. Функции обратного вызова выполняются в потоке пользовательского интерфейса.

**Системное веб-представление.** `fluidui.NewSystemWebView` размещает браузер операционной системы в компоновке и отображает либо `URL`, либо содержимое `HTML`, но не оба варианта одновременно. JavaScript отключён, пока вы его не включите, а страница не получает доступа ни к вашим сервисам, ни к файлам. Представление отрисовывается отдельно от остальных виджетов, поэтому эффекты стекла и фильтров к нему не применяются; при повороте, полупрозрачности или фильтрации оно скрывается. На телефонах оно пока не отображается.

Далее: [Окна](/experimental/fluidui/windows/).
