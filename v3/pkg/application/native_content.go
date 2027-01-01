package application

// NativeContentOptions selects a native content view for a window. The host
// callback runs on the Wails main thread after native window configuration.
// It must return promptly. macOS hosts render on a worker; Linux GTK4 hosts
// render in the widget's frame callback with its GL context current.
//
// Experimental: part of FluidUI (WAILS_EXP_FLUIDUI); it may change.
type NativeContentOptions struct {
	Attach func(*WebviewWindow) error
	// Close cancels and joins rendering before calling done. It must never wait
	// synchronously on the main thread; the renderer may still dispatch to it.
	Close func(done func())
	Event func(*CustomEvent)
	// ContentSize is the size the content asks for, in logical pixels, for a window
	// that takes its size from its content. It runs on the main thread after Attach
	// and before the window is shown. A width or height of zero is free, and the other
	// holds still. Zero in the result means no natural size in that axis.
	ContentSize func(width, height int) (int, int)
	// Sized reports the size ContentSize led to, before the window is shown.
	Sized func(width, height int)
	// BeforeShow runs on the main thread just before the window is first ordered in,
	// with its size and look settled, for a host that can present a frame by then. The
	// system works out a window's shadow from what is in it, so a window that arrives
	// empty gets its shadow late, and that is seen as the window growing.
	BeforeShow func()
	// Edit runs a command from an Edit menu on whatever has focus in the content, and
	// reports whether anything took it. A window with content has no web page for
	// these to go to, so without Edit they do nothing. It may run on any goroutine.
	Edit func(EditAction) bool
}

// EditAction is a command of an Edit menu.
//
// Experimental: part of FluidUI (WAILS_EXP_FLUIDUI); it may change.
type EditAction int

const (
	EditCut EditAction = iota
	EditCopy
	EditPaste
	EditSelectAll
	EditUndo
	EditRedo
	EditDelete
)

// contentAxes says which sides of a window come from its content.
type contentAxes struct{ width, height bool }

// SizesToContent reports which sides of the window its content decides: what
// FluidUIWindowOptions.SizeToContent left open.
//
// Experimental: part of FluidUI (WAILS_EXP_FLUIDUI); it may change.
func (o WebviewWindowOptions) SizesToContent() (width, height bool) {
	return o.sizeToContent.width, o.sizeToContent.height
}

// contentSizer is a platform window that can be given an exact content size before it
// is shown.
type contentSizer interface {
	// contentChrome is what the window puts around its content, such as a title bar
	// or a menu bar, in logical pixels.
	contentChrome() (width, height int)
	// setContentSize sizes the content area, with no animation.
	setContentSize(width, height int)
}

// sizeToContent gives a window its size from what it shows. It runs after the content
// is attached and before the window is shown, on the main thread, so the first frame
// on screen is already the right size.
func (w *WebviewWindow) sizeToContent() {
	options := &w.options
	native := options.NativeContent
	sizer, ok := w.impl.(contentSizer)
	if native == nil || native.ContentSize == nil || !ok || !options.sizeToContent.width && !options.sizeToContent.height {
		return
	}
	chromeWidth, chromeHeight := sizer.contentChrome()
	area := Rect{}
	if screen, err := w.impl.getScreen(); err == nil && screen != nil {
		area = Rect{Width: screen.WorkArea.Width - chromeWidth, Height: screen.WorkArea.Height - chromeHeight}
	}
	width, height := options.FitContent(area, native.ContentSize)
	sizer.setContentSize(width, height)
	options.Width, options.Height = width, height
	if options.MinWidth > width || options.MinHeight > height {
		options.MinWidth, options.MinHeight = min(options.MinWidth, width), min(options.MinHeight, height)
		w.impl.setMinSize(options.MinWidth, options.MinHeight)
	}
	if options.InitialPosition != WindowXY {
		w.impl.center()
	}
	if native.Sized != nil {
		native.Sized(width, height)
	}
}

// FitContent is the size of a window's content, for a window that takes it from what
// it shows. measure is ContentSize. The width comes first, because height usually
// depends on it. A side with no natural size keeps what the options already have, which
// is the default size, or a view file's. area is the room on screen with the window's
// own frame taken off, and can be empty.
//
// Experimental: part of FluidUI (WAILS_EXP_FLUIDUI); it may change.
func (o WebviewWindowOptions) FitContent(area Rect, measure func(width, height int) (int, int)) (int, int) {
	width, height := o.Width, o.Height
	freeWidth, freeHeight := o.SizesToContent()
	if freeWidth {
		held := height
		if freeHeight {
			held = 0
		}
		natural, _ := measure(0, held)
		width = fitContent(natural, width, o.MinWidth, o.MaxWidth, area.Width)
	}
	if freeHeight {
		_, natural := measure(width, 0)
		height = fitContent(natural, height, o.MinHeight, o.MaxHeight, area.Height)
	}
	return width, height
}

// fitContent limits one side of a window. Room on screen comes last: a window with its
// controls past the edge of the screen is of no use, whatever its minimum.
func fitContent(natural, fallback, low, high, room int) int {
	if natural <= 0 {
		natural = fallback
	}
	if high > 0 {
		natural = min(natural, high)
	}
	natural = max(natural, low)
	if room > 0 {
		natural = min(natural, room)
	}
	return natural
}

// fitWorkArea keeps a window of native content inside the screen it is opening on. A
// window larger than that has its controls beyond the edge, with no way to reach them.
// It runs on the main thread, before the content is attached and the window shown.
func (w *WebviewWindow) fitWorkArea() {
	screen, err := w.impl.getScreen()
	if err != nil || screen == nil {
		return
	}
	options := &w.options
	frameWidth, frameHeight := w.impl.size()
	if frameWidth < options.Width || frameHeight < options.Height {
		return // not on screen yet, so there is nothing to compare
	}
	width, height := fittedSize(options.Width, options.Height, frameWidth, frameHeight, screen.WorkArea)
	if width == options.Width && height == options.Height {
		return
	}
	w.applyFit(width, height)
	if options.InitialPosition != WindowXY {
		w.impl.center()
	}
}

// applyFit makes width and height the window's size, and lowers a minimum that would
// not allow it.
func (w *WebviewWindow) applyFit(width, height int) {
	options := &w.options
	options.Width, options.Height = width, height
	if options.MinWidth > width || options.MinHeight > height {
		options.MinWidth, options.MinHeight = min(options.MinWidth, width), min(options.MinHeight, height)
		w.impl.setMinSize(options.MinWidth, options.MinHeight)
	}
	w.impl.setSize(width, height)
}

// fittedSize is the size that leaves a window, frame included, inside area. Width and
// height are what the options ask for, and the frame sizes what that comes to on screen.
func fittedSize(width, height, frameWidth, frameHeight int, area Rect) (int, int) {
	if area.Width <= 0 || area.Height <= 0 {
		return width, height
	}
	return width - max(0, frameWidth-area.Width), height - max(0, frameHeight-area.Height)
}
