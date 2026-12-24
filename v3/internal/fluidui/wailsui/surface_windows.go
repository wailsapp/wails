//go:build windows && !server

package wailsui

import (
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows"
	"image/color"
	"image/png"
	"math"
	"os"
	"sync"
	"time"
	"unsafe"
)

var (
	hostUser32      = windows.NewLazySystemDLL("user32.dll")
	hostComctl32    = windows.NewLazySystemDLL("comctl32.dll")
	getClientRect   = hostUser32.NewProc("GetClientRect")
	getDPIForWindow = hostUser32.NewProc("GetDpiForWindow")
	setSubclass     = hostComctl32.NewProc("SetWindowSubclass")
	removeSubclass  = hostComctl32.NewProc("RemoveWindowSubclass")
	hostShell32     = windows.NewLazySystemDLL("shell32.dll")
	dragAcceptFiles = hostShell32.NewProc("DragAcceptFiles")
	dragQueryFile   = hostShell32.NewProc("DragQueryFileW")
	dragQueryPoint  = hostShell32.NewProc("DragQueryPoint")
	dragFinish      = hostShell32.NewProc("DragFinish")
	hostDwmapi      = windows.NewLazySystemDLL("dwmapi.dll")
	setDwmAttribute = hostDwmapi.NewProc("DwmSetWindowAttribute")
	defSubclass     = hostComctl32.NewProc("DefSubclassProc")
	surfaceCallback uintptr
	windowsSurfaces sync.Map
)

func init() { surfaceCallback = windows.NewCallback(surfaceWndProc) }

const surfaceSubclassID = 0x415552

type nativeRect struct{ Left, Top, Right, Bottom int32 }
type nativePoint struct{ X, Y int32 }

type surface struct {
	schedule           frameSchedule
	cursor             int
	drag               desktopDrag
	window             *application.WebviewWindow
	result             *Window
	options            Options
	hwnd               uintptr
	session            Session
	renderer           *gpu.HostedDirectXGame
	closeAccessibility func() error
	closeWebViews      func()
	input              []gpu.HostInput
	closed             bool
	frames             int
	highSurrogate      uint16
	composing          bool
	monitor            w32.HMONITOR
	refresh            time.Duration // one refresh of monitor
	sizing             bool          // the system is moving or sizing the window with the pointer
	drawn              [2]int        // the size in pixels the last frame was drawn for
	redraw             bool          // the window may have lost its picture
}

func newSurface(window *application.WebviewWindow, result *Window, options Options) (s *surface, err error) {
	s = &surface{window: window, result: result, options: options, hwnd: uintptr(window.NativeWindow())}
	defer func() {
		if err != nil {
			s.stop()
		}
	}()
	s.session, err = options.NewSession(s.metrics())
	if err != nil {
		return s, err
	}
	if s.session.Game == nil {
		return s, fmt.Errorf("wailsui session returned no game")
	}
	game, closeAccessibility, err := attachAccessibility(s.session.Game, s.session.Accessibility, s)
	if err != nil {
		return s, err
	}
	s.closeAccessibility = closeAccessibility
	game, s.closeWebViews = attachWebViews(game, s.session.WebViews, s.window)
	s.renderer, err = gpu.NewHostedDirectXGame(game, s)
	if err != nil {
		return s, err
	}
	if err := s.result.verifyDevice(desktopPolicy.policy); err != nil {
		return s, err
	}
	windowsSurfaces.Store(s.hwnd, s)
	ok, _, e := setSubclass.Call(s.hwnd, surfaceCallback, surfaceSubclassID, 0)
	if ok == 0 {
		return s, fmt.Errorf("install native content subclass: %w", e)
	}
	if options.Window.EnableFileDrop {
		dragAcceptFiles.Call(s.hwnd, 1)
	}
	s.cloak(true)
	s.followMonitor(true)
	s.schedule.period = func() time.Duration { return s.refresh }
	s.schedule.flushPosted = s.flushPosted
	s.schedule.init(s.session.Game, s.frame)
	s.schedule.wake()
	return s, nil
}

// followMonitor keeps the frame timer at the refresh rate of the monitor the window is
// on. The rate is only read again when that is another monitor, or when asked to.
func (s *surface) followMonitor(reread bool) {
	monitor := w32.MonitorFromWindow(w32.HWND(s.hwnd), w32.MONITOR_DEFAULTTONEAREST)
	if monitor == s.monitor && !reread {
		return
	}
	s.monitor = monitor
	var info w32.MONITORINFOEX
	info.CbSize = uint32(unsafe.Sizeof(info))
	hz := uint32(0)
	if w32.GetMonitorInfoEx(monitor, &info) {
		hz, _ = w32.GetRefreshRateForMonitor(info.SzDevice)
	}
	s.refresh = refreshPeriod(float64(hz))
}

// cloak keeps the window from the screen while it stays open to render. A window is
// shown before its first frame is drawn, and until then it is a black rectangle.
func (s *surface) cloak(on bool) {
	const dwmwaCloak = 13
	var value uint32
	if on {
		value = 1
	}
	setDwmAttribute.Call(s.hwnd, dwmwaCloak, uintptr(unsafe.Pointer(&value)), unsafe.Sizeof(value))
}

// dropFiles reads a WM_DROPFILES message.
func (s *surface) dropFiles(drop uintptr) {
	defer dragFinish.Call(drop)
	if s.session.DropFiles == nil {
		return
	}
	count, _, _ := dragQueryFile.Call(drop, 0xFFFFFFFF, 0, 0)
	paths := make([]string, 0, count)
	for i := range count {
		length, _, _ := dragQueryFile.Call(drop, i, 0, 0)
		name := make([]uint16, length+1)
		dragQueryFile.Call(drop, i, uintptr(unsafe.Pointer(&name[0])), length+1)
		paths = append(paths, windows.UTF16ToString(name))
	}
	var at nativePoint
	dragQueryPoint.Call(drop, uintptr(unsafe.Pointer(&at)))
	scale := s.metrics().Scale
	s.session.DropFiles(paths, float64(at.X)/scale, float64(at.Y)/scale)
}

func (s *surface) metrics() Metrics {
	var b nativeRect
	getClientRect.Call(s.hwnd, uintptr(unsafe.Pointer(&b)))
	dpi, _, _ := getDPIForWindow.Call(s.hwnd)
	scale := float64(dpi) / 96
	if scale <= 0 {
		scale = 1
	}
	pw, ph := int(b.Right-b.Left), int(b.Bottom-b.Top)
	return Metrics{Width: int(math.Round(float64(pw) / scale)), Height: int(math.Round(float64(ph) / scale)), PixelWidth: pw, PixelHeight: ph, Scale: scale}
}
func (s *surface) NativeWindow() uintptr { return s.hwnd }
func (s *surface) Dispatch(f func())     { application.InvokeSync(f) }
func (s *surface) NextFrame() gpu.HostFrame {
	m := s.metrics()
	s.drawn = [2]int{m.PixelWidth, m.PixelHeight}
	x, y := s.window.Position()
	frame := gpu.HostFrame{Width: float64(m.Width), Height: float64(m.Height), PixelWidth: m.PixelWidth, PixelHeight: m.PixelHeight, Scale: m.Scale, X: x, Y: y, Visible: s.window.IsVisible(), Focused: s.window.IsFocused(), Minimized: s.window.IsMinimised(), Maximized: s.window.IsMaximised(), Fullscreen: s.window.IsFullscreen(), Closed: s.closed, Input: s.input}
	if game, ok := s.session.Game.(interface{ Page() color.NRGBA }); ok {
		frame.Page = game.Page()
	}
	frame.Redraw, s.redraw = s.redraw, false
	s.input = nil
	return frame
}
func (s *surface) SetCursorShape(shape int) {
	s.cursor = shape
	cursors := []uintptr{32512, 32513, 32515, 32649, 32644, 32645, 32642, 32643, 32646, 32648}
	if shape < 0 || shape >= len(cursors) {
		shape = 0
	}
	cursor, _, _ := hostUser32.NewProc("LoadCursorW").Call(0, cursors[shape])
	hostUser32.NewProc("SetCursor").Call(cursor)
}
func (s *surface) Command(name string, x, y int) {
	switch name {
	case "size":
		width, height := s.window.Size()
		client := s.metrics()
		s.window.SetSize(x+width-client.Width, y+height-client.Height)
	case "position":
		s.window.SetPosition(x, y)
	case "visible":
		if x != 0 {
			s.window.Show()
		} else {
			s.window.Hide()
		}
	case "fullscreen":
		if x != 0 {
			s.window.Fullscreen()
		} else {
			s.window.UnFullscreen()
		}
	case "minimize":
		s.window.Minimise()
	case "maximize":
		s.window.Maximise()
	case "restore":
		s.window.Restore()
	case "attention":
		s.window.Flash(true)
	}
}

// resized answers a change of the window's size. While an edge is being dragged the frame
// for the new size is drawn here, inside the system's move of the edge: drawn any later,
// the compositor scales the frame for the old size to the new bounds until the next one
// arrives, and what should stay still moves by part of what the edge moved.
func (s *surface) resized() {
	if !s.sizing || s.renderer == nil || s.closed || s.frames == 0 || s.options.FrameLimit > 0 || desktopRendering != nil {
		s.schedule.wake()
		return
	}
	if m := s.metrics(); s.drawn != [2]int{m.PixelWidth, m.PixelHeight} {
		s.frame()
	}
}

func (s *surface) frame() {
	if s.closed {
		return
	}
	if !s.window.IsVisible() || s.window.IsMinimised() {
		s.schedule.suspend()
		return
	}
	if desktopRendering != nil {
		s.schedule.begin()
		s.schedule.afterFrame(true)
		return
	}
	s.schedule.begin()
	desktopRendering = s
	defer endDesktopFrame()
	err := s.renderer.Frame()
	if err != nil {
		if errors.Is(err, gpu.Termination) {
			err = nil
		}
		s.finish(err)
		return
	}
	s.schedule.afterFrame(s.options.FrameLimit > 0)
	s.frames++
	if s.frames == 1 {
		s.cloak(false)
	}
	if s.options.FrameLimit > 0 && s.frames >= s.options.FrameLimit {
		if s.options.ScreenshotPath != "" {
			img, captureErr := s.renderer.Capture()
			if captureErr == nil {
				var file *os.File
				file, captureErr = os.Create(s.options.ScreenshotPath)
				if captureErr == nil {
					captureErr = errors.Join(png.Encode(file, img), file.Close())
				}
			}
			err = captureErr
		}
		s.finish(err)
	}
}

// beforeShow leaves the first frame to the window being visible, as a swap chain has
// only been tried on a window that is.
func (s *surface) beforeShow() {}
func (s *surface) finish(err error) {
	afterDesktopFrame(func() {
		s.result.complete(errors.Join(err, s.stop()), s.options.OnError)
		s.window.Close()
	})
}
func (s *surface) stop() error {
	s.schedule.close()
	if s.closed {
		return nil
	}
	s.dragRelease(true)
	s.closed = true
	removeSubclass.Call(s.hwnd, surfaceCallback, surfaceSubclassID)
	windowsSurfaces.Delete(s.hwnd)
	if s.renderer != nil {
		s.renderer.Activate()
	}
	if s.closeWebViews != nil {
		s.closeWebViews()
		s.closeWebViews = nil
	}
	if s.session.Close != nil {
		s.session.Close()
	}
	var err error
	if s.closeAccessibility != nil {
		err = s.closeAccessibility()
	}
	if s.renderer != nil {
		err = errors.Join(err, s.renderer.Close())
	}
	return err
}

func surfaceWndProc(hwnd uintptr, msg uint32, wparam, lparam, id, ref uintptr) uintptr {
	if found, ok := windowsSurfaces.Load(hwnd); ok {
		s := found.(*surface)
		switch msg {
		case 0x3, 0xf, 0x18, 0x2e0:
			if msg == 0x3 || msg == 0x2e0 { // WM_MOVE, WM_DPICHANGED
				s.followMonitor(false)
			}
			s.redraw = true
			s.schedule.wake()
		case w32.WM_POWERBROADCAST:
			if wparam != w32.PBT_APMRESUMEAUTOMATIC && wparam != w32.PBT_APMRESUMESUSPEND {
				break
			}
			fallthrough
		case w32.WM_DISPLAYCHANGE:
			// A resume need not change the client size or send WM_PAINT.
			s.followMonitor(true)
			s.redraw = true
			s.schedule.wake()
		case 0x231, 0x232: // WM_ENTERSIZEMOVE, WM_EXITSIZEMOVE
			s.sizing = msg == 0x231
		}
		if msg == w32.WM_SIZE {
			if wparam == w32.SIZE_MINIMIZED {
				// Keep this pending until the first visible frame after restore.
				s.redraw = true
			}
			// The window's own handler goes first, and the frame last.
			result, _, _ := defSubclass.Call(hwnd, uintptr(msg), wparam, lparam)
			s.resized()
			return result
		}
		if msg == 0x84 {
			if hit, ok := s.chromeHitTest(lparam); ok {
				return hit
			}
		}
		if msg == 0x233 { // WM_DROPFILES
			s.dropFiles(wparam)
			return 0
		}
		if handled := s.inputMessage(msg, wparam, lparam); handled {
			return 0
		}
	}
	result, _, _ := defSubclass.Call(hwnd, uintptr(msg), wparam, lparam)
	return result
}
