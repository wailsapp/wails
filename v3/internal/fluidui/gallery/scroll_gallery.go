package gallery

import (
	"fmt"
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The returned update runs with the gallery paint on the application's goroutine.
// A real application would drain its data result channel from its update loop.
func addGalleryScrollRefresh(app *UI) func() {
	list := byID(app, "list")
	list.ScrollArea = &ScrollAreaOptions{PullToRefresh: true}
	byID(app, "scrolling").Flex.Height = Px(360)
	byID(app, "scrolling-title").Text = "Smooth scrolling and refresh"
	label := "Pull down to refresh"
	deadline := 0.
	completed := 0
	list.OnEvent = func(e Event) {
		switch e.Type {
		case Pull:
			p := e.Value.(PullState)
			switch {
			case p.Refreshing:
				label = "Refreshing…"
			case p.Armed:
				label = "Release to refresh"
			case p.Distance > 0:
				label = "Pull down to refresh"
			case completed > 0:
				label = fmt.Sprintf("Updated · refresh %d", completed)
			default:
				label = "Pull down to refresh"
			}
		case Refresh:
			deadline = app.AnimationTime + 1
		}
	}
	galleryAdd(app, &Widget{ID: "refresh-state", Parent: "scrolling", Kind: CustomKind, Flex: &FlexStyle{Height: Px(24), NoShrink: true}, Paint: func(r *Renderer, b Rect) {
		state, _ := app.ScrollState(list.ID)
		p := state.Pull
		r.Text(Rect{b.X, b.Y, b.W - 32, b.H}, label, 12, 400, r.Theme.MutedForeground, false)
		if p.Refreshing {
			phase := 0.
			if !app.ReducedMotion {
				phase = app.AnimationTime
			}
			r.Spinner(Rect{b.X + b.W - 20, b.Y + 4, 16, 16}, phase)
		}
	}})
	return func() {
		if deadline != 0 && app.AnimationTime >= deadline {
			deadline = 0
			completed++
			byID(app, "action-1").Text = fmt.Sprintf("Refreshed item %02d", completed)
			_ = app.FinishRefresh(list.ID)
		}
	}
}
