//go:build darwin && !ios

package main

import (
	"fmt"
	"image/color"
	"log"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/wailsui"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type sharedGame struct {
	texture            **gpu.Image
	ticks              int
	surviving, checked bool
	update             func(int)
}

func (g *sharedGame) Layout(w, h int) (int, int) { return w, h }
func (g *sharedGame) Update() error {
	g.ticks++
	if g.update != nil {
		g.update(g.ticks)
	}
	return nil
}
func (g *sharedGame) Draw(screen *gpu.Image) {
	if *g.texture == nil {
		*g.texture = gpu.NewImage(24, 24)
		(*g.texture).Fill(color.RGBA{51, 102, 153, 255})
	}
	screen.Fill(color.RGBA{35, 40, 49, 255})
	op := &gpu.DrawImageOptions{}
	op.GeoM.Scale(4, 4)
	op.GeoM.Translate(28, 28)
	screen.DrawImage(*g.texture, op)
	if g.surviving && g.ticks > 80 && !g.checked {
		pix := make([]byte, 24*24*4)
		(*g.texture).ReadPixels(pix)
		if pix[0] != 51 || pix[1] != 102 || pix[2] != 153 || pix[3] != 255 {
			log.Fatalf("shared texture corrupted: %v", pix[:4])
		}
		g.checked = true
		fmt.Println("SHARED_TEXTURE_PASS survivor_read=true")
	}
}
func runMultiwindow(capture string) {
	var texture *gpu.Image
	var first, second *wailsui.Window
	var survivor *sharedGame
	var firstClosed, secondClosed atomic.Bool
	svc := &service{mode: "multiwindow"}
	app := application.New(application.Options{Name: "FluidUI multiwindow host check", Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true}, Services: []application.Service{application.NewService(svc)}})
	report := func(err error) { log.Fatalf("host failed: %v", err) }
	var err error
	first, err = wailsui.NewWindow(app, wailsui.Options{Window: application.WebviewWindowOptions{Title: "FluidUI Metal first window", Width: 500, Height: 300}, FrameLimit: 100, ScreenshotPath: capture, OnError: report, NewSession: func(wailsui.Metrics) (wailsui.Session, error) {
		game := &sharedGame{texture: &texture}
		game.update = func(tick int) {
			if tick == 20 {
				first.Native.SetSize(640, 400)
			}
			if tick == 30 {
				application.InvokeAsync(func() {
					second, err = wailsui.NewWindow(app, wailsui.Options{Window: application.WebviewWindowOptions{Title: "FluidUI Metal surviving window", Width: 420, Height: 260}, FrameLimit: 130, OnError: report, NewSession: func(wailsui.Metrics) (wailsui.Session, error) {
						survivor = &sharedGame{texture: &texture, surviving: true}
						return wailsui.Session{Game: survivor, Close: func() { secondClosed.Store(true) }}, nil
					}})
					if err != nil {
						log.Fatal(err)
					}
				})
			}
		}
		return wailsui.Session{Game: game, Close: func() { firstClosed.Store(true) }}, nil
	}})
	if err != nil {
		log.Fatal(err)
	}
	svc.verify = func() error {
		if !firstClosed.Load() || !secondClosed.Load() || survivor == nil || !survivor.checked || first.Err() != nil || second.Err() != nil {
			return fmt.Errorf("multiwindow verification: firstClosed=%t secondClosed=%t survivor=%+v firstErr=%v secondErr=%v", firstClosed.Load(), secondClosed.Load(), survivor, first.Err(), second.Err())
		}
		return verifyCapture(capture)
	}
	go func() { time.Sleep(20 * time.Second); log.Fatal("multiwindow hostcheck timeout") }()
	if err = app.Run(); err != nil {
		log.Fatal(err)
	}
}
