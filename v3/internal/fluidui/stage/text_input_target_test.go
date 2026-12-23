package stage

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/textinput"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestNativeTextTargetIncarnationsAndCommitFocusTransfer(t *testing.T) {
	g, first, n, _ := imeGame(t)
	begin := func() textinput.Target {
		t.Helper()
		opts := n.begin()
		if opts == nil || opts.Target == (textinput.Target{}) {
			t.Fatal("missing named target")
		}
		return opts.Target
	}
	original := begin()
	n.commit(fluidui.TextInputCommit{Before: "hello ", Text: "one"})
	if begin() != original {
		t.Fatal("ordinary commit changed target incarnation")
	}
	other := &fluidui.Widget{ID: "other", Kind: fluidui.InputKind, Text: "second", Bounds: first.Bounds}
	if err := g.UI.Add(other); err != nil {
		t.Fatal(err)
	}
	g.UI.OnEvent = func(e fluidui.Event) {
		if e.Type == fluidui.Change {
			_ = g.UI.Focus(other.ID)
		}
	}
	// Composer invokes OnCommit after its old session has already closed.
	// The next OnNewSession must identify the callback's newly focused target.
	n.commit(fluidui.TextInputCommit{Before: "hello ", Text: "two"})
	transferred := begin()
	if transferred == original || n.widget != other || other.Text != "second" {
		t.Fatal("reentrant focus transfer retained the prior target")
	}
	g.UI.OnEvent = nil
	if err := g.UI.Remove(other.ID); err != nil {
		t.Fatal(err)
	}
	replacement := &fluidui.Widget{ID: other.ID, Kind: fluidui.InputKind, Text: "replacement", Bounds: other.Bounds}
	if err := g.UI.Add(replacement); err != nil {
		t.Fatal(err)
	}
	if err := g.UI.Focus(replacement.ID); err != nil {
		t.Fatal(err)
	}
	replaced := begin()
	if replaced == transferred {
		t.Fatal("reused string ID inherited removed widget's target")
	}
	newUI := fluidui.NewUI()
	newField := &fluidui.Widget{ID: replacement.ID, Kind: fluidui.InputKind, Bounds: replacement.Bounds}
	if err := newUI.Add(newField); err != nil {
		t.Fatal(err)
	}
	if err := newUI.Focus(newField.ID); err != nil {
		t.Fatal(err)
	}
	g.UI = newUI
	if begin() == replaced {
		t.Fatal("different UI inherited previous target")
	}
	g.UI.Blur()
	if n.begin() != nil || n.owner != nil || n.widget != nil || n.target != (textinput.Target{}) {
		t.Fatal("abandoned target retained identity references")
	}
	g.Close()
	if g.textInput != nil {
		t.Fatal("closed game retained input owner")
	}
}

type replacingInputSource struct {
	replace   func()
	cancelled bool
}

func (s *replacingInputSource) BeginComposition() fluidui.TextCompositionSession { return s }
func (*replacingInputSource) Valid() bool                                        { return true }
func (s *replacingInputSource) Context() (fluidui.TextInputContext, bool) {
	s.replace()
	return fluidui.TextInputContext{}, true
}
func (*replacingInputSource) Update(fluidui.TextComposition) bool { return false }
func (*replacingInputSource) Commit(fluidui.TextInputCommit) bool { return false }
func (s *replacingInputSource) Cancel()                           { s.cancelled = true }

func TestNativeTextTargetRejectsUIReplacementDuringCustomContext(t *testing.T) {
	g, field, n, _ := imeGame(t)
	source := &replacingInputSource{replace: func() { g.UI = fluidui.NewUI() }}
	field.TextInputSource = source
	if n.begin() != nil || !source.cancelled || n.owner != nil || n.widget != nil {
		t.Fatal("custom context replaced UI but old target remained active")
	}
}

func TestNativeTextTargetRejectsFocusTransferDuringCustomContext(t *testing.T) {
	g, field, n, _ := imeGame(t)
	other := &fluidui.Widget{ID: "context-successor", Kind: fluidui.InputKind, Bounds: field.Bounds}
	if err := g.UI.Add(other); err != nil {
		t.Fatal(err)
	}
	source := &replacingInputSource{replace: func() { _ = g.UI.Focus(other.ID) }}
	field.TextInputSource = source
	if n.begin() != nil || !source.cancelled || n.owner != nil || n.widget != nil {
		t.Fatal("custom context moved focus but old session acquired successor identity")
	}
	if options := n.begin(); options == nil || n.widget != other {
		t.Fatal("successor did not acquire its own editing target")
	}
}
