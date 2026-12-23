---
title: "Карусель"
description: "Карусель — это ряд слайдов, который прокручивается вбок перетаскиванием, клавишами со стрелками или кнопками. Карусель может прокручиваться циклически, располагаться вертикально или показывать несколько слайдов одновременно."
slug: "experimental/fluidui/reference/components/carousel"
sourcePath: "experimental/fluidui/reference/components/carousel.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/carousel-dark.webp?theme=dark" alt="Карточка с заголовком «Горы», фотография 1 из 4, в карусели; по бокам от неё расположены круглые кнопки со стрелками для перехода назад и вперёд" width="830" height="280">
<img src="/assets/fluidui/reference/carousel-light.webp?theme=light" alt="Карточка с заголовком «Горы», фотография 1 из 4, в карусели; по бокам от неё расположены круглые кнопки со стрелками для перехода назад и вперёд" width="830" height="280">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, где принимается такое значение.

```go
func carouselExample() fluidui.Element {
	var slides []fluidui.Element
	for i, title := range []string{"Mountains", "Lakes", "Forests", "Deserts"} {
		slides = append(slides, fluidui.NewCard(fluidui.CardProps{Title: title, Description: fmt.Sprintf("Photo %d of 4", i+1)},
			fluidui.NewText("Drag, use the arrow keys or press a button.", fluidui.TextProps{}).ID(fmt.Sprintf("caption-%d", i))).ID(fmt.Sprintf("slide-%d", i)))
	}
	// The buttons sit 16px outside the slides, so leave room for them.
	return fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.Edges{Left: 48, Right: 48}},
		fluidui.NewCarousel(fluidui.CarouselProps{Options: fluidui.CarouselOptions{Loop: true}}, slides...).
			WithFlex(fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(160)}))
}
```

## API

### NewCarousel

```go
func NewCarousel(props CarouselProps, slides ...Element) Element
```

### CarouselProps

```go
type CarouselProps struct {
	Options  CarouselOptions
	OnChange func(CarouselState)
}
```

### CarouselOptions

```go
type CarouselOptions struct {
	Vertical, Loop, HideControls bool
	ReducedMotion                bool
	Gap                          float64
	Index                        int
	Align                        CarouselAlign
}
```

CarouselOptions настраивает непосредственные дочерние элементы карусели как сохраняемые слайды. Bounds описывает обрезанную область просмотра слайдов. Стандартные кнопки навигации размером 32 px расположены на 16 px за её пределами; предусмотрите в окружающей компоновке по 48 px с каждой стороны. По умолчанию Gap равен 16 логическим пикселям. FlexStyle.Basis слайда задаёт размер его позиции, включая промежуток; auto заполняет область просмотра. Percent(50) вмещает два слайда. Index — позиция привязки с нумерацией от нуля; на ограниченных краях она может объединять несколько слайдов. При перемещении слайдов вследствие навигации или изменения размера состояние их виджетов сохраняется. При перетаскивании мышью используется пружинная анимация с остановкой, зависящей от скорости. Кнопки навигации, клавиши и ScrollCarouselTo выполняют переход с анимацией, если ReducedMotion не задан локально или в UI. При включённом режиме уменьшения движения карусель следует за перемещениями указателя и останавливается немедленно. Автовоспроизведение отсутствует.

### CarouselState

```go
type CarouselState struct {
	Index, Count         int
	CanPrevious, CanNext bool
}
```

CarouselState описывает текущий индекс привязки, количество позиций привязки и доступность навигации. Если одновременно помещается несколько слайдов, Count может быть меньше числа слайдов. После смены выбранного слайда события Change карусели содержат это значение.

### CarouselAlign

```go
type CarouselAlign uint8
```

CarouselAlign управляет положением слайда в точке привязки. На обоих краях карусели без циклической прокрутки содержимое остаётся в её пределах, поэтому у края не возникает пустого отступа.

```go
const (
	CarouselCenter CarouselAlign = iota
	CarouselStart
	CarouselEnd
)
```

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCarousel`, указав любое из приведённых выше имён.
