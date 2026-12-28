package constructor

import (
	"image/color"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const (
	consoleEmptyArt = "editor:console-empty"
	consoleRun      = "editor:console-run"

	consoleEmptyTitle = "Nothing is running yet"
	consoleEmptyNote  = "Run builds your app, opens it, and rebuilds it as you change things."
	consoleEmptyRest  = "Its output shows here, and the Timeline records what it does."

	consoleEmptyWidth  = 420.
	consoleEmptyHeight = 124.
	consoleEmptyButton = 34.
	consoleEmptyGap    = 16.
)

func (e *Editor) mountConsoleEmpty(host string) error {
	if err := e.add(&fluidui.Widget{ID: consoleEmptyArt, Parent: host, Kind: fluidui.CustomKind, Hidden: true, Bounds: fluidui.Rect{W: 4, H: 4}, Paint: e.paintConsoleEmpty}); err != nil {
		return err
	}
	return e.add(&fluidui.Widget{ID: consoleRun, Parent: host, Kind: fluidui.ButtonKind, Text: "Run app", Icon: "play", Variant: fluidui.Default, Hidden: true, Flex: absolute(0, 0, 4, 4), OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Click {
			e.startJob(e.OnRun)
		}
	}})
}

// isEmpty is a Test workspace with nothing to show yet. Its next step is the
// panel's whole content, where a person is already looking.
func (c *console) isEmpty() bool {
	e := c.e
	return e.stage == stageTest && c.headline == consoleIdle && c.job == nil &&
		len(c.lines) == 0 && c.banner.kind == noBanner
}

// layoutConsoleEmpty centres the empty state in the panel and says whether it shows.
func (e *Editor) layoutConsoleEmpty(b fluidui.Rect) bool {
	art, run := e.widgets[consoleEmptyArt], e.widgets[consoleRun]
	empty := e.console.isEmpty()
	art.Hidden, run.Hidden = !empty, !empty
	if empty {
		button := e.buttonWidth(run.Text) + 26
		total := consoleEmptyHeight + consoleEmptyGap + consoleEmptyButton
		width := min(consoleEmptyWidth, b.W-32)
		y := max(8, (b.H-total)/2)
		place(art, (b.W-width)/2, y, width, consoleEmptyHeight)
		place(run, (b.W-button)/2, y+consoleEmptyHeight+consoleEmptyGap, button, consoleEmptyButton)
	}
	return empty
}

func (e *Editor) paintConsoleEmpty(r *fluidui.Renderer, b fluidui.Rect) {
	centred := func(y float64, text string, size float64, weight int, ink color.NRGBA) {
		width, _ := r.Measure(text, size, weight)
		r.Text(fluidui.Rect{X: b.X + (b.W-width)/2, Y: y, W: width + 2, H: size + 8}, text, size, weight, ink, false)
	}
	disc := fluidui.Rect{X: b.X + (b.W-44)/2, Y: b.Y, W: 44, H: 44}
	r.Fill(disc, 22, r.Theme.Muted)
	_ = r.DrawIcon(disc.Inset(12), lucide.FlaskConical, fluidui.IconOptions{Color: r.Theme.MutedForeground, StrokeWidth: 1.75, AbsoluteStrokeWidth: true})
	centred(b.Y+56, consoleEmptyTitle, 15, 600, r.Theme.Foreground)
	centred(b.Y+84, consoleEmptyNote, 12, 400, r.Theme.MutedForeground)
	centred(b.Y+103, consoleEmptyRest, 12, 400, r.Theme.MutedForeground)
}
