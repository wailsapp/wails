// Command announcementcheck exercises independent live-announcement producers
// through the actual native host. The visible buttons advance a synthetic stream.
package main

import (
	"flag"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"log"
	"math"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/internal/fluidui/wailsui"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type stream struct {
	id      uint64
	notices []fluidui.AccessibilityAnnouncement
}

func (s *stream) AccessibilityAnnouncementSourceID() uint64 { return s.id }
func (s *stream) AccessibilityAnnouncements(after uint64) []fluidui.AccessibilityAnnouncement {
	var result []fluidui.AccessibilityAnnouncement
	for _, n := range s.notices {
		if n.Sequence > after {
			result = append(result, n)
		}
	}
	return result
}

type provider struct {
	*fluidui.UI
	source *stream
}

func (p *provider) AccessibilityAnnouncementSourceID() uint64 { return p.source.id }
func (p *provider) AccessibilityAnnouncements(after uint64) []fluidui.AccessibilityAnnouncement {
	return p.source.AccessibilityAnnouncements(after)
}

func main() {
	lifetime := flag.Duration("timeout", 3*time.Minute, "bounded native audit lifetime")
	flag.Parse()
	if *lifetime <= 0 {
		log.Fatal("positive lifetime required")
	}
	app := application.New(application.Options{Name: "FluidUI announcement sources", Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true}})
	_, err := wailsui.NewWindow(app, wailsui.Options{Window: application.WebviewWindowOptions{Title: "FluidUI announcement sources", Width: 560, Height: 340}, NewSession: newSession, OnError: func(err error) { log.Print(err); app.Quit() }})
	if err != nil {
		log.Fatal(err)
	}
	time.AfterFunc(*lifetime, app.Quit)
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
func newSession(m wailsui.Metrics) (wailsui.Session, error) {
	model := fluidui.NewUI()
	model.SetSkin(borealis.Skin())
	first, next := &stream{id: 101}, &stream{id: 202}
	p := &provider{UI: model, source: first}
	choose := func(s *stream, sequence uint64, text string) {
		p.source = s
		s.notices = append(s.notices, fluidui.AccessibilityAnnouncement{Sequence: sequence, Text: text, Assertive: true})
		log.Printf("producer=%d sequence=%d message=%q", s.id, sequence, text)
	}
	if err := model.AddTree(fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Padding: fluidui.AllEdges(24), Gap: 16},
		fluidui.NewText("Independent announcement sources", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}).ID("title"),
		fluidui.NewButton("First source", fluidui.ButtonProps{OnClick: func() { choose(first, 9, "First source ready") }}).ID("first"),
		fluidui.NewButton("Second source", fluidui.ButtonProps{OnClick: func() { choose(next, 1, "Second source ready") }}).ID("second"),
		fluidui.NewButton("Return to first", fluidui.ButtonProps{OnClick: func() { choose(first, 10, "First source returned") }}).ID("return"),
	).ID("root")); err != nil {
		return wailsui.Session{}, err
	}
	var backend *gpudraw.Backend
	create := func(w, h int, scale float64) (*fluidui.Renderer, error) {
		pw, ph := int(math.Ceil(float64(w)*scale)), int(math.Ceil(float64(h)*scale))
		b, err := gpudraw.New(pw, ph, scale, "")
		if err != nil {
			return nil, err
		}
		renderer, err := fluidui.NewGPURenderer(uihost.Key{}, pw, ph, scale, borealis.Light(), b)
		if err != nil {
			b.Close()
			return nil, err
		}
		model.MeasureWidget = renderer.MeasureWidget
		backend = b
		return renderer, nil
	}
	renderer, err := create(m.Width, m.Height, m.Scale)
	if err != nil {
		return wailsui.Session{}, err
	}
	game := &stage.Stage{UI: model, Renderer: renderer, Width: m.Width, Height: m.Height, ResizeRendererWithScale: create, PaintOnDemand: true}
	game.GPUFrame = func() *gpu.Image { return backend.Image() }
	return wailsui.Session{Game: game, Accessibility: p, Close: game.Close}, nil
}
