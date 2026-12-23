//go:build windows && amd64

package windows

import (
	"math"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	win "golang.org/x/sys/windows"
)

var (
	iidScroll         = win.GUID{Data1: 0xb38b8077, Data2: 0x1fc3, Data3: 0x42a5, Data4: [8]byte{0x8c, 0xae, 0xd4, 0x0c, 0x22, 0x15, 0x05, 0x5a}}
	iidScrollItem     = win.GUID{Data1: 0x2360c714, Data2: 0x4bf1, Data3: 0x4b26, Data4: [8]byte{0xba, 0x65, 0x9b, 0x21, 0x31, 0x61, 0x27, 0xeb}}
	scrollSetCallback uintptr
)

func scrollSetThunkAddress() uintptr

func scrollPercent(offset, limit float64) float64 {
	if limit <= 0 {
		return -1
	}
	return offset * 100 / limit
}
func scrollView(view, limit float64) float64 {
	if limit <= 0 {
		return 100
	}
	return view * 100 / (view + limit)
}
func comScroll(this, horizontal, vertical uintptr) uintptr {
	if horizontal > 4 || vertical > 4 {
		return eInvalidArg
	}
	return withElement(this, func(e *element, n fluidui.AccessibilityNode) uintptr {
		if n.Disabled {
			return uiaNotEnabled
		}
		if n.Scroll == nil {
			return uiaNotSupported
		}
		s := n.Scroll
		if horizontal != 2 && s.MaxX <= 0 || vertical != 2 && s.MaxY <= 0 {
			return uiaNotSupported
		}
		delta := func(amount uintptr, view float64) float64 {
			switch amount {
			case 0:
				return -.9 * view
			case 1:
				return -min(40, view*.1)
			case 3:
				return .9 * view
			case 4:
				return min(40, view*.1)
			}
			return 0
		}
		return queueCommand(e, fluidui.AccessibilityRequest{Action: fluidui.AccessibilityScrollBy, X: delta(horizontal, s.ViewWidth), Y: delta(vertical, s.ViewHeight)})
	})
}
func comScrollSet(this, horizontal, vertical uintptr) uintptr {
	x, y := math.Float64frombits(uint64(horizontal)), math.Float64frombits(uint64(vertical))
	if !finite(x, y) || x != -1 && (x < 0 || x > 100) || y != -1 && (y < 0 || y > 100) {
		return eInvalidArg
	}
	return withElement(this, func(e *element, n fluidui.AccessibilityNode) uintptr {
		if n.Disabled {
			return uiaNotEnabled
		}
		if n.Scroll == nil {
			return uiaNotSupported
		}
		s := n.Scroll
		if x != -1 && s.MaxX <= 0 || y != -1 && s.MaxY <= 0 {
			return uiaNotSupported
		}
		xOffset, yOffset := s.X, s.Y
		if x != -1 {
			xOffset = x * s.MaxX / 100
		}
		if y != -1 {
			yOffset = y * s.MaxY / 100
		}
		return queueCommand(e, fluidui.AccessibilityRequest{Action: fluidui.AccessibilitySetScroll, X: xOffset, Y: yOffset})
	})
}
func scrollMetric(this, out uintptr, index int) uintptr {
	if out == 0 {
		return ePointer
	}
	return withElement(this, func(_ *element, n fluidui.AccessibilityNode) uintptr {
		if n.Scroll == nil {
			return uiaNotSupported
		}
		s := n.Scroll
		values := [4]float64{scrollPercent(s.X, s.MaxX), scrollPercent(s.Y, s.MaxY), scrollView(s.ViewWidth, s.MaxX), scrollView(s.ViewHeight, s.MaxY)}
		if index < 4 {
			*(*float64)(unsafe.Pointer(out)) = values[index]
		} else {
			limit := s.MaxX
			if index == 5 {
				limit = s.MaxY
			}
			v := int32(0)
			if limit > 0 {
				v = 1
			}
			*(*int32)(unsafe.Pointer(out)) = v
		}
		return sOK
	})
}
func comScrollX(this, out uintptr) uintptr          { return scrollMetric(this, out, 0) }
func comScrollY(this, out uintptr) uintptr          { return scrollMetric(this, out, 1) }
func comScrollWidth(this, out uintptr) uintptr      { return scrollMetric(this, out, 2) }
func comScrollHeight(this, out uintptr) uintptr     { return scrollMetric(this, out, 3) }
func comScrollHorizontal(this, out uintptr) uintptr { return scrollMetric(this, out, 4) }
func comScrollVertical(this, out uintptr) uintptr   { return scrollMetric(this, out, 5) }
func comScrollItem(this uintptr) uintptr {
	return withElement(this, func(e *element, n fluidui.AccessibilityNode) uintptr {
		if n.Disabled {
			return uiaNotEnabled
		}
		start := 0
		if n.Text != nil {
			start = n.Text.Caret
		}
		return queueCommand(e, fluidui.AccessibilityRequest{Action: fluidui.AccessibilityScrollIntoView, Start: start})
	})
}
