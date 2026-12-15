//go:build darwin && !ios

// Command hostcheck exercises native Wails hosting against a real WindowServer.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"image/color"
	"log"
	"strings"
	"sync/atomic"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/wailsui"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type point struct{ X, Y float64 }
type service struct {
	started, stopped atomic.Bool
	verify           func() error
	mode             string
}

func (s *service) ServiceStartup(context.Context, application.ServiceOptions) error {
	s.started.Store(true)
	return nil
}
func (s *service) ServiceShutdown() error {
	s.stopped.Store(true)
	if s.verify != nil {
		if err := s.verify(); err != nil {
			return err
		}
	}
	fmt.Printf("HOSTCHECK_PASS mode=%s service_start=true service_stop=true\n", s.mode)
	return nil
}

var sel = objc.RegisterName

func main() {
	mode := flag.String("mode", "native", "native, quit, attach-failure, or webview")
	capture := flag.String("capture", "", "final framebuffer PNG (multiwindow)")
	flag.Parse()
	if *mode == "multiwindow" {
		runMultiwindow(*capture)
		return
	}
	if *mode != "native" && *mode != "quit" && *mode != "attach-failure" && *mode != "webview" {
		log.Fatal("invalid mode")
	}
	svc := &service{mode: *mode}
	app := application.New(application.Options{Name: "FluidUI Host Check", Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true}, Services: []application.Service{application.NewService(svc)}})
	expected := errors.New("intentional attach failure")
	var window *wailsui.Window
	var game *checkGame
	var closed, reported atomic.Bool
	var err error
	if *mode == "webview" {
		w := app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "Ordinary Wails webview check", Width: 500, Height: 300, HTML: "<!doctype html><html><body><h1>Ordinary Wails webview</h1></body></html>"})
		go func() {
			time.Sleep(1500 * time.Millisecond)
			application.InvokeSync(func() {
				tree := viewTree(objc.ID(uintptr(w.NativeWindow())))
				if !strings.Contains(tree, "WKWebView") {
					log.Fatalf("ordinary webview missing: %s", tree)
				}
				fmt.Printf("WEBVIEW_TREE %s\n", tree)
			})
			w.Close()
		}()
	} else {
		window, err = wailsui.NewWindow(app, wailsui.Options{
			Window: application.WebviewWindowOptions{Title: "Native Wails host check", Width: 500, Height: 300},
			NewSession: func(wailsui.Metrics) (wailsui.Session, error) {
				if *mode == "attach-failure" {
					return wailsui.Session{Close: func() { closed.Store(true) }}, expected
				}
				game = &checkGame{app: app, window: window, quit: *mode == "quit"}
				return wailsui.Session{Game: game, Close: func() { closed.Store(true) }}, nil
			},
			OnError: func(e error) {
				if errors.Is(e, expected) {
					reported.Store(true)
					go app.Quit()
				} else {
					log.Fatalf("renderer error: %v", e)
				}
			},
		})
		if err != nil {
			log.Fatal(err)
		}
	}
	svc.verify = func() error {
		if !svc.started.Load() {
			return errors.New("service did not start")
		}
		if window == nil {
			return nil
		}
		select {
		case <-window.Done():
		default:
			return errors.New("renderer not joined before service shutdown")
		}
		if !closed.Load() {
			return errors.New("session cleanup missing")
		}
		if *mode == "attach-failure" {
			if !errors.Is(window.Err(), expected) || !reported.Load() {
				return errors.New("attach error not delivered")
			}
			return nil
		}
		if window.Err() != nil {
			return window.Err()
		}
		if game == nil || !game.checked {
			return errors.New("native checks incomplete")
		}
		return nil
	}
	// Bound any lifecycle regression without blocking Cocoa dispatch.
	go func() { time.Sleep(15 * time.Second); log.Fatal("hostcheck timeout") }()
	if err = app.Run(); err != nil {
		log.Fatal(err)
	}
}

type checkGame struct {
	app           *application.App
	window        *wailsui.Window
	frame         int
	width, height int
	quit          bool
	checked       bool
	err           error
}

func (g *checkGame) Layout(w, h int) (int, int) { g.width, g.height = w, h; return w, h }
func (g *checkGame) Draw(screen *gpu.Image)     { screen.Fill(color.RGBA{30, 60, 110, 255}) }
func (g *checkGame) Update() error {
	g.frame++
	switch g.frame {
	case 10:
		application.InvokeSync(func() {
			tree := viewTree(objc.ID(uintptr(g.window.Native.NativeWindow())))
			if strings.Contains(tree, "WKWebView") || !strings.Contains(tree, "FluidUIWailsContentView[CAMetalLayer]") {
				g.err = fmt.Errorf("unexpected native tree %s", tree)
			}
			fmt.Printf("NATIVE_TREE %s registered_windows=%d\n", tree, len(g.app.Window.GetAll()))
		})
		gpu.SetWindowSize(620, 360)
	case 20:
		if g.width != 620 || g.height != 360 {
			return fmt.Errorf("resize got %dx%d", g.width, g.height)
		}
		x, y := g.window.Native.Position()
		gpu.SetWindowPosition(x, y)
		rx, ry := gpu.WindowPosition()
		if x != rx || y != ry {
			return fmt.Errorf("position roundtrip %d,%d -> %d,%d", x, y, rx, ry)
		}
		g.key(true)
	case 21:
		if !gpu.IsKeyPressed(gpu.KeyA) {
			return errors.New("native keyDown was not delivered")
		}
		if string(gpu.AppendInputChars(nil)) != "a" {
			return errors.New("native insertText was not delivered")
		}
		g.key(false)
	case 24:
		if gpu.IsKeyPressed(gpu.KeyA) {
			return errors.New("native keyUp was not delivered")
		}
		g.checked = true
		fmt.Println("NATIVE_INPUT keyDown=true text=true keyUp=true resize=620x360 position_roundtrip=true")
	case 30:
		if g.quit {
			g.app.Quit()
			return nil
		}
		return gpu.Termination
	}
	return g.err
}
func (g *checkGame) key(down bool) {
	application.InvokeSync(func() {
		w := objc.ID(uintptr(g.window.Native.NativeWindow()))
		v := objc.Send[objc.ID](w, sel("contentView"))
		text := objc.Send[objc.ID](objc.ID(objc.GetClass("NSString")), sel("stringWithUTF8String:"), "a")
		kind := uintptr(11)
		method := "keyUp:"
		if down {
			kind = 10
			method = "keyDown:"
		}
		event := objc.Send[objc.ID](objc.ID(objc.GetClass("NSEvent")), sel("keyEventWithType:location:modifierFlags:timestamp:windowNumber:context:characters:charactersIgnoringModifiers:isARepeat:keyCode:"), kind, point{}, uintptr(0), float64(0), objc.Send[int64](w, sel("windowNumber")), objc.ID(0), text, text, false, uint16(0))
		objc.Send[struct{}](v, sel(method), event)
	})
}
func name(id objc.ID) string {
	if id == 0 {
		return "nil"
	}
	return objc.Send[string](objc.Send[objc.ID](id, sel("className")), sel("UTF8String"))
}
func viewTree(window objc.ID) string {
	var visit func(objc.ID) string
	visit = func(v objc.ID) string {
		out := name(v) + "[" + name(objc.Send[objc.ID](v, sel("layer"))) + "]"
		children := objc.Send[objc.ID](v, sel("subviews"))
		for i, n := uintptr(0), objc.Send[uintptr](children, sel("count")); i < n; i++ {
			out += " > " + visit(objc.Send[objc.ID](children, sel("objectAtIndex:"), i))
		}
		return out
	}
	return name(window) + " > " + visit(objc.Send[objc.ID](window, sel("contentView")))
}
