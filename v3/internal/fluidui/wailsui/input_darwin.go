//go:build darwin && !ios

package wailsui

import (
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/objcblock"
	"github.com/wailsapp/wails/v3/pkg/events"
	"math"
	"sync"
	"unicode/utf16"
)

var contentClass objc.Class
var contentOnce sync.Once
var contentError error

func registerContentView() error {
	contentOnce.Do(func() {
		methods := []objc.MethodDef{
			{Cmd: sel("setFrameSize:"), Fn: func(self objc.ID, cmd objc.SEL, value size) {
				objc.SendSuper[struct{}](self, cmd, value)
				if s := viewSurface(self); s != nil {
					s.resized()
				}
			}},
			{Cmd: sel("viewDidChangeBackingProperties"), Fn: func(self objc.ID, cmd objc.SEL) {
				objc.SendSuper[struct{}](self, cmd)
				if s := viewSurface(self); s != nil {
					s.redraw = true
					s.schedule.wake()
				}
			}},
			{Cmd: sel("drawRect:"), Fn: func(self objc.ID, _ objc.SEL, _ rect) {
				if s := viewSurface(self); s != nil {
					s.redraw = true
					s.schedule.wake()
				}
			}},
			{Cmd: sel("fluiduiWake:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
				if s := viewSurface(self); s != nil {
					s.updateDisplayLink()
					s.redraw = true
					s.schedule.wake()
				}
			}},
			{Cmd: sel("fluiduiTick:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
				if s := viewSurface(self); s != nil {
					s.schedule.tick()
				}
			}},
			{Cmd: sel("accessibilityFocusedUIElement"), Fn: accessibilityFocusedUIElement},
			{Cmd: sel("isFlipped"), Fn: func(objc.ID, objc.SEL) bool { return true }},
			{Cmd: sel("acceptsFirstResponder"), Fn: func(objc.ID, objc.SEL) bool { return true }},
			{Cmd: sel("acceptsFirstMouse:"), Fn: func(objc.ID, objc.SEL, objc.ID) bool { return true }},
			{Cmd: sel("keyDown:"), Fn: keyDown}, {Cmd: sel("keyUp:"), Fn: keyUp},
			{Cmd: sel("flagsChanged:"), Fn: func(self objc.ID, _ objc.SEL, e objc.ID) {
				if s := viewSurface(self); s != nil {
					s.modifiers(e)
				}
			}},
			{Cmd: sel("scrollWheel:"), Fn: scrollWheel},
			{Cmd: sel("magnifyWithEvent:"), Fn: magnify},
			{Cmd: sel("draggingEntered:"), Fn: dragEntered},
			{Cmd: sel("draggingUpdated:"), Fn: dragOperation},
			{Cmd: sel("draggingExited:"), Fn: dragExited},
			{Cmd: sel("performDragOperation:"), Fn: performFileDrop},
			{Cmd: sel("insertText:replacementRange:"), Fn: func(self objc.ID, _ objc.SEL, v objc.ID, _ nsRange) {
				if s := viewSurface(self); s != nil {
					s.marked = ""
					text := nativeText(v)
					s.selection.commit(len(utf16.Encode([]rune(text))))
					s.enqueue(gpu.HostInput{Kind: "text", Text: text})
				}
			}},
			{Cmd: sel("setMarkedText:selectedRange:replacementRange:"), Fn: func(self objc.ID, _ objc.SEL, v objc.ID, selected nsRange, _ nsRange) {
				if s := viewSurface(self); s != nil {
					s.marked = nativeText(v)
					units := utf16.Encode([]rune(s.marked))
					s.selection.mark(len(units), selected.Location, selected.Length)
					start := min(selected.Location, uintptr(len(units)))
					end := min(start+min(selected.Length, uintptr(len(units))), uintptr(len(units)))
					s.enqueue(gpu.HostInput{Kind: "composition", Text: s.marked, SelectionStart: len(string(utf16.Decode(units[:start]))), SelectionEnd: len(string(utf16.Decode(units[:end])))})
				}
			}},
			{Cmd: sel("unmarkText"), Fn: func(self objc.ID, _ objc.SEL) {
				if s := viewSurface(self); s != nil {
					s.marked = ""
					s.selection.unmark()
					s.enqueue(gpu.HostInput{Kind: "composition"})
				}
			}},
			{Cmd: sel("hasMarkedText"), Fn: func(self objc.ID, _ objc.SEL) bool { s := viewSurface(self); return s != nil && s.marked != "" }},
			{Cmd: sel("markedRange"), Fn: func(self objc.ID, _ objc.SEL) nsRange {
				if s := viewSurface(self); s != nil && s.marked != "" {
					if s.selection.active {
						return nsRange{uintptr(s.selection.caret), uintptr(s.selection.marked)}
					}
					return nsRange{0, uintptr(len(utf16.Encode([]rune(s.marked))))}
				}
				return nsRange{uintptr(math.MaxInt), 0}
			}},
			{Cmd: sel("selectedRange"), Fn: func(self objc.ID, _ objc.SEL) nsRange {
				if s := viewSurface(self); s != nil && s.selection.active {
					return nsRange{uintptr(s.selection.start), uintptr(s.selection.length)}
				}
				return nsRange{uintptr(math.MaxInt), 0}
			}},
			{Cmd: sel("validAttributesForMarkedText"), Fn: func(objc.ID, objc.SEL) objc.ID {
				return objc.Send[objc.ID](objc.ID(objc.GetClass("NSArray")), sel("array"))
			}},
			{Cmd: sel("attributedSubstringForProposedRange:actualRange:"), Fn: func(objc.ID, objc.SEL, nsRange, uintptr) objc.ID { return 0 }},
			{Cmd: sel("characterIndexForPoint:"), Fn: func(objc.ID, objc.SEL, point) uintptr { return 0 }},
			{Cmd: sel("firstRectForCharacterRange:actualRange:"), Fn: func(self objc.ID, _ objc.SEL, _ nsRange, _ uintptr) rect {
				if s := viewSurface(self); s != nil {
					bounds := objc.Send[rect](s.view, sel("convertRect:toView:"), s.caret, objc.ID(0))
					return objc.Send[rect](s.native, sel("convertRectToScreen:"), bounds)
				}
				return rect{}
			}},
			{Cmd: sel("doCommandBySelector:"), Fn: func(objc.ID, objc.SEL, objc.SEL) {}},
		}
		methods = append(methods, editCommandMethods()...)
		for _, name := range []string{"mouseMoved:", "mouseDragged:", "rightMouseDragged:", "otherMouseDragged:"} {
			methods = append(methods, objc.MethodDef{Cmd: sel(name), Fn: func(self objc.ID, _ objc.SEL, e objc.ID) {
				if s := viewSurface(self); s != nil {
					p := objc.Send[point](e, sel("locationInWindow"))
					screen := objc.Send[point](s.native, sel("convertPointToScreen:"), p)
					p = objc.Send[point](s.view, sel("convertPoint:fromView:"), p, objc.ID(0))
					if !s.dragMotion(p.X, p.Y, screen.X, screen.Y) {
						s.pointer(e)
					}
				}
			}})
		}
		for _, button := range []struct {
			name string
			key  int
			down bool
		}{{"mouseDown:", 0, true}, {"mouseUp:", 0, false}, {"rightMouseDown:", 2, true}, {"rightMouseUp:", 2, false}, {"otherMouseDown:", 1, true}, {"otherMouseUp:", 1, false}} {
			b := button
			methods = append(methods, objc.MethodDef{Cmd: sel(b.name), Fn: func(self objc.ID, _ objc.SEL, e objc.ID) {
				if s := viewSurface(self); s != nil {
					p := objc.Send[point](e, sel("locationInWindow"))
					p = objc.Send[point](s.view, sel("convertPoint:fromView:"), p, objc.ID(0))
					if b.key == 0 {
						if b.down {
							s.dragPress(p.X, p.Y)
						} else if s.dragRelease(false) {
							return
						}
						if b.down {
							if c := s.session.WindowChrome; c != nil && c.Drag != nil && c.Drag(p.X, p.Y) {
								s.dragRelease(true)
								if objc.Send[int](e, sel("clickCount")) == 2 {
									s.titleBarDoubleClick()
								} else {
									objc.Send[struct{}](s.native, sel("performWindowDragWithEvent:"), e)
								}
								return
							}
						}
					}
					s.pointer(e)
					s.modifiers(e)
					s.enqueue(gpu.HostInput{Kind: "button", Key: b.key, Down: b.down})
				}
			}})
		}
		contentClass, contentError = objc.RegisterClass("FluidUIWailsContentView", objc.GetClass("NSView"), []*objc.Protocol{objc.GetProtocol("NSTextInputClient")}, nil, methods)
	})
	return contentError
}

// titleBarDoubleClick does what the person chose in System Settings for a title bar.
func (s *surface) titleBarDoubleClick() {
	defaults := objc.Send[objc.ID](objc.ID(objc.GetClass("NSUserDefaults")), sel("standardUserDefaults"))
	key := objc.Send[objc.ID](objc.ID(objc.GetClass("NSString")), sel("stringWithUTF8String:"), "AppleActionOnDoubleClick")
	action := ""
	if value := objc.Send[objc.ID](defaults, sel("stringForKey:"), key); value != 0 {
		action = nativeText(value)
	}
	switch action {
	case "Minimize":
		go s.window.Minimise()
	case "None":
	default:
		go s.window.ToggleMaximise()
	}
}

// dragEntered accepts a drag of files as a copy and emits WindowFileDraggingEntered.
func dragEntered(self objc.ID, _ objc.SEL, _ objc.ID) uintptr {
	if s := viewSurface(self); s != nil && s.window != nil {
		s.window.HandleWindowEvent(uint(events.Mac.WindowFileDraggingEntered))
	}
	return 1
}

// dragExited emits WindowFileDraggingExited when a file drag leaves the view.
func dragExited(self objc.ID, _ objc.SEL, _ objc.ID) {
	if s := viewSurface(self); s != nil && s.window != nil {
		s.window.HandleWindowEvent(uint(events.Mac.WindowFileDraggingExited))
	}
}

// dragOperation accepts a drag of files as a copy. Nothing else is registered for.
func dragOperation(objc.ID, objc.SEL, objc.ID) uintptr { return 1 }

// performFileDrop reads the paths of a drop from the file manager.
func performFileDrop(self objc.ID, _ objc.SEL, info objc.ID) bool {
	s := viewSurface(self)
	if s == nil || s.session.DropFiles == nil {
		return false
	}
	board := objc.Send[objc.ID](info, sel("draggingPasteboard"))
	classes := objc.Send[objc.ID](objc.ID(objc.GetClass("NSArray")), sel("arrayWithObject:"), objc.ID(objc.GetClass("NSURL")))
	urls := objc.Send[objc.ID](board, sel("readObjectsForClasses:options:"), classes, objc.ID(0))
	var paths []string
	for i := range objc.Send[uintptr](urls, sel("count")) {
		url := objc.Send[objc.ID](urls, sel("objectAtIndex:"), i)
		if objc.Send[bool](url, sel("isFileURL")) {
			paths = append(paths, nativeText(objc.Send[objc.ID](url, sel("path"))))
		}
	}
	if len(paths) == 0 {
		return false
	}
	if s.window != nil {
		s.window.HandleWindowEvent(uint(events.Mac.WindowFileDraggingPerformed))
	}
	at := objc.Send[point](s.view, sel("convertPoint:fromView:"), objc.Send[point](info, sel("draggingLocation")), objc.ID(0))
	s.session.DropFiles(paths, at.X, at.Y)
	return true
}

// acceptFileDrops listens for the file URLs a file manager drags.
func (s *surface) acceptFileDrops() {
	kind := objc.Send[objc.ID](objc.ID(objc.GetClass("NSString")), sel("stringWithUTF8String:"), "public.file-url")
	kinds := objc.Send[objc.ID](objc.ID(objc.GetClass("NSArray")), sel("arrayWithObject:"), kind)
	objc.Send[struct{}](s.view, sel("registerForDraggedTypes:"), kinds)
}

func scrollWheel(self objc.ID, _ objc.SEL, e objc.ID) {
	s := viewSurface(self)
	if s == nil {
		return
	}
	s.pointer(e)
	x := objc.Send[float64](e, sel("scrollingDeltaX"))
	y := objc.Send[float64](e, sel("scrollingDeltaY"))
	s.enqueue(gpu.HostInput{Kind: "scroll", Scroll: gpu.ScrollEvent{
		DeltaX: x, DeltaY: y, Precise: objc.Send[bool](e, sel("hasPreciseScrollingDeltas")),
		Timestamp: objc.Send[float64](e, sel("timestamp")), Phase: objc.Send[uintptr](e, sel("phase")),
		MomentumPhase: objc.Send[uintptr](e, sel("momentumPhase")),
	}})
}

// magnify is a pinch on a trackpad, which has no wheel form on macOS.
func magnify(self objc.ID, _ objc.SEL, e objc.ID) {
	s := viewSurface(self)
	if s == nil {
		return
	}
	s.pointer(e)
	s.enqueue(gpu.HostInput{Kind: "scroll", Scroll: gpu.ScrollEvent{
		Magnify: objc.Send[float64](e, sel("magnification")), Timestamp: objc.Send[float64](e, sel("timestamp")),
	}})
}

func keyDown(self objc.ID, _ objc.SEL, e objc.ID) {
	s := viewSurface(self)
	if s == nil {
		return
	}
	if objc.Send[uint16](e, sel("keyCode")) == 53 && s.dragRelease(true) {
		return
	}
	s.modifiers(e)
	if key, ok := macKeys[objc.Send[uint16](e, sel("keyCode"))]; ok {
		s.enqueue(gpu.HostInput{Kind: "key", Key: int(key), Down: true})
	}
	if objc.Send[uintptr](e, sel("modifierFlags"))&(1<<20) == 0 {
		a := objc.Send[objc.ID](objc.ID(objc.GetClass("NSArray")), sel("arrayWithObject:"), e)
		objc.Send[struct{}](self, sel("interpretKeyEvents:"), a)
	}
}
const (
	nsEventMaskKeyUp           uintptr = 1 << 11
	nsEventModifierFlagCommand uintptr = 1 << 20
)

func keyUp(self objc.ID, _ objc.SEL, e objc.ID) {
	if s := viewSurface(self); s != nil {
		s.handleKeyUp(e)
	}
}

func (s *surface) handleKeyUp(e objc.ID) {
	if key, ok := macKeys[objc.Send[uint16](e, sel("keyCode"))]; ok {
		s.enqueue(gpu.HostInput{Kind: "key", Key: int(key)})
	}
	s.modifiers(e)
}

// installCommandKeyUpMonitor works around AppKit not forwarding keyUp: to the
// window while the Command modifier is held. Without this, keys pressed with
// Command stay stuck down and FluidUI's key repeat never stops.
func (s *surface) installCommandKeyUpMonitor() {
	if s.keyUpMonitor != 0 {
		return
	}
	block := objcblock.New(func(_ objc.Block, event objc.ID) objc.ID {
		if event != 0 && objc.Send[uintptr](event, sel("modifierFlags"))&nsEventModifierFlagCommand != 0 {
			if s.matchesCommandKeyUpWindow(event) {
				s.handleKeyUp(event)
			}
		}
		return event
	})
	defer block.Release()
	s.keyUpMonitor = objc.Send[objc.ID](
		objc.ID(objc.GetClass("NSEvent")),
		sel("addLocalMonitorForEventsMatchingMask:handler:"),
		nsEventMaskKeyUp,
		block,
	)
}

func (s *surface) matchesCommandKeyUpWindow(event objc.ID) bool {
	if s.closed || s.native == 0 {
		return false
	}
	if w := objc.Send[objc.ID](event, sel("window")); w == s.native {
		return true
	}
	app := objc.Send[objc.ID](objc.ID(objc.GetClass("NSApplication")), sel("sharedApplication"))
	return app != 0 && objc.Send[objc.ID](app, sel("keyWindow")) == s.native
}
func (s *surface) modifiers(e objc.ID) {
	flags := objc.Send[uintptr](e, sel("modifierFlags"))
	for _, m := range []struct {
		mask uintptr
		key  gpu.Key
	}{{1 << 17, gpu.KeyShiftLeft}, {1 << 18, gpu.KeyControlLeft}, {1 << 19, gpu.KeyAltLeft}, {1 << 20, gpu.KeyMetaLeft}} {
		s.enqueue(gpu.HostInput{Kind: "key", Key: int(m.key), Down: flags&m.mask != 0})
	}
}

var macKeys = map[uint16]gpu.Key{
	18: gpu.KeyDigit1, 19: gpu.KeyDigit2, 20: gpu.KeyDigit3, 21: gpu.KeyDigit4, 23: gpu.KeyDigit5, 22: gpu.KeyDigit6, 26: gpu.KeyDigit7, 28: gpu.KeyDigit8, 25: gpu.KeyDigit9, 29: gpu.KeyDigit0,
	24: gpu.KeyEqual, 27: gpu.KeyMinus, 30: gpu.KeyBracketRight, 33: gpu.KeyBracketLeft, 39: gpu.KeyQuote, 41: gpu.KeySemicolon, 42: gpu.KeyBackslash, 43: gpu.KeyComma, 44: gpu.KeySlash, 47: gpu.KeyPeriod, 50: gpu.KeyBackquote,
	122: gpu.KeyF1, 120: gpu.KeyF2, 99: gpu.KeyF3, 118: gpu.KeyF4, 96: gpu.KeyF5, 97: gpu.KeyF6, 98: gpu.KeyF7, 100: gpu.KeyF8, 101: gpu.KeyF9, 103: gpu.KeyF11, 111: gpu.KeyF12,
	82: gpu.KeyNumpad0, 83: gpu.KeyNumpad1, 84: gpu.KeyNumpad2, 85: gpu.KeyNumpad3, 86: gpu.KeyNumpad4, 87: gpu.KeyNumpad5, 88: gpu.KeyNumpad6, 89: gpu.KeyNumpad7, 91: gpu.KeyNumpad8, 92: gpu.KeyNumpad9, 65: gpu.KeyNumpadDecimal, 67: gpu.KeyNumpadMultiply, 69: gpu.KeyNumpadAdd, 75: gpu.KeyNumpadDivide, 76: gpu.KeyNumpadEnter, 78: gpu.KeyNumpadSubtract, 81: gpu.KeyNumpadEqual,

	0: gpu.KeyA, 1: gpu.KeyS, 2: gpu.KeyD, 3: gpu.KeyF, 4: gpu.KeyH, 5: gpu.KeyG, 6: gpu.KeyZ, 7: gpu.KeyX, 8: gpu.KeyC, 9: gpu.KeyV, 11: gpu.KeyB,
	12: gpu.KeyQ, 13: gpu.KeyW, 14: gpu.KeyE, 15: gpu.KeyR, 16: gpu.KeyY, 17: gpu.KeyT, 31: gpu.KeyO, 32: gpu.KeyU, 34: gpu.KeyI, 35: gpu.KeyP, 37: gpu.KeyL, 38: gpu.KeyJ, 40: gpu.KeyK, 45: gpu.KeyN, 46: gpu.KeyM,
	36: gpu.KeyEnter, 48: gpu.KeyTab, 49: gpu.KeySpace, 51: gpu.KeyBackspace, 53: gpu.KeyEscape, 117: gpu.KeyDelete, 115: gpu.KeyHome, 119: gpu.KeyEnd, 116: gpu.KeyPageUp, 121: gpu.KeyPageDown, 109: gpu.KeyF10, 123: gpu.KeyArrowLeft, 124: gpu.KeyArrowRight, 125: gpu.KeyArrowDown, 126: gpu.KeyArrowUp,
}

func desktopDragTarget(x, y float64) (*surface, float64, float64) {
	app := objc.Send[objc.ID](objc.ID(objc.GetClass("NSApplication")), sel("sharedApplication"))
	number := objc.Send[int64](objc.ID(objc.GetClass("NSWindow")), sel("windowNumberAtPoint:belowWindowWithWindowNumber:"), point{x, y}, int64(0))
	window := objc.Send[objc.ID](app, sel("windowWithWindowNumber:"), number)
	if window == 0 {
		return nil, 0, 0
	}
	view := objc.Send[objc.ID](window, sel("contentView"))
	target := viewSurface(view)
	if target == nil {
		return nil, 0, 0
	}
	p := objc.Send[point](window, sel("convertPointFromScreen:"), point{x, y})
	p = objc.Send[point](view, sel("convertPoint:fromView:"), p, objc.ID(0))
	return target, p.X, p.Y
}
