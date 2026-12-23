package fluidui

import (
	"encoding/hex"
	"fmt"
	"image/color"
	"math"
	"strings"
)

// ColorPickerOptions configures a GPU-painted HSV picker. Alpha enables an
// opacity ramp and eight-digit hex values. Compact shows a swatch/hex field that
// opens the picker in a popover. OnChange reports live edits; OnCommit reports a
// completed pointer gesture, keyboard step, or valid hex edit. Pointer cancel
// restores the gesture's starting colour without committing it.
type ColorPickerOptions struct {
	Color              color.NRGBA
	Alpha, Compact     bool
	OnChange, OnCommit func(color.NRGBA)
}

// ColorPicker is renderer-independent state for one mounted picker. Widgets
// binds it to one UI tree. All methods and callbacks use that UI's goroutine.
type ColorPicker struct {
	options       ColorPickerOptions
	color         color.NRGBA
	hue, sat, val float64
	app           *UI
	id            string
	dragging      bool
	before        color.NRGBA
	beforeHSV     [3]float64
	hexEditing    string
	hexInvalid    bool
	committed     color.NRGBA
	bound         bool // changes are raised as events, for BindValue
}

// NewColorPicker is a hue, saturation and value picker with a hex field, starting
// at options.Color. Put it in a tree with Element, or with Widgets for AddTree,
// and read or set its colour with Color and SetColor.
func NewColorPicker(options ColorPickerOptions) *ColorPicker {
	p := &ColorPicker{options: options}
	p.SetColor(options.Color)
	return p
}

func (p *ColorPicker) Color() color.NRGBA { return p.color }

// SetColor updates the picker without invoking callbacks. Achromatic colours
// retain the last hue, so dragging through white or black does not reset it.
func (p *ColorPicker) SetColor(value color.NRGBA) {
	if !p.options.Alpha {
		value.A = 255
	}
	h, s, v := colorHSV(value)
	if s > 0 {
		p.hue = h
	}
	p.sat, p.val, p.color, p.committed = s, v, value, value
	p.syncHex()
}

func (p *ColorPicker) change(value color.NRGBA) {
	if value == p.color {
		return
	}
	p.color = value
	p.syncHex()
	if p.options.OnChange != nil {
		p.options.OnChange(value)
	}
	if p.bound {
		p.app.Dispatch(Event{Type: Change, ID: p.id, Value: FormatHexColor(value, p.options.Alpha)})
	}
}

func (p *ColorPicker) commit() {
	if p.color == p.committed {
		return
	}
	p.committed = p.color
	if p.options.OnCommit != nil {
		p.options.OnCommit(p.color)
	}
}

func (p *ColorPicker) syncHex() {
	if p.app == nil {
		return
	}
	for _, suffix := range []string{":hex", ":popup-hex"} {
		id := p.id + suffix
		if w := p.app.byID[id]; w != nil && id != p.hexEditing {
			w.Text = FormatHexColor(p.color, p.options.Alpha)
			w.Invalid = false
		}
	}
}

func (p *ColorPicker) pointer(field string, e PointerEvent) bool {
	switch e.Phase {
	case PointerPress:
		p.before, p.dragging = p.color, true
		p.beforeHSV = [3]float64{p.hue, p.sat, p.val}
	case PointerCancel:
		if p.dragging {
			p.dragging = false
			p.hue, p.sat, p.val = p.beforeHSV[0], p.beforeHSV[1], p.beforeHSV[2]
			p.change(p.before)
		}
		return true
	case PointerMove, PointerRelease:
		if !p.dragging {
			return true
		}
	}
	b := e.Bounds.Inset(5)
	x := clamp((e.X-b.X)/max(1, b.W), 0, 1)
	y := clamp((e.Y-b.Y)/max(1, b.H), 0, 1)
	switch field {
	case "sv":
		p.sat, p.val = x, 1-y
	case "hue":
		p.hue = x * 360
	case "alpha":
		p.change(color.NRGBA{R: p.color.R, G: p.color.G, B: p.color.B, A: uint8(math.Round(x * 255))})
	}
	if field != "alpha" {
		p.change(hsvColor(p.hue, p.sat, p.val, p.color.A))
	}
	if e.Phase == PointerRelease {
		p.dragging = false
		p.commit()
	}
	return true
}

func (p *ColorPicker) key(field string, key Key, mods Modifiers) bool {
	if mods.Control || mods.Meta || mods.Alt {
		return false
	}
	delta := .01
	if mods.Shift {
		delta = .1
	}
	if key == KeyLeft || key == KeyDown {
		delta = -delta
	}
	if key != KeyLeft && key != KeyRight && key != KeyUp && key != KeyDown && key != KeyHome && key != KeyEnd {
		return false
	}
	switch field {
	case "sv":
		if key == KeyUp || key == KeyDown {
			p.val = clamp(p.val+delta, 0, 1)
		} else {
			p.sat = colorKeyValue(p.sat, delta, key)
		}
	case "hue":
		p.hue = colorKeyValue(p.hue/360, delta, key) * 360
	case "alpha":
		a := uint8(math.Round(colorKeyValue(float64(p.color.A)/255, delta, key) * 255))
		p.change(color.NRGBA{R: p.color.R, G: p.color.G, B: p.color.B, A: a})
	}
	if field != "alpha" {
		p.change(hsvColor(p.hue, p.sat, p.val, p.color.A))
	}
	p.commit()
	return true
}

func colorKeyValue(value, delta float64, key Key) float64 {
	if key == KeyHome {
		return 0
	}
	if key == KeyEnd {
		return 1
	}
	return clamp(value+delta, 0, 1)
}

// ParseHexColor accepts RGB, RGBA, RRGGBB and RRGGBBAA, with an optional #.
func ParseHexColor(value string) (color.NRGBA, bool) {
	value = strings.TrimPrefix(strings.TrimSpace(value), "#")
	if len(value) == 3 || len(value) == 4 {
		var expanded strings.Builder
		for _, c := range value {
			expanded.WriteRune(c)
			expanded.WriteRune(c)
		}
		value = expanded.String()
	}
	if len(value) == 6 {
		value += "ff"
	}
	if len(value) != 8 {
		return color.NRGBA{}, false
	}
	bytes, err := hex.DecodeString(value)
	if err != nil {
		return color.NRGBA{}, false
	}
	return color.NRGBA{R: bytes[0], G: bytes[1], B: bytes[2], A: bytes[3]}, true
}

func FormatHexColor(value color.NRGBA, alpha bool) string {
	if alpha {
		return fmt.Sprintf("#%02x%02x%02x%02x", value.R, value.G, value.B, value.A)
	}
	return fmt.Sprintf("#%02x%02x%02x", value.R, value.G, value.B)
}

func colorHSV(c color.NRGBA) (h, s, v float64) {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	v = max(r, g, b)
	delta := v - min(r, g, b)
	if delta == 0 {
		return 0, 0, v
	}
	s = delta / v
	switch v {
	case r:
		h = math.Mod((g-b)/delta, 6)
	case g:
		h = (b-r)/delta + 2
	default:
		h = (r-g)/delta + 4
	}
	h = math.Mod(h*60+360, 360)
	return h, s, v
}

func hsvColor(h, s, v float64, alpha uint8) color.NRGBA {
	h = math.Mod(h+360, 360) / 60
	c := v * s
	x := c * (1 - math.Abs(math.Mod(h, 2)-1))
	m := v - c
	channels := [][3]float64{{c, x, 0}, {x, c, 0}, {0, c, x}, {0, x, c}, {x, 0, c}, {c, 0, x}}
	chosen := channels[int(h)%6]
	return color.NRGBA{R: uint8(math.Round((chosen[0] + m) * 255)), G: uint8(math.Round((chosen[1] + m) * 255)), B: uint8(math.Round((chosen[2] + m) * 255)), A: alpha}
}
