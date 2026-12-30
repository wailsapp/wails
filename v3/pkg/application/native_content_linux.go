//go:build linux && (cgo || purego || fluidui) && !gtk3 && !android && !server

package application

import (
	"fmt"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/internal/capabilities"
	"github.com/wailsapp/wails/v3/internal/debounce"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// runNativeContent creates the same registered GtkApplicationWindow used by
// webview windows, but leaves its content box for the native renderer.
func (w *linuxWebviewWindow) runNativeContent() {
	w.resizeDebouncer = debounce.New(50 * time.Millisecond)
	w.moveDebouncer = debounce.New(50 * time.Millisecond)
	options := w.parent.options
	native := options.NativeContent
	if native.Attach == nil {
		globalApplication.handleFatalError(fmt.Errorf("native content requires Attach"))
		return
	}
	app := getNativeApplication()
	globalApplication.capabilities = capabilities.NewCapabilities()
	menu := options.Linux.Menu
	if menu == nil && options.UseApplicationMenu {
		menu = globalApplication.applicationMenu
	}
	if menu != nil {
		menu.Update()
		w.gtkmenu = menu.impl.(*linuxMenu).native
	}
	w.window, w.webview, w.vbox, w.menubar = windowNewContent(app.application, w.gtkmenu, options.Linux.MenuStyle, w.parent.id, options.Linux.WebviewGpuPolicy, true)
	app.registerWindow(w.window, w.parent.id)
	w.connectSignals()
	title := options.Title
	if title == "" {
		title = options.Name
	}
	w.setTitle(title)
	w.setIcon(app.icon)
	w.setResizable(!options.DisableResize)
	w.setMinMaxSize(max(1, options.MinWidth), max(1, options.MinHeight), options.MaxWidth, options.MaxHeight)
	w.setDefaultSize(options.Width, options.Height)
	w.setFrameless(options.Frameless)
	w.setAlwaysOnTop(options.AlwaysOnTop)
	w.ignoreMouse(options.IgnoreMouseEvents)
	if options.BackgroundType != BackgroundTypeSolid {
		windowClearBackground(w.window)
	}
	prepareEmbeddedWebViews(w.parent)
	w.fitFrameWhenShown()
	if err := native.Attach(w.parent); err != nil {
		globalApplication.handleError(err)
		w.parent.Close()
		return
	}
	w.parent.sizeToContent()
	w.keepSizeSetWhileOpening()
	switch options.StartState {
	case WindowStateMaximised:
		w.maximise()
	case WindowStateMinimised:
		w.minimise()
	case WindowStateFullscreen:
		w.fullscreen()
	}
	if !options.Hidden {
		if options.ShowInactive {
			w.showInactive()
		} else {
			w.show()
		}
		w.applyScreenPlacement()
	}
}

// keepSizeSetWhileOpening sets the size once more that the application has set while the
// window was opening. X11 reports the size a window opened at a moment later, and GTK
// takes that for the one that is wanted, so a newer one would be lost.
func (w *linuxWebviewWindow) keepSizeSetWhileOpening() {
	options := &w.parent.options
	width, height := options.Width, options.Height
	opensWidth, opensHeight := w.size() // with a menu bar, if it has one
	var once sync.Once
	w.parent.OnWindowEvent(events.Linux.WindowDidResize, func(*WindowEvent) {
		once.Do(func() {
			InvokeAsync(func() {
				changed := options.Width != width || options.Height != height
				if changed && !w.parent.isDestroyed() && w.lastWidth == opensWidth && w.lastHeight == opensHeight {
					w.setSize(options.Width, options.Height)
				}
			})
		})
	})
}

// contentChrome is a menu bar in the window. GTK puts a title bar outside the default
// size, and the host's scale needs no conversion: GTK sizes are logical.
func (w *linuxWebviewWindow) contentChrome() (int, int) {
	return 0, w.contentMenuHeight()
}

// setContentSize runs before the window is first shown, when the default size is what
// it opens at.
func (w *linuxWebviewWindow) setContentSize(width, height int) {
	w.setDefaultSize(width, height+w.contentMenuHeight())
}

func (w *linuxWebviewWindow) contentMenuHeight() int {
	if w.menubar == nilPointer || w.parent.options.Linux.MenuStyle == LinuxMenuStylePrimaryMenu {
		return 0 // the header bar is the title bar
	}
	return naturalHeight(w.menubar)
}

// windowFramed is told when a window is first on screen with a frame around it.
func windowFramed(id uint) {
	window, ok := globalApplication.Window.GetByID(id)
	if !ok || window == nil {
		return
	}
	if lw := getLinuxWebviewWindow(window); lw != nil {
		lw.fitFrameToWorkArea()
	}
}

// fitFrameToWorkArea keeps a window of native content inside the work area once it is
// on screen. GDK limits what it asks for to the work area, but that is the content: the
// frame is on top of it, and a window manager that does not limit it too leaves the
// bottom of the window beyond the screen. Only X11 can report this, so elsewhere it is
// the compositor's to get right.
func (w *linuxWebviewWindow) fitFrameToWorkArea() {
	if w.parent.options.StartState != WindowStateNormal {
		return
	}
	width, height, frameWidth, frameHeight, workArea, ok := windowX11Frame(w.window)
	if !ok {
		return
	}
	fittedWidth, fittedHeight := fittedSize(width, height, frameWidth, frameHeight, workArea)
	if fittedWidth == width && fittedHeight == height {
		return
	}
	w.parent.applyFit(fittedWidth, fittedHeight)
	if w.parent.options.InitialPosition != WindowXY {
		left := (workArea.Width - (fittedWidth + frameWidth - width)) / 2
		top := (workArea.Height - (fittedHeight + frameHeight - height)) / 2
		w.move(workArea.X+left, workArea.Y+top)
	}
}
