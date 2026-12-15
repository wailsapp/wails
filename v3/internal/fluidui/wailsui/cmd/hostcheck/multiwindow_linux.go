//go:build linux && cgo && !gtk3 && !android && !server && !gpuview

package main

import (
	"fmt"
	"image/color"
	"log"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/wailsui"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// This native check opens a second window after rendering starts, then closes
// the first. The survivor must keep updating/drawing with both its own texture
// and a texture created by the first session before the final orderly shutdown.
func runMultiwindow(app *application.App, svc *service) {
	var windows [2]*wailsui.Window
	var games [2]*multiwindowGame
	var firstClosed atomic.Bool
	var closed [2]atomic.Bool
	var shared *gpu.Image
	firstReady := make(chan struct{})
	create := func(index int) {
		limit := 40
		if index == 1 {
			limit = 90
		}
		window, err := wailsui.NewWindow(app, wailsui.Options{
			Window:     application.WebviewWindowOptions{Title: fmt.Sprintf("GPU window %d", index+1), Width: 400 + index*80, Height: 260 + index*40, InitialPosition: application.WindowXY, X: 80 + index*450, Y: 100},
			FrameLimit: limit,
			OnError:    func(err error) { log.Printf("multiwindow: %v", err); go app.Quit() },
			NewSession: func(wailsui.Metrics) (wailsui.Session, error) {
				if shared == nil {
					shared = gpu.NewImage(32, 32)
					shared.Fill(color.RGBA{R: 220, G: 140, B: 70, A: 255})
				}
				game := &multiwindowGame{index: index, shared: shared, own: gpu.NewImage(16, 16), firstClosed: &firstClosed}
				if index == 0 {
					game.onReady = func() { close(firstReady) }
				}
				game.own.Fill(color.RGBA{R: uint8(40 + index*90), G: 170, B: 220, A: 255})
				games[index] = game
				return wailsui.Session{Game: game, Close: func() {
					game.own.Deallocate()
					closed[index].Store(true)
					if index == 0 {
						firstClosed.Store(true)
					} else {
						shared.Deallocate()
					}
				}}, nil
			},
		})
		if err != nil {
			log.Fatal(err)
		}
		windows[index] = window
	}
	create(0)
	go func() {
		// InvokeSync is unavailable before App.Run initializes its native host.
		// A signal from the first game's fourth update proves both host and
		// renderer are live, without polling fields owned by the GTK thread.
		select {
		case <-firstReady:
		case <-windows[0].Done():
			return
		}
		application.InvokeSync(func() { create(1) })
		<-windows[1].Done()
		app.Quit()
	}()
	svc.verify = func() error {
		for i, window := range windows {
			if window == nil || !closed[i].Load() {
				return fmt.Errorf("window %d lifecycle incomplete", i)
			}
			if err := window.Err(); err != nil {
				return err
			}
			if games[i] == nil || games[i].draws < 4 {
				return fmt.Errorf("window %d did not render", i)
			}
		}
		if games[1].afterFirstClose < 4 {
			return fmt.Errorf("survivor stopped after first window closed")
		}
		fmt.Printf("MULTIWINDOW frames=%d,%d survivor_frames=%d shared_texture=true\n", games[0].draws, games[1].draws, games[1].afterFirstClose)
		return nil
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

type multiwindowGame struct {
	index, ticks, draws, afterFirstClose int
	shared, own                          *gpu.Image
	firstClosed                          *atomic.Bool
	onReady                              func()
}

func (g *multiwindowGame) Update() error {
	g.ticks++
	if g.ticks == 4 && g.onReady != nil {
		g.onReady()
		g.onReady = nil
	}
	if g.firstClosed.Load() {
		g.afterFirstClose++
		if got := color.RGBAModel.Convert(g.shared.At(0, 0)).(color.RGBA); got != (color.RGBA{R: 220, G: 140, B: 70, A: 255}) {
			return fmt.Errorf("shared texture damaged after first close: %v", got)
		}
	}
	return nil
}
func (g *multiwindowGame) Layout(w, h int) (int, int) { return w, h }
func (g *multiwindowGame) Draw(screen *gpu.Image) {
	g.draws++
	screen.Fill(color.RGBA{R: uint8(25 + g.index*20), G: 35, B: 55, A: 255})
	var options gpu.DrawImageOptions
	options.GeoM.Translate(20, 20)
	screen.DrawImage(g.shared, &options)
	options.GeoM.Translate(60, 0)
	screen.DrawImage(g.own, &options)
}
