---
title: "Пользовательская отрисовка"
description: "Пользовательский элемент отрисовывает себя сам: NewCustom принимает функцию, которая рисует с помощью Renderer в пространстве, выделенном компоновкой. Используйте его для фигур, которые не отрисовывает ни один компонент. У него нет собственного размера, поэтому задайте его явно, а цвета берите из Theme объекта Renderer, чтобы элемент соответствовал светлой и тёмной темам. Renderer является общедоступным API, но может измениться."
slug: "experimental/fluidui/reference/components/custom"
sourcePath: "experimental/fluidui/reference/components/custom.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/custom-dark.webp?theme=dark" alt="Три полосы с подписями: «Хранилище» — использовано 72 %, «Память» — использовано 35 % и «Батарея» — осталось 90 %. Каждая представляет собой скруглённую серую дорожку, заполненную акцентным цветом в указанной пропорции" width="459" height="229">
<img src="/assets/fluidui/reference/custom-light.webp?theme=light" alt="Три полосы с подписями: «Хранилище» — использовано 72 %, «Память» — использовано 35 % и «Батарея» — осталось 90 %. Каждая представляет собой скруглённую серую дорожку, заполненную акцентным цветом в указанной пропорции" width="459" height="229">
</figure>

## Пример

Этот код отрисовал изображение выше. Он возвращает `Element`, который можно поместить в любое место, где дерево окна принимает такой объект.

```go
func customExample() fluidui.Element {
	// meter is a bar filled to share, from 0 to 1, painted by hand.
	meter := func(share float64) fluidui.Element {
		return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
			r.Fill(b, 4, r.Theme.Muted)
			r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W * share, H: b.H}, 4, r.Theme.Primary)
		}).Height(fluidui.Px(8))
	}
	row := func(label string, share float64) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6},
			fluidui.NewText(label, fluidui.TextProps{}), meter(share))
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(320)},
		row("Storage, 72% used", .72), row("Memory, 35% used", .35), row("Battery, 90% left", .9))
}
```

## API

### NewCustom

```go
func NewCustom(paint func(*Renderer, Rect)) Element
```

NewCustom сохраняет пользовательскую функцию обратного вызова для отрисовки в рамках стандартной системы компоновки, обрезки и прозрачности. Методы Renderer используют выбранный бэкенд рендеринга.

### Renderer

```go
type Renderer struct {
	Theme Theme
	Font  string
	// contains filtered or unexported fields
}
```

### Rect

```go
type Rect struct{ X, Y, W, H float64 }
```

Чтобы ознакомиться с этим API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCustom`, указав любое из приведённых выше имён.
