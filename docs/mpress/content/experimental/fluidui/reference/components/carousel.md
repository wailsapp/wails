---
title: "Carousel"
description: "A carousel is a row of slides that scrolls sideways by dragging, with the arrow keys or with its buttons. It can loop, run vertically, or show several slides at a time."
slug: "experimental/fluidui/reference/components/carousel"
sourcePath: "experimental/fluidui/reference/components/carousel.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/carousel-dark.webp?theme=dark" alt="A card titled Mountains, Photo 1 of 4, in a carousel, with a round previous and a round next arrow button on either side of it" width="830" height="280">
<img src="/assets/fluidui/reference/carousel-light.webp?theme=light" alt="A card titled Mountains, Photo 1 of 4, in a carousel, with a round previous and a round next arrow button on either side of it" width="830" height="280">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func carouselExample() fluidui.Element {
	var slides []fluidui.Element
	for i, title := range []string{"Mountains", "Lakes", "Forests", "Deserts"} {
		slides = append(slides, fluidui.NewCard(fmt.Sprintf("slide-%d", i), fluidui.CardProps{Title: title, Description: fmt.Sprintf("Photo %d of 4", i+1)},
			fluidui.NewText(fmt.Sprintf("caption-%d", i), "Drag, use the arrow keys or press a button.", fluidui.TextProps{})))
	}
	// The buttons sit 16px outside the slides, so leave room for them.
	return fluidui.NewFlex("carousel-example", fluidui.FlexStyle{Padding: fluidui.Edges{Left: 48, Right: 48}},
		fluidui.NewCarousel("photos", fluidui.CarouselProps{Options: fluidui.CarouselOptions{Loop: true}}, slides...).
			WithFlex(fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(160)}))
}
```

## API

### NewCarousel

```go
func NewCarousel(id string, props CarouselProps, slides ...Element) Element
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

CarouselOptions configures a carousel's direct children as retained slides. Bounds describes the clipped slide viewport. The standard 32px navigation buttons sit 16px outside it; reserve 48px on either side in surrounding layout. Gap defaults to 16 logical pixels. A slide's FlexStyle.Basis controls its slot size including the gap; auto fills the viewport. Percent(50) fits two slides. Index is a zero-based snap position; contained ends may combine several slides. Slides retain their widget state when navigation or resizing moves them. Mouse drags use a spring with velocity-based settling. Navigation buttons, keys and ScrollCarouselTo animate unless ReducedMotion is set locally or on UI. Reduced motion tracks pointer moves and settles immediately. Autoplay is absent.

### CarouselState

```go
type CarouselState struct {
	Index, Count         int
	CanPrevious, CanNext bool
}
```

CarouselState describes the current snap index, snap count and navigation availability. Count may be less than the number of slides when several fit. Carousel Change events carry this value after the selected slide changes.

### CarouselAlign

```go
type CarouselAlign uint8
```

CarouselAlign controls a slide's position at its snap point. At either end, non-looping carousels contain the content so there is no empty end gutter.

```go
const (
	CarouselCenter CarouselAlign = iota
	CarouselStart
	CarouselEnd
)
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCarousel`, with any name above.
