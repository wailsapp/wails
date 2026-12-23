//go:build windows || (linux && cgo && !gtk3 && resizecheck)

// Command resizecheck measures what a person sees while they drag a window's edge, from
// outside the window. One process shows marks at known distances from the window's
// left and right edges, and a second one, -probe, drags the right edge with the system's
// own input and reads the marks back off the screen frame by frame.
//
// The left marks must not move. If they move by amounts in the ratio of their distances
// the window is showing an older frame stretched to its new size, and if equally it is
// showing one shifted. The right mark's distance from the drawn edge must not change.
// A row of the screen is what is read, so this says what the compositor showed, and the
// input it posts is real: run it on a machine nobody is using.
package main

import (
	"flag"
	"fmt"
	"image/color"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const (
	nearMark  = 200 // from the left edge
	farMark   = 600 // from the left edge
	rightMark = 100 // from the right edge
	markWidth = 8
	edgeMark  = 4 // along the right edge itself
)

// title is the window a probe drags. Another program's has no marks to read, and says how
// its size kept up.
var title = "resizecheck"

var (
	red     = color.RGBA{R: 230, G: 30, B: 30, A: 255}
	green   = color.RGBA{R: 30, G: 200, B: 30, A: 255}
	blue    = color.RGBA{R: 30, G: 30, B: 230, A: 255}
	magenta = color.RGBA{R: 230, G: 30, B: 230, A: 255}
)

// show opens the window with the marks, and writes each frame's time and width to log.
func show(draw time.Duration, frames string) error {
	app := application.New(application.Options{Name: title})
	model := fluidui.NewUI()
	paint := fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 0, color.RGBA{R: 255, G: 255, B: 255, A: 255})
		r.Fill(fluidui.Rect{X: b.X + nearMark - markWidth/2, Y: b.Y, W: markWidth, H: b.H}, 0, red)
		r.Fill(fluidui.Rect{X: b.X + farMark - markWidth/2, Y: b.Y, W: markWidth, H: b.H}, 0, green)
		r.Fill(fluidui.Rect{X: b.X + b.W - rightMark - markWidth/2, Y: b.Y, W: markWidth, H: b.H}, 0, blue)
		r.Fill(fluidui.Rect{X: b.X + b.W - edgeMark, Y: b.Y, W: edgeMark, H: b.H}, 0, magenta)
		time.Sleep(draw) // a window with more in it
	}).ID("marks").WithFlex(fluidui.FlexStyle{Grow: 1, Width: fluidui.Percent(100), Height: fluidui.Percent(100)})
	if err := model.AddTree(fluidui.NewFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)}, paint).ID("root")); err != nil {
		return err
	}
	var count atomic.Int64
	var output *os.File
	if frames != "" {
		var err error
		if output, err = os.Create(frames); err != nil {
			return err
		}
		defer output.Close()
	}
	_, err := window.NewWindow(app, window.WindowOptions{
		Window: application.WebviewWindowOptions{Title: title, Width: 900, Height: 500, X: 40, Y: 60, InitialPosition: application.WindowXY},
		NewView: func() (*window.View, error) {
			view := &window.View{UI: model}
			view.Host(uihost.Key{}).FrameObserver = func(m stage.FrameMetrics) {
				count.Add(1)
				if output != nil {
					fmt.Fprintln(output, time.Now().UnixMilli(), m.Width, m.Height, m.Repainted)
				}
			}
			return view, nil
		},
		OnError: func(err error) { log.Fatal(err) },
	})
	if err != nil {
		return err
	}
	return app.Run()
}

func main() {
	draw := flag.Duration("draw", 0, "extra time to spend on each frame, as a heavier window would")
	frames := flag.String("frames", "", "write the time and width of each frame here")
	probing := flag.String("probe", "", "drag a running resizecheck's edge, and write what was on screen to this CSV")
	speeds := flag.String("speeds", "150,600,2400,4800", "drag speeds, in pixels a second")
	sweeps := flag.Int("sweeps", 3, "times out and back at each speed")
	low := flag.Int("from", 760, "the narrowest the window is dragged to")
	high := flag.Int("to", 1100, "the widest the window is dragged to")
	analyzing := flag.String("analyze", "", "report on a CSV a probe wrote")
	flag.StringVar(&title, "title", title, "the title of the window to drag")
	flag.Parse()
	switch {
	case *analyzing != "":
		if err := analyze(*analyzing); err != nil {
			log.Fatal(err)
		}
	case *probing != "":
		var rates []float64
		for _, text := range strings.Split(*speeds, ",") {
			rate, err := strconv.ParseFloat(text, 64)
			if err != nil {
				log.Fatal(err)
			}
			rates = append(rates, rate)
		}
		path, err := filepath.Abs(*probing)
		if err != nil {
			log.Fatal(err)
		}
		if err := probe(path, rates, *sweeps, *low, *high); err != nil {
			log.Fatal(err)
		}
		if err := analyze(path); err != nil {
			log.Fatal(err)
		}
	default:
		if err := show(*draw, *frames); err != nil {
			log.Fatal(err)
		}
	}
}
