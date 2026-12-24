//go:build (windows && !server) || darwin || (linux && (cgo || purego || fluidui) && !gtk3 && !android && !server) || (android && cgo)

package wailsui

import (
	"math"
	"reflect"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type hostedBrowser struct {
	view  *application.EmbeddedWebView
	frame fluidui.SystemWebViewFrame
}
type webviewGame struct {
	gpu.Game
	parent        *application.WebviewWindow
	provider      fluidui.SystemWebViewProvider
	browsers      map[uint64]*hostedBrowser
	failed        map[uint64]fluidui.SystemWebViewFrame
	pending       []fluidui.SystemWebViewFrame
	cancelPublish func()
	closed        bool
	publishError  error
}

func attachWebViews(game gpu.Game, provider fluidui.SystemWebViewProvider, parent *application.WebviewWindow) (gpu.Game, func()) {
	if provider == nil {
		return game, func() {}
	}
	g := &webviewGame{Game: game, parent: parent, provider: provider, browsers: make(map[uint64]*hostedBrowser), failed: make(map[uint64]fluidui.SystemWebViewFrame)}
	return g, func() {
		g.closed = true
		if g.cancelPublish != nil {
			g.cancelPublish()
			g.cancelPublish = nil
		}
		for _, v := range g.browsers {
			v.view.Close()
		}
		clear(g.browsers)
	}
}
func (g *webviewGame) Update() error {
	if g.publishError != nil {
		return g.publishError
	}
	if err := g.Game.Update(); err != nil {
		return err
	}
	frames := g.provider.SystemWebViews()
	if len(frames) == 0 && len(g.browsers) == 0 && len(g.failed) == 0 && g.cancelPublish == nil {
		return nil
	}
	g.pending = frames
	if g.cancelPublish != nil {
		return nil
	}
	g.cancelPublish = deferWebViewPublish(func() {
		g.cancelPublish = nil
		if !g.closed {
			g.publishError = g.publish(g.pending)
			g.pending = nil
		}
	})
	return g.publishError
}
func (g *webviewGame) publish(frames []fluidui.SystemWebViewFrame) error {
	live := make(map[uint64]bool, len(frames))
	for _, frame := range frames {
		if g.closed {
			return nil
		}
		live[frame.Instance] = true
		if failed, ok := g.failed[frame.Instance]; ok && failed.Props.URL == frame.Props.URL && failed.Props.HTML == frame.Props.HTML {
			continue
		}
		delete(g.failed, frame.Instance)
		if err := g.publishFrame(frame); err != nil {
			if frame.Props.OnError == nil {
				return err
			}
			if v := g.browsers[frame.Instance]; v != nil {
				v.view.Close()
				delete(g.browsers, frame.Instance)
			}
			g.failed[frame.Instance] = frame
			frame.Props.OnError(err)
		}
	}
	for id, v := range g.browsers {
		if !live[id] {
			v.view.Close()
			delete(g.browsers, id)
		}
	}
	for id := range g.failed {
		if !live[id] {
			delete(g.failed, id)
		}
	}
	return nil
}
func (g *webviewGame) publishFrame(frame fluidui.SystemWebViewFrame) error {
	existing := g.browsers[frame.Instance]
	if existing == nil {
		if len(frame.VisibleRegions) == 0 {
			return nil
		}
		props := frame.Props
		view, err := application.NewEmbeddedWebView(g.parent, application.EmbeddedWebViewOptions{URL: props.URL, HTML: props.HTML, JavaScript: props.JavaScript, AllowedOrigins: props.AllowedOrigins, OnLoad: func(err error) {
			if err != nil && props.OnError != nil {
				props.OnError(err)
			}
		}})
		if err != nil {
			return err
		}
		existing = &hostedBrowser{view: view}
		g.browsers[frame.Instance] = existing
	} else if frame.Props.URL != existing.frame.Props.URL || frame.Props.HTML != existing.frame.Props.HTML {
		var err error
		if frame.Props.URL != "" {
			err = existing.view.Navigate(frame.Props.URL)
		} else {
			err = existing.view.SetHTML(frame.Props.HTML)
		}
		if err != nil {
			return err
		}
	}
	if frame.Bounds != existing.frame.Bounds || frame.Props.Radius != existing.frame.Props.Radius || !reflect.DeepEqual(frame.VisibleRegions, existing.frame.VisibleRegions) {
		bounds := webviewRect(frame.Bounds)
		clips := make([]application.Rect, len(frame.VisibleRegions))
		for i, r := range frame.VisibleRegions {
			clips[i] = webviewRect(r)
			clips[i].X -= bounds.X
			clips[i].Y -= bounds.Y
		}
		if err := existing.view.SetLayout(bounds, clips, frame.Props.Radius); err != nil {
			return err
		}
	}
	if frame.Focused && !existing.frame.Focused {
		if err := existing.view.Focus(); err != nil {
			return err
		}
	}
	existing.frame = frame
	return nil
}

func webviewRect(r fluidui.Rect) application.Rect {
	x, y := int(math.Ceil(r.X)), int(math.Ceil(r.Y))
	return application.Rect{X: x, Y: y, Width: max(0, int(math.Floor(r.X+r.W))-x), Height: max(0, int(math.Floor(r.Y+r.H))-y)}
}
func (g *webviewGame) DrawFinalScreen(screen gpu.FinalScreen, offscreen *gpu.Image, m gpu.GeoM) {
	if painter, ok := g.Game.(gpu.FinalScreenDrawer); ok {
		painter.DrawFinalScreen(screen, offscreen, m)
		return
	}
	gpu.DefaultDrawFinalScreen(screen, offscreen, m)
}
func (g *webviewGame) LayoutF(w, h float64) (float64, float64) {
	if layout, ok := g.Game.(gpu.LayoutFer); ok {
		return layout.LayoutF(w, h)
	}
	width, height := g.Game.Layout(int(w), int(h))
	return float64(width), float64(height)
}

// PaintDue preserves what the renderer knows of its next frame.
func (g *webviewGame) PaintDue() bool { return gpu.PaintDue(g.Game) }

// DrawDirectlyToScreen preserves the renderer's physical-pixel presentation path.
func (g *webviewGame) DrawDirectlyToScreen() bool {
	if direct, ok := g.Game.(interface{ DrawDirectlyToScreen() bool }); ok {
		return direct.DrawDirectlyToScreen()
	}
	return false
}
