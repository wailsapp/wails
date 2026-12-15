//go:build darwin || (android && cgo)

package wailsui

import (
	"image"
	"math"
	"sync"
	"sync/atomic"
	"unicode/utf16"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// mobileEditor is the focused text field as a platform's text controls read it,
// encoded as JSON: WailsuiEditor in editor_ios.m, and WailsGPUView's text field.
// Offsets are in UTF-16 units, as both platforms count them, and geometry is in the
// content's logical pixels.
type mobileEditor struct {
	Text        string            `json:"text"`
	Start       int               `json:"start"`
	End         int               `json:"end"`
	MarkedStart int               `json:"markedStart"`
	MarkedEnd   int               `json:"markedEnd"`
	X           float64           `json:"x"`
	Y           float64           `json:"y"`
	W           float64           `json:"w"`
	H           float64           `json:"h"`
	Rows        []mobileEditorRow `json:"rows"`
	ID          uint64            `json:"id"`
	Multiline   bool              `json:"multiline"`
	Password    bool              `json:"password"`
	ReadOnly    bool              `json:"readOnly"`
	// Applied is the last of the platform's edits that this has in it, for one that
	// edits a copy of its own.
	Applied int64 `json:"applied,omitempty"`
}

type mobileEditorRow struct {
	Start  int       `json:"start"`
	End    int       `json:"end"`
	X      []float64 `json:"x"`
	Y      float64   `json:"y"`
	H      float64   `json:"h"`
	CaretY float64   `json:"caretY"`
	CaretH float64   `json:"caretH"`
}

// newMobileEditor turns a field's runes into the UTF-16 units the platforms count.
func newMobileEditor(e uihost.TextEditor[fluidui.Rect]) mobileEditor {
	runes := []rune(e.Text)
	units := make([]int, len(runes)+1) // the unit each rune starts at
	for i, r := range runes {
		units[i+1] = units[i] + max(1, utf16.RuneLen(r))
	}
	at := func(offset int) int { return units[min(max(offset, 0), len(runes))] }
	out := mobileEditor{
		ID: e.ID, Text: e.Text, Start: at(min(e.Anchor, e.Caret)), End: at(max(e.Anchor, e.Caret)),
		MarkedStart: at(e.MarkedStart), MarkedEnd: at(e.MarkedEnd),
		X: e.Visible.X, Y: e.Visible.Y, W: e.Visible.W, H: e.Visible.H,
		Multiline: e.Multiline, Password: e.Password, ReadOnly: e.ReadOnly, Rows: []mobileEditorRow{},
	}
	for _, row := range e.Rows {
		r := mobileEditorRow{Start: at(row.Start), End: at(row.End), Y: row.Y, H: row.H, CaretY: row.CaretY, CaretH: row.CaretH}
		for i, x := range row.X {
			r.X = append(r.X, x)
			// The second half of a surrogate pair is inside its character.
			if offset := row.Start + i; offset < row.End && offset < len(runes) && units[offset+1]-units[offset] == 2 {
				r.X = append(r.X, x)
			}
		}
		out.Rows = append(out.Rows, r)
	}
	return out
}

// shifted is the editor with the content as far down the screen as the last frame drew
// it, in logical pixels, when the keyboard has moved it.
func (e mobileEditor) shifted(by float64) mobileEditor {
	if by == 0 {
		return e
	}
	e.Y += by
	rows := make([]mobileEditorRow, len(e.Rows))
	for i, row := range e.Rows {
		row.Y += by
		row.CaretY += by
		rows[i] = row
	}
	e.Rows = rows
	return e
}

// mobileKeyboard is how a host keeps the field that the platform edits above the
// software keyboard; a host with a renderer sets it, and tests replace it.
var mobileKeyboard = struct {
	// set keeps bounds, in logical pixels, in what is visible, in pixels.
	set   func(bounds, visible image.Rectangle)
	clear func()
	// shift is how far down the last frame was drawn, in pixels.
	shift func() float64
}{set: func(image.Rectangle, image.Rectangle) {}, clear: func() {}, shift: func() float64 { return 0 }}

// editorKeyboard is what the software keyboard leaves of the view, in pixels, or nil
// when it is not known, and the field that is kept in it.
type editorKeyboard struct {
	visible atomic.Pointer[image.Rectangle]
	bounds  image.Rectangle
	region  image.Rectangle
	kept    bool
}

// wholeField is how high a field may be, in logical pixels, to be kept in view whole
// rather than only the row its caret is in, and keyboardGap what is left under it.
const (
	wholeField  = 64
	keyboardGap = 8
)

// keepEditorInView has the next frame show the focused field above the software
// keyboard, and asks for that frame if this one did not.
func (s *mobileSurface) keepEditorInView(e uihost.TextEditor[fluidui.Rect], editing bool) {
	k := &s.keyboard
	visible := k.visible.Load()
	if !editing || visible == nil {
		if k.kept {
			k.kept = false
			mobileKeyboard.clear()
			s.askForFrame()
		}
		return
	}
	bounds := e.Visible
	if bounds.H > wholeField {
		for _, row := range e.Rows {
			if e.Caret >= row.Start && e.Caret <= row.End {
				bounds.Y, bounds.H = row.Y, row.H
			}
		}
	}
	at := image.Rect(int(bounds.X), int(bounds.Y), int(math.Ceil(bounds.X+bounds.W)), int(math.Ceil(bounds.Y+bounds.H+keyboardGap)))
	if k.kept && k.bounds == at && k.region == *visible {
		return
	}
	k.kept, k.bounds, k.region = true, at, *visible
	mobileKeyboard.set(at, *visible)
	s.askForFrame()
}

func (s *mobileSurface) askForFrame() {
	if game, ok := s.session.Game.(interface{ Invalidate() }); ok {
		game.Invalidate()
	}
	if s.wake != nil {
		s.wake()
	}
}

// editorUI is the interface whose text fields the platform edits.
func (s *mobileSurface) editorUI() *fluidui.UI {
	provider, _ := s.session.Accessibility.(*fluidui.UI)
	return provider
}

// editorOp is what a platform's text controls did, for the thread frames are drawn
// on to do to the content. Offsets are in UTF-16 units of the text as the ops before
// it left it.
type editorOp struct {
	kind       editorOpKind
	seq        int64
	field      uint64
	start, end int
	text       string
	key        gpu.Key
}

type editorOpKind int

const (
	editorReplace editorOpKind = iota
	editorSelect
	editorMark // start to end is the input method's composition
	editorKey  // a key the field's editing leaves to the content
)

// editorQueue holds ops from the platform's thread until the next frame takes them.
type editorQueue struct {
	mu      sync.Mutex
	pending []editorOp
	applied int64 // the last op's, on the thread frames are drawn on
}

func (q *editorQueue) push(op editorOp) {
	q.mu.Lock()
	q.pending = append(q.pending, op)
	q.mu.Unlock()
}

// take returns the ops for one frame: those up to a key, whose frame comes before
// what was typed after it. It reports whether some are left.
func (q *editorQueue) take() (ops []editorOp, left bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	n := len(q.pending)
	for i, op := range q.pending {
		if op.kind == editorKey {
			n = i + 1
			break
		}
	}
	ops, q.pending = q.pending[:n:n], q.pending[n:]
	return ops, len(q.pending) > 0
}

// applyEditorOps does what the platform's controls did, before a frame's update.
func (s *mobileSurface) applyEditorOps() {
	provider := s.editorUI()
	ops, left := s.edits.take()
	changed := false
	for _, op := range ops {
		s.edits.applied = max(s.edits.applied, op.seq)
		if op.kind == editorKey {
			s.mu.Lock()
			s.input = append(s.input, gpu.HostInput{Kind: "key", Key: int(op.key), Down: true})
			s.mu.Unlock()
			// The release is the next frame's, as the content sees keys by the frame.
			s.releaseKeys = append(s.releaseKeys, op.key)
			changed = true
			continue
		}
		if provider == nil {
			continue
		}
		e, ok := provider.HostTextEditor(uihost.Key{})
		if !ok || e.ID != op.field {
			continue
		}
		start, end := runeOffset(e.Text, op.start), runeOffset(e.Text, op.end)
		switch op.kind {
		case editorReplace:
			changed = provider.HostReplaceText(uihost.Key{}, op.field, start, end, op.text) || changed
		case editorSelect:
			changed = provider.HostSelectText(uihost.Key{}, op.field, start, end) || changed
		case editorMark:
			changed = provider.HostMarkText(uihost.Key{}, op.field, start, end) || changed
		}
	}
	if changed {
		if game, ok := s.session.Game.(interface{ Invalidate() }); ok {
			game.Invalidate()
		}
	}
	if left && s.wake != nil {
		s.wake()
	}
}

// releaseEditorKeys lets go of the keys a frame has seen pressed.
func (s *mobileSurface) releaseEditorKeys() {
	keys := s.releaseKeys
	s.releaseKeys = nil
	for _, key := range keys {
		s.enqueue(gpu.HostInput{Kind: "key", Key: int(key)})
	}
}
