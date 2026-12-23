//go:build (windows && !server) || (darwin && !ios)

package main

import (
	"context"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/wailsui"
	"github.com/wailsapp/wails/v3/pkg/application"
	"image/color"
	"log"
	"time"
)

type game struct {
	tick   int
	update func(int)
}

func (g *game) Update() error {
	g.tick++
	if g.update != nil {
		g.update(g.tick)
	}
	return nil
}
func (g *game) Layout(w, h int) (int, int) { return w, h }
func (g *game) Draw(screen *gpu.Image)     { screen.Fill(color.RGBA{40, 50, 65, 255}) }

type service struct{ verify func() error }

func (s *service) ServiceStartup(context.Context, application.ServiceOptions) error { return nil }
func (s *service) ServiceShutdown() error                                           { return s.verify() }
func main() {
	var source, target *wailsui.Window
	var dropped, ended, cancelled, detached int
	svc := &service{}
	app := application.New(application.Options{Name: "FluidUI native drag check", Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true}, Services: []application.Service{application.NewService(svc)}})
	report := func(err error) { log.Fatal(err) }
	var err error
	source, err = wailsui.NewWindow(app, wailsui.Options{Window: application.WebviewWindowOptions{Title: "Drag source", Width: 350, Height: 250}, FrameLimit: 130, OnError: report, NewSession: func(wailsui.Metrics) (wailsui.Session, error) {
		g := &game{update: func(t int) {
			if t == 10 {
				source.Native.SetPosition(100, 100)
				target.Native.SetPosition(550, 100)
				activateWindows(source, target)
			}
			if t == 30 {
				fmt.Println("DROP_BEGIN")
				exerciseDrag(source, target)
			}
			if t == 50 {
				fmt.Println("CANCEL_BEGIN")
				exerciseCancel(source)
			}
			if t == 70 {
				exerciseDetach(source)
			}
		}}
		return wailsui.Session{Game: g, DragDrop: &wailsui.DragDrop{Prepare: func(x, y float64) string {
			if x < 9 || x > 11 || y < 9 || y > 11 {
				log.Fatalf("drag origin %f,%f", x, y)
			}
			fmt.Printf("PREPARE %f,%f\n", x, y)
			return "hostcheck:private"
		}, End: func(token string, accepted, wasCancelled bool) {
			if token != "hostcheck:private" {
				log.Fatal("invalid drag token")
			}
			fmt.Printf("END accepted=%t cancelled=%t\n", accepted, wasCancelled)
			if accepted {
				ended++
			} else if wasCancelled {
				cancelled++
			} else {
				detached++
			}
		}}}, nil
	}})
	if err != nil {
		log.Fatal(err)
	}
	target, err = wailsui.NewWindow(app, wailsui.Options{Window: application.WebviewWindowOptions{Title: "Drag target", Width: 350, Height: 250}, FrameLimit: 150, OnError: report, NewSession: func(wailsui.Metrics) (wailsui.Session, error) {
		return wailsui.Session{Game: &game{}, DragDrop: &wailsui.DragDrop{Over: func(token string, x, y float64) bool { return token == "hostcheck:private" }, Drop: func(token string, x, y float64) bool {
			if token != "hostcheck:private" || x < 29 || x > 31 || y < 29 || y > 31 {
				log.Fatalf("drop coordinates %f,%f", x, y)
			}
			dropped++
			return true
		}}}, nil
	}})
	if err != nil {
		log.Fatal(err)
	}
	svc.verify = func() error {
		if dropped != 1 || ended != 1 || cancelled != 1 || detached != 1 {
			return fmt.Errorf("drag mismatch drop=%d end=%d cancel=%d detach=%d", dropped, ended, cancelled, detached)
		}
		fmt.Println("DRAGCHECK_PASS cross_window_drop=true cancellation=true outside_detach=true")
		return nil
	}
	go func() { time.Sleep(20 * time.Second); log.Fatal("dragcheck timeout") }()
	if err = app.Run(); err != nil {
		log.Fatal(err)
	}
}
