//go:build windows && !server

package main

import (
	"errors"
	"flag"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/wailsui"
	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"
	"image/color"
	"log"
	"sync/atomic"
	"time"
	"unsafe"
)

type checkGame struct {
	ticks         int
	width, height int
	shared        **gpu.Image
	window        **wailsui.Window
	resize        bool
	other         bool
	validated     bool
	onTick        func(int)
}

func (g *checkGame) Update() error {
	g.ticks++
	if g.onTick != nil {
		g.onTick(g.ticks)
	}
	if g.resize {
		g.checkInput()
	}
	if g.resize && g.ticks == 20 {
		gpu.SetWindowSize(640, 400)
	}
	if g.resize && g.ticks == 25 && (g.width != 640 || g.height != 400) {
		return fmt.Errorf("native client resize %dx%d", g.width, g.height)
	}
	return nil
}
func (g *checkGame) Layout(w, h int) (int, int) { g.width, g.height = w, h; return w, h }
func (g *checkGame) Draw(screen *gpu.Image) {
	if *g.shared == nil {
		*g.shared = gpu.NewImage(24, 24)
		(*g.shared).Fill(color.RGBA{R: 51, G: 102, B: 153, A: 255})
	}
	screen.Fill(color.RGBA{R: 35, G: 40, B: 49, A: 255})
	op := &gpu.DrawImageOptions{}
	op.GeoM.Scale(4, 4)
	op.GeoM.Translate(28, 28)
	screen.DrawImage(*g.shared, op)
	if g.other && g.ticks > 70 && !g.validated {
		pix := make([]byte, 24*24*4)
		(*g.shared).ReadPixels(pix)
		if pix[0] != 51 || pix[1] != 102 || pix[2] != 153 || pix[3] != 255 {
			log.Fatalf("shared texture corrupted: %v", pix[:4])
		}
		g.validated = true
		fmt.Println("SHARED_TEXTURE_PASS survivor_read=true")
	}
}

func main() {
	mode := flag.String("mode", "native", "native, multiwindow, quit, attach-failure, or webview")
	capture := flag.String("capture", "", "final framebuffer PNG")
	flag.Parse()
	app := application.New(application.Options{Name: "FluidUI native host check"})
	var first, second *wailsui.Window
	var shared *gpu.Image
	var firstClosed, secondClosed atomic.Bool
	var firstGame, secondGame *checkGame
	intentional := errors.New("intentional attachment failure")
	var failureReported atomic.Bool
	report := func(err error) {
		if errors.Is(err, intentional) {
			failureReported.Store(true)
		} else {
			log.Fatalf("host failed: %v", err)
		}
	}
	if *mode == "webview" {
		w := app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "Ordinary Wails WebView", Width: 500, Height: 300, HTML: "<h1>Ordinary WebView</h1>"})
		go func() { time.Sleep(3 * time.Second); w.Close() }()
	} else {
		var err error
		first, err = wailsui.NewWindow(app, wailsui.Options{Window: application.WebviewWindowOptions{Title: "FluidUI Direct3D native host check", Width: 500, Height: 300}, FrameLimit: 100, ScreenshotPath: *capture, OnError: report,
			NewSession: func(wailsui.Metrics) (wailsui.Session, error) {
				if *mode == "attach-failure" {
					return wailsui.Session{Close: func() { firstClosed.Store(true) }}, intentional
				}
				firstGame = &checkGame{shared: &shared, window: &first, resize: true}
				firstGame.onTick = func(tick int) {
					if tick == 2 {
						checkNativeTree(first.Native)
					}
					if *mode == "quit" && tick == 50 {
						go app.Quit()
					}
					if *mode == "multiwindow" && tick == 30 {
						application.InvokeAsync(func() {
							var e error
							second, e = wailsui.NewWindow(app, wailsui.Options{Window: application.WebviewWindowOptions{Title: "FluidUI surviving native window", Width: 420, Height: 260}, FrameLimit: 120, OnError: report, NewSession: func(wailsui.Metrics) (wailsui.Session, error) {
								secondGame = &checkGame{shared: &shared, window: &second, other: true}
								return wailsui.Session{Game: secondGame, Close: func() { secondClosed.Store(true) }}, nil
							}})
							if e != nil {
								log.Fatal(e)
							}
						})
					}
				}
				return wailsui.Session{Game: firstGame, Close: func() { firstClosed.Store(true) }}, nil
			}})
		if err != nil {
			log.Fatal(err)
		}
	}
	go func() { time.Sleep(20 * time.Second); log.Fatal("hostcheck timed out") }()
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
	if *mode != "webview" {
		if !firstClosed.Load() {
			log.Fatal("session cleanup missing")
		}
		if *mode == "attach-failure" {
			if !failureReported.Load() {
				log.Fatal("attachment failure not reported")
			}
		} else if first.Err() != nil {
			log.Fatal(first.Err())
		}
		if *mode == "multiwindow" && (!secondClosed.Load() || secondGame == nil || !secondGame.validated || second.Err() != nil) {
			log.Fatal("multiwindow lifetime failed")
		}
	}
	if err := verifyCapture(*capture); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("HOSTCHECK_PASS mode=%s native_cleanup=true\n", *mode)
}

func checkNativeTree(window *application.WebviewWindow) {
	user32 := windows.NewLazySystemDLL("user32.dll")
	getClass := user32.NewProc("GetClassNameW")
	count := 0
	callback := windows.NewCallback(func(hwnd, lparam uintptr) uintptr {
		var name [256]uint16
		getClass.Call(hwnd, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)))
		class := windows.UTF16ToString(name[:])
		if class == "Chrome_WidgetWin_0" || class == "Chrome_WidgetWin_1" {
			count++
		}
		return 1
	})
	user32.NewProc("EnumChildWindows").Call(uintptr(window.NativeWindow()), callback, 0)
	if count != 0 {
		log.Fatal("native window contains a WebView2 window")
	}
	fmt.Printf("NATIVE_TREE hwnd=%x webview_children=0\n", uintptr(window.NativeWindow()))
}

// Exercise the actual HWND message route rather than injecting backend state.
func (g *checkGame) checkInput() {
	hwnd := uintptr((*g.window).Native.NativeWindow())
	user32 := windows.NewLazySystemDLL("user32.dll")
	send := user32.NewProc("SendMessageW")
	switch g.ticks {
	case 5:
		send.Call(hwnd, 0x100, 0x41, 0)
		send.Call(hwnd, 0x102, 'a', 0)
		send.Call(hwnd, 0x200, 0, uintptr(40|(60<<16)))
		send.Call(hwnd, 0x201, 1, uintptr(40|(60<<16)))
	case 6:
		if !gpu.IsKeyPressed(gpu.KeyA) || string(gpu.AppendInputChars(nil)) != "a" {
			log.Fatal("native key/text/button press delivery failed")
		}
		x, y := gpu.CursorPosition()
		dpi, _, _ := user32.NewProc("GetDpiForWindow").Call(hwnd)
		scale := float64(dpi) / 96
		if x != int(40/scale) || y != int(60/scale) {
			log.Fatalf("scaled pointer mismatch: %d,%d scale=%f", x, y, scale)
		}
	case 7:
		if !gpu.IsMouseButtonPressed(gpu.MouseButtonLeft) {
			log.Fatal("native button press delivery failed")
		}
		send.Call(hwnd, 0x101, 0x41, 0)
		send.Call(hwnd, 0x202, 0, uintptr(40|(60<<16)))
	case 10:
		if gpu.IsKeyPressed(gpu.KeyA) || gpu.IsMouseButtonPressed(gpu.MouseButtonLeft) {
			log.Fatal("native release delivery failed")
		}
		fmt.Println("NATIVE_INPUT keyDown=true text=true keyUp=true pointer_scale=true button=true")
	}
}
