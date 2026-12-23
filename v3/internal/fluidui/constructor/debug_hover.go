package constructor

import (
	"strings"
	"time"
	"unicode"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Resting the pointer on a name in the editor while paused shows its value there, as
// GoLand does: the name and any selectors before it, such as p.Name, worked out in
// the frame shown.
const (
	codeHoverValue = "code:hover-value"
	hoverRest      = 350 * time.Millisecond
)

type hoverState struct {
	expression string    // what the pointer is on
	since      time.Time // since when
	shown      string    // the expression the card shows
	value      DebugVariable
	err        string
	asked      map[string]bool // expressions asked about at this stop
	answers    map[string]watchValue
	x, y       float64
}

// tickHover follows the pointer over the editor while the app is paused.
func (d *debugState) tickHover(now time.Time) bool {
	e := d.e
	h := &d.hover
	card := e.widgets[codeHoverValue]
	if card == nil {
		return false
	}
	hide := func() bool {
		changed := !card.Hidden
		card.Hidden, h.shown = true, ""
		return changed
	}
	if !d.paused || !e.settings.HoverValues || d.debugger == nil || e.code.panel == nil || e.code.panel.plain || e.UI.Hovered() != codeSource {
		h.expression = ""
		return hide()
	}
	x, y := e.UI.PointerPosition()
	offset, over := e.UI.TextOffsetAt(codeSource, x, y)
	expression := ""
	if over {
		expression = expressionAt([]rune(e.widgets[codeSource].Text), offset)
	}
	if expression != h.expression {
		h.expression, h.since = expression, now
		return hide()
	}
	if expression == "" || now.Sub(h.since) < hoverRest {
		return false
	}
	if h.answers == nil {
		h.answers, h.asked = map[string]watchValue{}, map[string]bool{}
	}
	answer, known := h.answers[expression]
	if !known {
		if !h.asked[expression] && d.frame < len(d.frames) {
			h.asked[expression] = true
			debugger, frame := d.debugger, d.frames[d.frame].ID
			go func() {
				value, err := debugger.Evaluate(expression, frame)
				result := watchValue{value: value}
				if err != nil {
					result.err = err.Error()
				}
				d.post(func(e *Editor) {
					if e.debug.debugger == debugger && e.debug.hover.answers != nil {
						e.debug.hover.answers[expression] = result
					}
				})
			}()
		}
		return false
	}
	// A name the debugger does not know, such as a keyword or a package, shows nothing.
	if answer.err != "" {
		return hide()
	}
	if h.shown == expression && !card.Hidden {
		return false
	}
	h.shown, h.value, h.x, h.y = expression, answer.value, x, y
	host, _ := e.Workspace.ContentBounds(codePanelID)
	text := hoverText(expression, answer.value)
	width := min(560, max(120, float64(len([]rune(text)))*7.4+20))
	left := min(max(4, x-host.X+8), max(4, host.W-width-4))
	top := y - host.Y + 18
	if top+30 > host.H {
		top = y - host.Y - 40
	}
	card.Bounds = fluidui.Rect{X: left, Y: top, W: width, H: 28}
	card.Hidden = false
	return true
}

func hoverText(expression string, v DebugVariable) string {
	return expression + " = " + variableDetail(v)
}

func (d *debugState) paintHoverValue(r *fluidui.Renderer, b fluidui.Rect) {
	e := d.e
	h := &e.debug.hover
	if h.shown == "" {
		return
	}
	r.Fill(b, 6, e.Theme.Popover)
	r.Border(b, 6, 1, e.Theme.Border)
	r.Text(fluidui.Rect{X: b.X + 10, Y: b.Y, W: b.W - 20, H: b.H}, hoverText(h.shown, h.value), 12, 500, e.Theme.PopoverForeground, false)
}

// expressionAt is the Go expression the pointer is on: the identifier at offset, with
// the selectors before it (p.Name.First), and nothing inside a string or comment.
func expressionAt(text []rune, offset int) string {
	if offset < 0 || offset > len(text) {
		return ""
	}
	isPart := func(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }
	start, end := offset, offset
	for start > 0 && (isPart(text[start-1]) || text[start-1] == '.' && start > 1 && isPart(text[start-2])) {
		start--
	}
	for end < len(text) && isPart(text[end]) {
		end++
	}
	if start == end {
		return ""
	}
	// Inside a string or a comment there is no expression.
	line := strings.LastIndex(string(text[:start]), "\n") + 1
	before := string(text[line:start])
	if strings.Count(before, "\"")%2 == 1 || strings.Contains(before, "//") || strings.Count(before, "`")%2 == 1 {
		return ""
	}
	expression := strings.TrimLeft(string(text[start:end]), ".")
	if expression == "" || unicode.IsDigit([]rune(expression)[0]) || goKeywords[expression] {
		return ""
	}
	return expression
}

var goKeywords = map[string]bool{"break": true, "case": true, "chan": true, "const": true, "continue": true, "default": true, "defer": true, "else": true,
	"fallthrough": true, "for": true, "func": true, "go": true, "goto": true, "if": true, "import": true, "interface": true, "map": true, "package": true,
	"range": true, "return": true, "select": true, "struct": true, "switch": true, "type": true, "var": true}
