//go:build windows && !server

package wailsui

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"golang.org/x/sys/windows"
	"unicode/utf16"
	"unsafe"
)

var imm32 = windows.NewLazySystemDLL("imm32.dll")

func (s *surface) pointer(x, y int32) {
	scale := s.metrics().Scale
	s.input = append(s.input, gpu.HostInput{Kind: "pointer", X: float64(x) / scale, Y: float64(y) / scale})
}

func (s *surface) inputMessage(msg uint32, w, l uintptr) bool {
	before := len(s.input)
	defer func() {
		if len(s.input) != before {
			s.schedule.wake()
		}
	}()
	switch msg {
	case 0x84: // WM_NCHITTEST: handled by the subclass, which returns a hit code.
		return false
	case 0x20: // WM_SETCURSOR
		if s.drag.token != "" {
			if s.drag.accepted || s.drag.target == nil {
				s.SetCursorShape(int(gpu.CursorShapeMove))
			} else {
				s.SetCursorShape(int(gpu.CursorShapeNotAllowed))
			}
			return true
		}
		if uint16(l) != 1 {
			return false
		} // Preserve Windows non-client resize cursors.
		s.SetCursorShape(s.cursor)
		return true
	case 0x200: // WM_MOUSEMOVE
		x, y := int32(int16(l)), int32(int16(l>>16))
		point := nativePoint{x, y}
		hostUser32.NewProc("ClientToScreen").Call(s.hwnd, uintptr(unsafe.Pointer(&point)))
		scale := s.metrics().Scale
		if s.dragMotion(float64(x)/scale, float64(y)/scale, float64(point.X), float64(point.Y)) {
			return true
		}
		s.pointer(x, y)
	case 0x201, 0x202, 0x204, 0x205, 0x207, 0x208, 0x20b, 0x20c:
		s.pointer(int32(int16(l)), int32(int16(l>>16)))
		button, down := 0, msg == 0x201 || msg == 0x204 || msg == 0x207 || msg == 0x20b
		switch msg {
		case 0x204, 0x205:
			button = 2
		case 0x207, 0x208:
			button = 1
		case 0x20b, 0x20c:
			button = 3 + int((w>>16)-1)
		}
		if button == 0 {
			scale := s.metrics().Scale
			if down {
				s.dragPress(float64(int16(l))/scale, float64(int16(l>>16))/scale)
			} else if s.dragRelease(false) {
				hostUser32.NewProc("ReleaseCapture").Call()
				return true
			}
		}
		if down {
			hostUser32.NewProc("SetFocus").Call(s.hwnd)
			hostUser32.NewProc("SetCapture").Call(s.hwnd)
		} else {
			hostUser32.NewProc("ReleaseCapture").Call()
		}
		s.input = append(s.input, gpu.HostInput{Kind: "button", Key: button, Down: down})
	case 0x20a, 0x20e: // wheel positions are screen coordinates
		p := nativePoint{int32(int16(l)), int32(int16(l >> 16))}
		hostUser32.NewProc("ScreenToClient").Call(s.hwnd, uintptr(unsafe.Pointer(&p)))
		s.pointer(p.X, p.Y)
		e := gpu.HostInput{Kind: "scroll"}
		if msg == 0x20a {
			e.Scroll.DeltaY = float64(int16(w>>16)) / 120
		} else {
			e.Scroll.DeltaX = -float64(int16(w>>16)) / 120
		}
		s.input = append(s.input, e)
	case 0x215: // WM_CAPTURECHANGED
		if s.drag.token != "" {
			s.dragRelease(true)
		}
		return false
	case 0x100, 0x101, 0x104, 0x105:
		if w == 0x1b && (msg == 0x100 || msg == 0x104) && s.dragRelease(true) {
			hostUser32.NewProc("ReleaseCapture").Call()
			return true
		}
		key, ok := windowsKey(uint32(w), l)
		if !ok {
			return false
		}
		s.input = append(s.input, gpu.HostInput{Kind: "key", Key: int(key), Down: msg == 0x100 || msg == 0x104})
		// Let Windows retain Alt+F4 and native system-menu behaviour.
		return msg != 0x104 && msg != 0x105
	case 0x102: // WM_CHAR carries UTF-16, not Unicode scalar values.
		u := uint16(w)
		if u >= 0xd800 && u <= 0xdbff {
			s.highSurrogate = u
			return true
		}
		r := rune(u)
		if u >= 0xdc00 && u <= 0xdfff && s.highSurrogate != 0 {
			r = utf16.DecodeRune(rune(s.highSurrogate), r)
		}
		s.highSurrogate = 0
		if r >= 32 && r != 127 {
			s.input = append(s.input, gpu.HostInput{Kind: "text", Text: string(r)})
		}
	case 0x10d:
		s.composing = true // WM_IME_STARTCOMPOSITION
	case 0x10e:
		s.composing = false
		s.input = append(s.input, gpu.HostInput{Kind: "composition"})
	case 0x10f:
		context, _, _ := imm32.NewProc("ImmGetContext").Call(s.hwnd)
		if context == 0 {
			return false
		}
		defer imm32.NewProc("ImmReleaseContext").Call(s.hwnd, context)
		if l&0x800 != 0 {
			s.input = append(s.input, gpu.HostInput{Kind: "text", Text: compositionString(context, 0x800)})
		}
		if l&8 != 0 {
			text := compositionString(context, 8)
			caret, _, _ := imm32.NewProc("ImmGetCompositionStringW").Call(context, 0x80, 0, 0)
			units := utf16.Encode([]rune(text))
			n := min(len(units), int(caret))
			if n < 0 {
				n = 0
			}
			offset := len(string(utf16.Decode(units[:n])))
			s.input = append(s.input, gpu.HostInput{Kind: "composition", Text: text, SelectionStart: offset, SelectionEnd: offset})
		}
		return true // Prevent DefWindowProc from generating duplicate committed chars.
	case 0x286:
		return true // WM_IME_CHAR already delivered by GCS_RESULTSTR.
	case 0x8: // focus loss cancels captures and pending surrogate halves
		s.highSurrogate = 0
		s.input = append(s.input, gpu.HostInput{Kind: "focus-lost"})
		return false
	default:
		return false
	}
	return true
}

func compositionString(context, kind uintptr) string {
	proc := imm32.NewProc("ImmGetCompositionStringW")
	n, _, _ := proc.Call(context, kind, 0, 0)
	if int32(n) <= 0 || n > 1<<20 {
		return ""
	}
	buf := make([]uint16, n/2)
	proc.Call(context, kind, uintptr(unsafe.Pointer(&buf[0])), n)
	return string(utf16.Decode(buf))
}

func (s *surface) SetTextInputCaret(x, y, width, height int) {
	context, _, _ := imm32.NewProc("ImmGetContext").Call(s.hwnd)
	if context == 0 {
		return
	}
	defer imm32.NewProc("ImmReleaseContext").Call(s.hwnd, context)
	form := struct {
		Index, Style uint32
		Position     nativePoint
		Area         nativeRect
	}{Style: 0x80, Position: nativePoint{int32(x), int32(y + height)}, Area: nativeRect{int32(x), int32(y), int32(x + width), int32(y + height)}}
	imm32.NewProc("ImmSetCandidateWindow").Call(context, uintptr(unsafe.Pointer(&form)))
}
func (s *surface) ResetTextInput() {
	context, _, _ := imm32.NewProc("ImmGetContext").Call(s.hwnd)
	if context == 0 {
		return
	}
	imm32.NewProc("ImmNotifyIME").Call(context, 0x15, 4, 0)
	imm32.NewProc("ImmReleaseContext").Call(s.hwnd, context)
}

func windowsKey(v uint32, l uintptr) (gpu.Key, bool) {
	if v >= 'A' && v <= 'Z' {
		return gpu.KeyA + gpu.Key(v-'A'), true
	}
	if v >= '0' && v <= '9' {
		return gpu.KeyDigit0 + gpu.Key(v-'0'), true
	}
	if v >= 0x70 && v <= 0x87 {
		return gpu.KeyF1 + gpu.Key(v-0x70), true
	}
	if v >= 0x60 && v <= 0x69 {
		return gpu.KeyNumpad0 + gpu.Key(v-0x60), true
	}
	extended := l&(1<<24) != 0
	switch v {
	case 0x10:
		if l>>16&0xff == 0x36 {
			return gpu.KeyShiftRight, true
		}
		return gpu.KeyShiftLeft, true
	case 0x11:
		if extended {
			return gpu.KeyControlRight, true
		}
		return gpu.KeyControlLeft, true
	case 0x12:
		if extended {
			return gpu.KeyAltRight, true
		}
		return gpu.KeyAltLeft, true
	case 0x0d:
		if extended {
			return gpu.KeyNumpadEnter, true
		}
		return gpu.KeyEnter, true
	}
	key, ok := windowsKeys[v]
	return key, ok
}

var windowsKeys = map[uint32]gpu.Key{
	8: gpu.KeyBackspace, 9: gpu.KeyTab, 0x1b: gpu.KeyEscape, 0x20: gpu.KeySpace,
	0x21: gpu.KeyPageUp, 0x22: gpu.KeyPageDown, 0x23: gpu.KeyEnd, 0x24: gpu.KeyHome,
	0x25: gpu.KeyArrowLeft, 0x26: gpu.KeyArrowUp, 0x27: gpu.KeyArrowRight, 0x28: gpu.KeyArrowDown,
	0x2d: gpu.KeyInsert, 0x2e: gpu.KeyDelete, 0x5b: gpu.KeyMetaLeft, 0x5c: gpu.KeyMetaRight,
	0xba: gpu.KeySemicolon, 0xbb: gpu.KeyEqual, 0xbc: gpu.KeyComma, 0xbd: gpu.KeyMinus,
	0xbe: gpu.KeyPeriod, 0xbf: gpu.KeySlash, 0xc0: gpu.KeyBackquote, 0xdb: gpu.KeyBracketLeft,
	0xdc: gpu.KeyBackslash, 0xdd: gpu.KeyBracketRight, 0xde: gpu.KeyQuote,
	0x6a: gpu.KeyNumpadMultiply, 0x6b: gpu.KeyNumpadAdd, 0x6d: gpu.KeyNumpadSubtract,
	0x6e: gpu.KeyNumpadDecimal, 0x6f: gpu.KeyNumpadDivide,
}

func (s *surface) enqueue(e gpu.HostInput) { s.input = append(s.input, e); s.schedule.wake() }
func desktopDragTarget(x, y float64) (*surface, float64, float64) {
	point := nativePoint{int32(x), int32(y)}
	packed := uintptr(uint32(point.X)) | uintptr(uint32(point.Y))<<32
	hwnd, _, _ := hostUser32.NewProc("WindowFromPoint").Call(packed)
	hwnd, _, _ = hostUser32.NewProc("GetAncestor").Call(hwnd, 2)
	found, ok := windowsSurfaces.Load(hwnd)
	if !ok {
		return nil, 0, 0
	}
	hostUser32.NewProc("ScreenToClient").Call(hwnd, uintptr(unsafe.Pointer(&point)))
	target := found.(*surface)
	scale := target.metrics().Scale
	return target, float64(point.X) / scale, float64(point.Y) / scale
}

func (s *surface) chromeHitTest(l uintptr) (uintptr, bool) {
	c := s.session.WindowChrome
	if c == nil {
		return 0, false
	}
	frameless := c.Frameless != nil && c.Frameless()
	p := nativePoint{int32(int16(l)), int32(int16(l >> 16))}
	hostUser32.NewProc("ScreenToClient").Call(s.hwnd, uintptr(unsafe.Pointer(&p)))
	m := s.metrics()
	x, y := float64(p.X)/m.Scale, float64(p.Y)/m.Scale
	if s.options.Window.Windows.WindowMaskDraggable {
		return 2, true
	}
	if frameless && !s.window.IsMaximised() && !s.window.IsFullscreen() {
		left, right, top, bottom := x < 6, x >= float64(m.Width)-6, y < 6, y >= float64(m.Height)-6
		switch {
		case top && left:
			return 13, true
		case top && right:
			return 14, true
		case bottom && left:
			return 16, true
		case bottom && right:
			return 17, true
		case left:
			return 10, true
		case right:
			return 11, true
		case top:
			return 12, true
		case bottom:
			return 15, true
		}
	}
	if c.Drag != nil && c.Drag(x, y) {
		return 2, true
	}
	if frameless {
		return 1, true
	}
	return 0, false
}
