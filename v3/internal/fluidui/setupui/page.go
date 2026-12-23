package setupui

import (
	"math"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// centred is a page whose content sits in the middle: the web's
// "flex-1 flex flex-col items-center justify-center".
func centred(id string, children ...fluidui.Element) fluidui.Element {
	return fluidui.FlexColumn(children...).ID(id).Align(fluidui.AlignCenter).Justify(fluidui.JustifyCenter).Fill().Padding(0, 32)
}

// pageTemplate is App.tsx's PageTemplate: a heading and its line at the top, a
// scrolling body, and the page's buttons at the bottom.
func (a *App) pageTemplate(id, heading string, sub fluidui.Element, body fluidui.Element, footer fluidui.Element) fluidui.Element {
	header := fluidui.FlexColumn(
		title(id+"-title", heading).Fluid(),
		gap(id+"-title-gap", 6),
		sub.Fluid(),
	).ID(id+"-header").Align(fluidui.AlignCenter).Padding(40, 40, 0, 40).NoShrink()
	children := []fluidui.Element{
		header,
		gap(id+"-header-gap", 24),
		fluidui.ScrollArea(fluidui.FlexColumn(body).ID(id+"-body").Padding(0, 40).Fluid()).ID(id + "-scroll").Grow(1).Fluid(),
	}
	if footer.Widget != nil {
		children = append(children, fluidui.FlexColumn(footer).ID(id+"-footer").Padding(16, 0, 24, 0).Align(fluidui.AlignCenter).NoShrink())
	}
	return fluidui.FlexColumn(children...).ID(id).Fill()
}

// backButton is a page's Back, shown when there is somewhere to go back to.
func (a *App) backButton(id string) fluidui.Element {
	return button(id, "Back", styleBack).BindVisible(a.backVisible()).Do(a.do(a.back))
}

// backVisible is whether Back shows: canGoBack, which changes as the step does.
func (a *App) backVisible() fluidui.Ref[bool] {
	return fluidui.Computed(a.step, func(string) bool { return a.canGoBack() })
}

// spinner is the web wizard's loading ring: grey with a red quarter, turning
// once a second.
func spinner(id string, size, width float64) fluidui.Element {
	var turn float64
	return custom(id, size, size, func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Border(b.Inset(width/2), b.W/2, width, pick(r, gray300, gray600))
		cx, cy, radius := b.X+b.W/2, b.Y+b.H/2, (b.W-width)/2
		points := make([][2]float64, 0, 25)
		for i := 0; i <= 24; i++ {
			angle := turn*2*math.Pi - math.Pi/2 - math.Pi/4 + float64(i)/24*math.Pi/2
			points = append(points, [2]float64{cx + radius*math.Cos(angle), cy + radius*math.Sin(angle)})
		}
		r.Stroke(points, width, red500)
	}).OnFrame(func(seconds float64) bool {
		turn = math.Mod(seconds, 1)
		return true
	})
}

// slots is a fixed number of rows for a list that changes: each row binds to its
// item by index, and hides when the list is shorter. Unlike fluidui.List, rows keep
// their own heights, as the web's mapped elements do.
func slots[T any](id string, list fluidui.Ref[[]T], count int, row func(id string, item fluidui.Ref[T], present fluidui.Ref[bool]) fluidui.Element) []fluidui.Element {
	rows := make([]fluidui.Element, 0, count)
	for i := range count {
		index := i
		item := fluidui.Computed(list, func(items []T) T {
			var zero T
			if index < len(items) {
				return items[index]
			}
			return zero
		})
		present := fluidui.Computed(list, func(items []T) bool { return index < len(items) })
		rowID := id + "-" + strconv.Itoa(index)
		rows = append(rows, row(rowID, item, present).BindVisible(present))
	}
	return rows
}

// text binds an element's text to a value derived from a property.
func text[T any](id string, source fluidui.Ref[T], f func(T) string) fluidui.Element {
	return fluidui.Text("").ID(id).BindText(fluidui.Computed(source, f))
}
