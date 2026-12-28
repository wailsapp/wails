//go:build windows && amd64

package windows

import (
	"math"
	"strconv"
	"strings"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	win "golang.org/x/sys/windows"
)

func attributeKey(attribute uintptr) (string, string, bool) {
	switch attribute {
	case 40005:
		return "family-name", "", true
	case 40006:
		return "size", "", true
	case 40007:
		return "weight", "400", true
	case 40008:
		return "fg-color", "", true
	case 40014:
		return "style", "normal", true
	case 40026:
		return "strikethrough", "false", true
	case 40030:
		return "underline", "none", true
	}
	return "", "", false
}
func attributeQueryBounds(t fluidui.AccessibilityTextSnapshot, start, end int) (int, int) {
	if start == end && t.Length() > 0 {
		start = min(start, t.Length()-1)
		end = start + 1
	}
	return start, end
}
func matchesAttribute(attribute uintptr, value string, want variant) bool {
	switch attribute {
	case 40005:
		return want.kind == 8 && want.data[0] != 0 && value == win.UTF16PtrToString((*uint16)(unsafe.Pointer(want.data[0])))
	case 40006:
		n, err := strconv.ParseFloat(value, 64)
		return err == nil && want.kind == 5 && n == math.Float64frombits(uint64(want.data[0]))
	case 40007:
		n, err := strconv.Atoi(value)
		return err == nil && want.kind == 3 && int32(n) == int32(want.data[0])
	case 40008:
		if want.kind != 3 {
			return false
		}
		parts := strings.Split(value, ",")
		if len(parts) != 3 {
			return false
		}
		var rgb int32
		for i, s := range parts {
			c, err := strconv.Atoi(s)
			if err != nil || c < 0 || c > 255 {
				return false
			}
			rgb |= int32(c) << (8 * i)
		}
		return rgb == int32(want.data[0])
	case 40014:
		return want.kind == 11 && (value == "italic" || value == "oblique") == (int16(want.data[0]) != 0)
	case 40026, 40030:
		set := value == "true"
		if attribute == 40030 {
			set = value != "none" && value != ""
		}
		return want.kind == 3 && (set && int32(want.data[0]) == 1 || !set && int32(want.data[0]) == 0)
	}
	return false
}
func rangeFindAttribute(this, attribute, value, backward, out uintptr) uintptr {
	if out == 0 || value == 0 {
		return ePointer
	}
	*(*uintptr)(unsafe.Pointer(out)) = 0
	want := *(*variant)(unsafe.Pointer(value))
	expected := uint16(3)
	switch attribute {
	case 40005:
		expected = 8
	case 40006:
		expected = 5
	case 40014, 40015:
		expected = 11
	}
	if want.kind != expected {
		return eInvalidArg
	}
	key, fallback, supported := attributeKey(attribute)
	if attribute != 40015 && !supported {
		return uiaNotSupported
	}
	return withRange(this, func(r *textRange, t fluidui.AccessibilityTextSnapshot) uintptr {
		if attribute == 40015 {
			if want.kind != 11 {
				return eInvalidArg
			}
			if t.ReadOnly == (int16(want.data[0]) != 0) {
				*(*uintptr)(unsafe.Pointer(out)) = newTextRange(r.owner, r.start, r.end)
			}
			return sOK
		}
		start, end := -1, -1
		for run := range t.AttributeRanges(r.start, r.end, key, fallback) {
			if !matchesAttribute(attribute, run.Value, want) {
				if start >= 0 && backward == 0 {
					break
				}
				continue
			}
			if end == run.Start {
				end = run.End
			} else {
				start, end = run.Start, run.End
			}
		}
		if start >= 0 {
			*(*uintptr)(unsafe.Pointer(out)) = newTextRange(r.owner, start, end)
		}
		return sOK
	})
}
