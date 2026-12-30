package constructor

import (
	"cmp"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	inlineField = "editor:inline"

	doublePressWindow = 400 * time.Millisecond
	doublePressReach  = 4.0

	inlineMinWidth  = 160
	inlineMinHeight = 30
	inlineMaxHeight = 36
)

// inlineEdit is a label being typed on the canvas. Nothing reaches the document
// until it commits, so the whole edit is one Undo step.
type inlineEdit struct {
	nodeID, hit string
	field       viewdoc.PropertySpec
	original    string
	property    string // the component's property this text is the default of
}

// canvasPress is the last press on the canvas, which the next may pair with.
type canvasPress struct {
	hit  string
	x, y float64
	at   time.Time
}

// noteCanvasPress arms an inline edit when this press is the second of a pair.
// The click that follows opens it, so the release lands on the canvas rather than
// on a field that appeared under the pointer.
func (e *Editor) noteCanvasPress(ev fluidui.PointerEvent) {
	now, last := time.Now(), e.lastPress
	mods := ev.Modifiers
	second := ev.Target == last.hit && now.Sub(last.at) <= doublePressWindow &&
		math.Hypot(ev.X-last.x, ev.Y-last.y) <= doublePressReach &&
		!mods.Meta && !mods.Control && !mods.Shift
	e.inlineArmed, e.inlineWanted = "", ""
	e.lastPress = canvasPress{hit: ev.Target, x: ev.X, y: ev.Y, at: now}
	if second {
		e.inlineArmed, e.lastPress = ev.Target, canvasPress{}
	}
}

// canvasClicked opens the edit a double press armed.
func (e *Editor) canvasClicked(ev fluidui.Event) {
	if ev.ID == e.inlineArmed {
		e.inlineWanted, e.inlineArmed = ev.ID, ""
	}
}

// tickInline applies what input asked for, since input callbacks cannot change
// the tree.
func (e *Editor) tickInline() bool {
	changed := false
	if e.inlineDone {
		e.inlineDone, changed = false, true
		e.reportBuild(e.UI.Remove(inlineField))
		if e.inlineRefocus != "" {
			e.UI.RestoreFocus(e.inlineRefocus)
			e.inlineRefocus = ""
		}
	}
	if hit := e.inlineWanted; hit != "" {
		e.inlineWanted, changed = "", true
		if e.inline == nil {
			id := strings.TrimSuffix(strings.TrimPrefix(hit, "design-hit:"), tabHeaderSuffix)
			e.beginInline(id, hit)
		}
	}
	return changed
}

func (e *Editor) beginInline(id, hit string) {
	node := e.Document.Node(id)
	if node == nil || e.Preview {
		return
	}
	field, ok := contentSpec(e.offeredProps(node.Type))
	if !ok {
		return
	}
	text, ok := node.Props[field.Key].(string)
	if !ok {
		text = fmt.Sprint(cmp.Or(field.Default, any("")))
	}
	property := ""
	if name, whole := wholeProperty(text); whole && e.stage == stageComponent {
		if details, err := componentDetails(e.Document.Project); err == nil {
			for _, declared := range details.Props {
				if declared.Name == name {
					property, text = name, fmt.Sprint(cmp.Or(declared.Default, any("")))
				}
			}
		}
	}
	if strings.Contains(text, "\n") {
		// A line cannot hold it, and flattening it would rewrite the text.
		e.inspectorTab, e.inspectorFocus, e.inspectorDirty = "Properties", "property:"+field.Key, true
		e.Status = cmp.Or(node.Name, node.Type) + " has several lines: edit them in the Inspector"
		return
	}
	w := &fluidui.Widget{ID: inlineField, Parent: canvasMarks, Kind: fluidui.InputKind, Text: text, Tooltip: "Enter to keep, Escape to cancel", PaintFrame: e.paintInlineFrame}
	placeMark(w, e.inlineBounds(hit))
	w.OnEvent = func(ev fluidui.Event) {
		switch ev.Type {
		case fluidui.Commit:
			e.finishInline(true, true)
		case fluidui.Blur:
			e.finishInline(true, false)
		}
	}
	w.OnKey = func(key fluidui.Key, _ fluidui.Modifiers) bool {
		if key != fluidui.KeyEscape {
			return false
		}
		e.finishInline(false, true)
		return true
	}
	if err := e.UI.Add(w); err != nil {
		e.report(err)
		return
	}
	e.inline = &inlineEdit{nodeID: id, hit: hit, field: field, original: text, property: property}
	e.UI.RestoreFocus(inlineField)
	e.reportBuild(e.UI.SetSelection(inlineField, 0, utf8.RuneCountInString(text)))
	if bindings, _ := node.Bindings(); bindings[field.Key].Source != "" {
		e.Status = fmt.Sprintf("%s comes from %s when the app runs", field.Label, bindings[field.Key].Source)
	}
}

// paintInlineFrame draws an opaque frame, because a skin's input can be translucent
// and the control's own text would then show through what is being typed.
func (e *Editor) paintInlineFrame(r *fluidui.Renderer, w *fluidui.Widget, _ fluidui.ControlState) bool {
	corner := r.Theme.Corner(fluidui.RadiusMD)
	r.Fill(w.Bounds, corner, e.Theme.Background)
	r.Border(w.Bounds, corner, 1.5, editorAccent())
	return true
}

// inlineBounds lays the field over the control, big enough to type in however
// small the control is, and inside the canvas.
func (e *Editor) inlineBounds(hit string) fluidui.Rect {
	b, _ := e.UI.Bounds(hit)
	b.W = max(b.W, inlineMinWidth)
	b.H = min(max(b.H, inlineMinHeight), inlineMaxHeight)
	if view, ok := e.UI.Bounds("editor:canvas-scroll"); ok {
		b.X = max(view.X, min(b.X, view.X+view.W-b.W))
	}
	return b
}

func (e *Editor) syncInline() {
	if e.inline == nil {
		return
	}
	if w, ok := e.UI.Lookup(inlineField); ok {
		placeMark(w, e.inlineBounds(e.inline.hit))
	}
}

// finishInline ends the edit now and leaves removing the field to Tick. refocus
// returns the keyboard to the control; a click elsewhere has already moved it.
func (e *Editor) finishInline(commit, refocus bool) {
	edit := e.inline
	if edit == nil {
		return
	}
	e.inline, e.inlineDone = nil, true
	if refocus {
		e.inlineRefocus = edit.hit
	}
	w, ok := e.UI.Lookup(inlineField)
	if !ok {
		return
	}
	w.Hidden = true
	if !commit || w.Text == edit.original {
		return
	}
	text := w.Text
	if edit.property != "" {
		// What is on the canvas is the default, and the text stays exposed.
		e.report(e.Document.SetPropertyDefault(edit.property, text))
		e.inspectorDirty = true
		return
	}
	e.report(e.Document.Update(edit.nodeID, "Set "+edit.field.Label, func(n *viewdoc.Node) {
		if n.Props == nil {
			n.Props = map[string]any{}
		}
		n.Props[edit.field.Key] = text
	}))
	e.inspectorDirty = true
}
