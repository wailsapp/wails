//go:build darwin && !ios

package macos

import (
	"strconv"
	"strings"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/segmenter"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func textOffsets(t *fluidui.AccessibilityTextSnapshot, r textRange) (int, int, bool) {
	if t == nil || r.Location+r.Length < r.Location {
		return 0, 0, false
	}
	a, ok := runeOffset(t.Value, r.Location)
	b, ok2 := runeOffset(t.Value, r.Location+r.Length)
	return a, b, ok && ok2
}
func nativeAttributedText(self objc.ID, _ objc.SEL, r textRange) objc.ID {
	t := nativeText(self)
	start, end, ok := textOffsets(t, r)
	if !ok {
		return 0
	}
	result := objc.Send[objc.ID](objc.ID(objc.GetClass("NSMutableAttributedString")), sel("alloc"))
	result = objc.Send[objc.ID](result, sel("initWithString:"), nsString(string([]rune(t.Value)[start:end])))
	objc.Send[objc.ID](result, sel("autorelease"))
	for run := range t.Styles() {
		a, b := max(start, run.Start), min(end, run.End)
		if a >= b {
			continue
		}
		lo, hi := utf16Offset(t.Value, a)-r.Location, utf16Offset(t.Value, b)-r.Location
		rangeValue := textRange{lo, hi - lo}
		add := func(key string, value objc.ID) {
			if value != 0 {
				objc.Send[struct{}](result, sel("addAttribute:value:range:"), nsString(key), value, rangeValue)
			}
		}
		family := run.Attribute("family-name")
		size, _ := strconv.ParseFloat(run.Attribute("size"), 64)
		if family != "" || size > 0 || run.Attribute("weight") != "" || run.Attribute("style") != "" {
			if !finiteNumbers(size) || size <= 0 || size > 4096 {
				size = 14
			}
			font := objc.Send[objc.ID](objc.ID(objc.GetClass("NSFont")), sel("fontWithName:size:"), nsString(family), size)
			if font == 0 {
				font = objc.Send[objc.ID](objc.ID(objc.GetClass("NSFont")), sel("systemFontOfSize:"), size)
			}
			traits := uintptr(0)
			weight, _ := strconv.Atoi(run.Attribute("weight"))
			if weight >= 600 {
				traits |= 2
			}
			if run.Attribute("style") == "italic" || run.Attribute("style") == "oblique" {
				traits |= 1
			}
			if traits != 0 {
				manager := objc.Send[objc.ID](objc.ID(objc.GetClass("NSFontManager")), sel("sharedFontManager"))
				font = objc.Send[objc.ID](manager, sel("convertFont:toHaveTrait:"), font, traits)
			}
			dict := objc.Send[objc.ID](objc.ID(objc.GetClass("NSMutableDictionary")), sel("dictionary"))
			for key, selector := range map[string]string{"AXFontName": "fontName", "AXFontFamily": "familyName", "AXVisibleName": "displayName"} {
				value := objc.Send[objc.ID](font, sel(selector))
				if value != 0 {
					objc.Send[struct{}](dict, sel("setObject:forKey:"), value, nsString(key))
				}
			}
			objc.Send[struct{}](dict, sel("setObject:forKey:"), number(size), nsString("AXFontSize"))
			add("AXFont", dict)
		}
		if value := run.Attribute("underline"); value != "" {
			add("AXUnderline", number(boolNumber(value != "none")))
		}
		if value := run.Attribute("strikethrough"); value != "" {
			add("AXStrikethrough", number(boolNumber(value == "true")))
		}
		if parts := strings.Split(run.Attribute("fg-color"), ","); len(parts) == 3 {
			var rgb [3]float64
			valid := true
			for i, s := range parts {
				v, err := strconv.ParseFloat(s, 64)
				if err != nil || !finiteNumbers(v) || v < 0 || v > 255 {
					valid = false
				}
				rgb[i] = v / 255
			}
			if valid {
				color := objc.Send[objc.ID](objc.ID(objc.GetClass("NSColor")), sel("colorWithSRGBRed:green:blue:alpha:"), rgb[0], rgb[1], rgb[2], 1.)
				add("AXForegroundColor", objc.Send[objc.ID](color, sel("CGColor")))
			}
		}
	}
	return result
}
func nativeTextRangeForIndex(self objc.ID, _ objc.SEL, index uintptr) textRange {
	t := nativeText(self)
	if t == nil || index > utf16Offset(t.Value, t.Length()) {
		return textRange{Location: ^uintptr(0)}
	}
	position, ok := runeOffset(t.Value, index)
	if !ok && index > 0 {
		position, ok = runeOffset(t.Value, index-1)
	}
	if !ok {
		return textRange{Location: ^uintptr(0)}
	}
	if position == t.Length() {
		return textRange{Location: index}
	}
	var s segmenter.Segmenter
	s.Init([]rune(t.Value))
	clusters := s.GraphemeIterator()
	for clusters.Next() {
		g := clusters.Grapheme()
		if g.Offset <= position && position < g.Offset+len(g.Text) {
			a, b := utf16Offset(t.Value, g.Offset), utf16Offset(t.Value, g.Offset+len(g.Text))
			return textRange{a, b - a}
		}
	}
	return textRange{Location: ^uintptr(0)}
}
func nativeTextFrame(self objc.ID, _ objc.SEL, r textRange) rect {
	if !mainThread() {
		return rect{}
	}
	t := nativeText(self)
	start, end, ok := textOffsets(t, r)
	e := lookupElement(self)
	if !ok || e == nil {
		return rect{}
	}
	var bounds fluidui.Rect
	found := false
	for _, box := range t.Boxes {
		if box.End > start && box.Start < end || start == end && box.Start == start {
			if !found {
				bounds = box.Bounds
				found = true
			} else {
				x, y := min(bounds.X, box.Bounds.X), min(bounds.Y, box.Bounds.Y)
				bounds = fluidui.Rect{X: x, Y: y, W: max(bounds.X+bounds.W, box.Bounds.X+box.Bounds.W) - x, H: max(bounds.Y+bounds.H, box.Bounds.Y+box.Bounds.H) - y}
			}
		}
	}
	if !found {
		return rect{}
	}
	view := e.owner.native.view
	window := objc.Send[objc.ID](view, sel("window"))
	if window == 0 {
		return rect{}
	}
	vb := objc.Send[rect](view, sel("bounds"))
	x, y := vb.Origin.X+bounds.X, vb.Origin.Y+bounds.Y
	if !objc.Send[bool](view, sel("isFlipped")) {
		y = vb.Origin.Y + vb.Size.H - bounds.Y - bounds.H
	}
	local := objc.Send[rect](view, sel("convertRect:toView:"), rect{point{x, y}, size{bounds.W, bounds.H}}, objc.ID(0))
	return objc.Send[rect](window, sel("convertRectToScreen:"), local)
}
func nativeTextRangeForPosition(self objc.ID, _ objc.SEL, screen point) textRange {
	missing := textRange{Location: ^uintptr(0)}
	if !mainThread() {
		return missing
	}
	t := nativeText(self)
	e := lookupElement(self)
	if t == nil || e == nil {
		return missing
	}
	view := e.owner.native.view
	window := objc.Send[objc.ID](view, sel("window"))
	if window == 0 {
		return missing
	}
	local := objc.Send[point](window, sel("convertPointFromScreen:"), screen)
	local = objc.Send[point](view, sel("convertPoint:fromView:"), local, objc.ID(0))
	vb := objc.Send[rect](view, sel("bounds"))
	x, y := local.X-vb.Origin.X, local.Y-vb.Origin.Y
	if !objc.Send[bool](view, sel("isFlipped")) {
		y = vb.Size.H - y
	}
	if !e.state.Load().node.VisibleBounds.Contains(x, y) {
		return missing
	}
	for _, box := range t.Boxes {
		if box.Bounds.Contains(x, y) {
			return nativeTextRangeForIndex(self, 0, utf16Offset(t.Value, box.Start))
		}
	}
	return missing
}
func textRangeMethods() []objc.MethodDef {
	return []objc.MethodDef{
		{Cmd: sel("accessibilityAttributedStringForRange:"), Fn: nativeAttributedText},
		{Cmd: sel("accessibilityRangeForIndex:"), Fn: nativeTextRangeForIndex},
		{Cmd: sel("accessibilityRangeForPosition:"), Fn: nativeTextRangeForPosition},
		{Cmd: sel("accessibilityFrameForRange:"), Fn: nativeTextFrame},
	}
}
