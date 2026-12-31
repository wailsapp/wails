//go:build android

package textinput

import (
	"image"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/ui"
)

// The tests have no game to place a caret in.
func init() { androidCaretBounds = func(b image.Rectangle) image.Rectangle { return b } }

// recordingDriver is the platform editor, as a test sees it.
type recordingDriver struct {
	seeds []string
	moves int
}

func (d *recordingDriver) StartTextInput(text string, _, _, _, _, _, _, _ int) {
	d.seeds = append(d.seeds, text)
}
func (d *recordingDriver) DismissTextInput()            {}
func (d *recordingDriver) MoveTextInput(_, _, _, _ int) { d.moves++ }
func report(text string, caret int)                     { reportGen(text, caret, theTextInputImpl.currentGeneration()) }
func reportGen(text string, caret, generation int) {
	ui.Get().UpdateTextInputState(text, caret, caret, -1, -1, false, generation)
}

func committed(t *testing.T, s *session) *Commit {
	t.Helper()
	if err := s.Update(); err != nil {
		t.Fatal(err)
	}
	if !s.IsCommitted() {
		t.Fatal("no commit")
	}
	return s.Commit()
}

// A session after an edit goes on with the platform's buffer: what was typed
// after the content took the edit is not taken back, and arrives as an edit of
// the session the content made from that text.
func TestAndroidSessionsGoOnWithThePlatformText(t *testing.T) {
	d := &recordingDriver{}
	ui.Get().SetTextInputDriver(d)
	defer ui.Get().SetTextInputDriver(nil)
	target := NewTarget()

	first, err := startSession(&SessionOptions{Target: target})
	if err != nil || first == nil {
		t.Fatalf("session: %v", err)
	}
	if len(d.seeds) != 1 {
		t.Fatalf("the first session was not seeded: %q", d.seeds)
	}
	report("a", 1)
	if c := committed(t, first); c.Text() != "a" {
		t.Fatalf("commit %q", c.Text())
	}

	// The content starts the next session with the text the buffer holds: no
	// seed, only the editor moves.
	second, _ := startSession(&SessionOptions{Target: target, TextBeforeCaret: "a"})
	if len(d.seeds) != 1 || d.moves != 1 {
		t.Fatalf("seeds=%q moves=%d", d.seeds, d.moves)
	}
	report("ab", 2)
	c := committed(t, second)
	before, after := c.SurroundingText()
	if c.Text() != "b" || before != "a" || after != "" {
		t.Fatalf("commit %q in %q|%q", c.Text(), before, after)
	}

	// An edit reported between a commit and the next session is queued for
	// that session, which goes on though the buffer is ahead of it.
	report("abc", 3)
	third, _ := startSession(&SessionOptions{Target: target, TextBeforeCaret: "ab"})
	if len(d.seeds) != 1 {
		t.Fatalf("a session with an edit on its way was seeded: %q", d.seeds)
	}
	if c := committed(t, third); c.Text() != "c" {
		t.Fatalf("commit %q", c.Text())
	}

	// A cancelled session's generation is abandoned: the next is seeded, though
	// the buffer holds its text.
	report("abc", 3)
	cancelled, _ := startSession(&SessionOptions{Target: target, TextBeforeCaret: "abc"})
	seeds := len(d.seeds)
	cancelled.Cancel()
	report("abc", 3)
	afterCancel, _ := startSession(&SessionOptions{Target: target, TextBeforeCaret: "abc"})
	if len(d.seeds) != seeds+1 {
		t.Fatalf("the session after a cancelled one was not seeded: %q", d.seeds)
	}
	afterCancel.Cancel()

	// Text the content changed is seeded.
	fourth, _ := startSession(&SessionOptions{Target: target, TextBeforeCaret: "ABC"})
	if n := len(d.seeds); d.seeds[n-1] != "ABC" {
		t.Fatalf("seeds=%q", d.seeds)
	}
	fourth.Cancel()

	// So is another target, even with the same text, and text input that ended.
	other := NewTarget()
	report("ABC", 3)
	seeds = len(d.seeds)
	fifth, _ := startSession(&SessionOptions{Target: other, TextBeforeCaret: "ABC"})
	if len(d.seeds) != seeds+1 {
		t.Fatalf("another target was not seeded: %q", d.seeds)
	}
	report("ABC", 3)
	fifth.Cancel()
	theTextInputImpl.mu.Lock()
	theTextInputImpl.active = false
	theTextInputImpl.mu.Unlock()
	sixth, _ := startSession(&SessionOptions{Target: other, TextBeforeCaret: "ABC"})
	if len(d.seeds) != seeds+2 {
		t.Fatalf("text input that had ended was not seeded: %q", d.seeds)
	}
	sixth.Cancel()

	// A buffer that is composing is seeded: its text is not the content's.
	ui.Get().UpdateTextInputState("ABCx", 4, 4, 3, 4, false, theTextInputImpl.currentGeneration())
	seventh, _ := startSession(&SessionOptions{Target: other, TextBeforeCaret: "ABCx"})
	if len(d.seeds) != seeds+3 {
		t.Fatalf("a composing buffer was not seeded: %q", d.seeds)
	}
	seventh.Cancel()
}

// Without a driver, a session that would go on with the platform's text does
// not start.
func TestAndroidSessionWithoutDriver(t *testing.T) {
	d := &recordingDriver{}
	ui.Get().SetTextInputDriver(d)
	target := NewTarget()
	s, _ := startSession(&SessionOptions{Target: target})
	report("q", 1)
	committed(t, s)
	ui.Get().SetTextInputDriver(nil)
	if s, _ := startSession(&SessionOptions{Target: target, TextBeforeCaret: "q"}); s != nil {
		t.Fatal("a session started without a driver")
	}
	if ui.Get().MovePlatformTextInput(image.Rectangle{}) {
		t.Fatal("moved without a driver")
	}
}
