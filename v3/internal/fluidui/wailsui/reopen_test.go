//go:build (windows && !server) || (darwin && !ios) || (linux && (cgo || purego || fluidui) && !gtk3 && !android && !server)

package wailsui

import (
	"context"
	"fmt"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// reopenPictures is the directory a reopenChildApp writes its windows' pictures to.
const reopenPictures = "WAILSUI_REOPEN_PICTURES"

// reopenRounds are the windows open together. All of a round have closed before the next.
var reopenRounds = [][]string{{"first", "beside"}, {unseen}, {"second"}, {"third"}}

// unseen is a hidden window that closes before it has drawn anything.
const unseen = "unseen"

// What a window of reopenChildApp draws, from left to right.
var (
	keptColour = color.RGBA{R: 51, G: 102, B: 153, A: 255} // made by the first window
	madeColour = color.RGBA{R: 204, G: 51, B: 0, A: 255}   // made while no window was open
	ownColour  = color.RGBA{R: 0, G: 153, B: 51, A: 255}   // made by the window itself
)

// stripes fills a window with images, side by side.
type stripes []*gpu.Image

// drawnMemory is what imageMemory was when a window of reopenChildApp last drew.
var drawnMemory atomic.Int64

// imageMemory is the memory of all images on the GPU, in bytes.
func imageMemory() int64 {
	var info gpu.DebugInfo
	gpu.ReadDebugInfo(&info)
	return info.TotalGPUImageMemoryUsageInBytes
}

func (stripes) Update() error                       { return nil }
func (stripes) Layout(width, height int) (int, int) { return width, height }
func (s stripes) Draw(screen *gpu.Image) {
	size := screen.Bounds().Size()
	for i, stripe := range s {
		op := &gpu.DrawImageOptions{}
		op.GeoM.Translate(float64(i), 0)
		op.GeoM.Scale(float64(size.X)/float64(len(s)), float64(size.Y))
		screen.DrawImage(stripe, op)
	}
	drawnMemory.Store(imageMemory())
}

func filled(c color.RGBA) *gpu.Image {
	image := gpu.NewImage(1, 1)
	image.Fill(c)
	return image
}

// reopenChildApp is an application that stays when its last window closes and opens
// another later, as one with a tray icon does, and every Mac application may.
func reopenChildApp() {
	checkDevice = func(*gpudevice.Policy) (gpudevice.Info, error) { return gpudevice.Info{}, nil }
	app := application.New(application.Options{
		Name:    "Reopen",
		Mac:     application.MacOptions{ActivationPolicy: application.ActivationPolicyAccessory},
		Windows: application.WindowsOptions{DisableQuitOnLastWindowClosed: true},
		Linux:   application.LinuxOptions{DisableQuitOnLastWindowClosed: true},
	})
	fail := func(err error) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(3)
	}
	var kept *gpu.Image
	open := func(name string, made *gpu.Image) *Window {
		window, err := NewWindow(app, Options{
			Window: application.WebviewWindowOptions{
				Width: 300, Height: 200, Frameless: true, ShowInactive: true,
				InitialPosition: application.WindowXY, X: -9000, Y: -9000, // nobody has to see it
				Hidden: name == unseen,
			},
			FrameLimit:     3,
			ScreenshotPath: filepath.Join(os.Getenv(reopenPictures), name+".png"),
			OnError:        fail,
			NewSession: func(Metrics) (Session, error) {
				if kept == nil {
					kept = filled(keptColour)
				}
				own := filled(ownColour)
				return Session{Game: stripes{kept, made, own}, Close: own.Deallocate}, nil
			},
		})
		if err != nil {
			fail(err)
		}
		return window
	}
	round := func(names []string) []*Window {
		made := filled(madeColour)
		windows := make([]*Window, len(names))
		for i, name := range names {
			windows[i] = open(name, made)
			if name == unseen {
				windows[i].Native.Close()
			}
		}
		return windows
	}
	windows := round(reopenRounds[0])
	go func() {
		for _, names := range append(reopenRounds[1:], nil) {
			for _, window := range windows {
				<-window.Done()
			}
			if drawn, left := drawnMemory.Load(), imageMemory(); left >= drawn {
				fail(fmt.Errorf("closed windows keep their images: %d of %d bytes", left, drawn))
			}
			windows = round(names)
		}
		app.Quit()
	}()
	if err := app.Run(); err != nil {
		fail(err)
	}
}

func TestAWindowOpensAfterTheLastHasClosed(t *testing.T) {
	if testing.Short() {
		t.Skip("opens windows")
	}
	if runtime.GOOS == "linux" && os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("no display")
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	pictures := t.TempDir()
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, executable)
	cmd.Env = append(os.Environ(), childApp+"=reopen", reopenPictures+"="+pictures,
		"NSZombieEnabled=YES") // macOS then ends a program that uses a window that is gone
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
	for _, names := range reopenRounds {
		for _, name := range names {
			if name == unseen {
				continue
			}
			file, err := os.Open(filepath.Join(pictures, name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			picture, err := png.Decode(file)
			file.Close()
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			size := picture.Bounds().Size()
			for i, want := range []color.RGBA{keptColour, madeColour, ownColour} {
				if got := color.RGBAModel.Convert(picture.At((2*i+1)*size.X/6, size.Y/2)); got != want {
					t.Errorf("the %s window has %v in stripe %d, want %v", name, got, i+1, want)
				}
			}
		}
	}
}
