//go:build linux && cgo && !gtk3 && !android && !server && !gpuview

// Command hostcheck verifies the real GTK4 Wails window and hosted GPU lifecycle.
package main

/*
#cgo pkg-config: gtk4
#include <gtk/gtk.h>
#include <string.h>
static int count_widget(GtkWidget *widget, const char *name) {
    int count = strcmp(G_OBJECT_TYPE_NAME(widget), name) == 0;
    for (GtkWidget *child = gtk_widget_get_first_child(widget); child; child = gtk_widget_get_next_sibling(child)) count += count_widget(child, name);
    return count;
}
static gboolean keep_redraw_ready(gpointer data) { return G_SOURCE_CONTINUE; }
static guint add_redraw_pressure(void) {
    // GTK redraw work runs above ordinary idle callbacks. A ready source at
    // this priority reproduces the dispatch starvation of a busy GLArea.
    return g_idle_add_full(G_PRIORITY_HIGH_IDLE, keep_redraw_ready, NULL, NULL);
}
*/
import "C"

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"image/color"
	"log"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/wailsui"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type service struct {
	started atomic.Bool
	verify  func() error
	mode    string
}

func (s *service) ServiceStartup(context.Context, application.ServiceOptions) error {
	s.started.Store(true)
	return nil
}
func (s *service) ServiceShutdown() error {
	if err := s.verify(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("HOSTCHECK_PASS mode=%s service_start=true service_stop=true\n", s.mode)
	return nil
}

func widgetCount(window *application.WebviewWindow, name string) int {
	value := C.CString(name)
	defer C.free(unsafe.Pointer(value))
	return int(C.count_widget((*C.GtkWidget)(window.NativeWindow()), value))
}

func main() {
	mode := flag.String("mode", "native", "native, multiwindow, quit, attach-failure, or webview")
	capture := flag.String("capture", "", "save final native-mode framebuffer PNG")
	flag.Parse()
	if *mode != "native" && *mode != "multiwindow" && *mode != "quit" && *mode != "attach-failure" && *mode != "webview" {
		log.Fatal("invalid mode")
	}
	svc := &service{mode: *mode}
	app := application.New(application.Options{Name: "FluidUI Linux host check", Services: []application.Service{application.NewService(svc)}})
	go func() { time.Sleep(15 * time.Second); log.Fatal("hostcheck deadline exceeded") }()
	if *mode == "multiwindow" {
		runMultiwindow(app, svc)
		return
	}
	if *mode == "webview" {
		window := app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "Wails webview hostcheck", Width: 500, Height: 300, HTML: "<!doctype html><html><body>Webview host check</body></html>"})
		var verified atomic.Bool
		go func() {
			time.Sleep(time.Second)
			application.InvokeSync(func() {
				if widgetCount(window, "WebKitWebView") != 1 || widgetCount(window, "GtkGLArea") != 0 {
					log.Fatal("ordinary window did not preserve WebKit content")
				}
				verified.Store(true)
			})
			app.Quit()
		}()
		svc.verify = func() error {
			if !svc.started.Load() || !verified.Load() {
				return errors.New("webview lifecycle incomplete")
			}
			return nil
		}
		if err := app.Run(); err != nil {
			log.Fatal(err)
		}
		return
	}
	expected := errors.New("intentional session attachment failure")
	var game *checkGame
	var window *wailsui.Window
	var closed, reported atomic.Bool
	options := wailsui.Options{
		Window: application.WebviewWindowOptions{Title: "Wails GTK4 GPU hostcheck", Width: 500, Height: 300},
		OnError: func(err error) {
			reported.Store(true)
			if *mode != "attach-failure" || !errors.Is(err, expected) {
				log.Print(err)
			}
			go app.Quit()
		},
		NewSession: func(m wailsui.Metrics) (wailsui.Session, error) {
			cleanup := func() { closed.Store(true) }
			if *mode == "attach-failure" {
				return wailsui.Session{Close: cleanup}, expected
			}
			if widgetCount(window.Native, "GtkGLArea") != 1 || widgetCount(window.Native, "WebKitWebView") != 0 {
				return wailsui.Session{Close: cleanup}, errors.New("native window must contain one GtkGLArea and no WebKitWebView")
			}
			game = &checkGame{app: app, window: window.Native, quit: *mode == "quit"}
			return wailsui.Session{Game: game, Close: cleanup}, nil
		},
	}
	if *mode == "native" {
		options.FrameLimit = 45
		options.ScreenshotPath = *capture
	}
	var err error
	window, err = wailsui.NewWindow(app, options)
	if err != nil {
		log.Fatal(err)
	}
	go func() { <-window.Done(); app.Quit() }()
	svc.verify = func() error {
		select {
		case <-window.Done():
		default:
			return errors.New("renderer not joined before service shutdown")
		}
		if !svc.started.Load() || !closed.Load() {
			return errors.New("session/service lifecycle incomplete")
		}
		if *mode == "attach-failure" {
			if !reported.Load() || !errors.Is(window.Err(), expected) {
				return fmt.Errorf("attachment failure lost: %v", window.Err())
			}
			return nil
		}
		if window.Err() != nil {
			return window.Err()
		}
		if game == nil || game.draws < 2 || game.width != 620 || game.height != 360 || !game.dispatchVerified.Load() {
			return fmt.Errorf("frames/resize incomplete: %+v", game)
		}
		return nil
	}
	if err = app.Run(); err != nil {
		log.Fatal(err)
	}
}

type checkGame struct {
	app                         *application.App
	window                      *application.WebviewWindow
	quit                        bool
	ticks, draws, width, height int
	dispatchVerified            atomic.Bool
}

func (g *checkGame) Update() error {
	g.ticks++
	if g.ticks == 4 {
		g.window.SetSize(620, 360)
	}
	if g.ticks == 8 {
		pressure := C.add_redraw_pressure()
		go func() {
			application.InvokeSync(func() {
				C.g_source_remove(pressure)
				g.dispatchVerified.Store(true)
			})
		}()
	}
	if g.quit && g.ticks == 20 {
		go g.app.Quit()
	}
	return nil
}
func (g *checkGame) Draw(screen *gpu.Image) {
	g.draws++
	screen.Fill(color.RGBA{R: 32, G: 54, B: 73, A: 255})
}
func (g *checkGame) Layout(width, height int) (int, int) {
	g.width, g.height = width, height
	return width, height
}
