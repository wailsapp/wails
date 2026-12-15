package textinput

import (
	"syscall/js"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
)

func TestBrowserReseedPreservesNativeAheadEditsAndMarkedReset(t *testing.T) {
	events := &textInputEvents{tick: func() int64 { return 10 }}
	events.selectTarget(NewTarget())
	events.start()
	events.end()
	events.send(textInputState{Text: "newer", CommitKind: commitRegular})
	element := document.Call("createElement", "textarea")
	element.Set("value", "newer")
	impl := &textInputImpl{events: events, textareaElement: element}
	impl.sender.committedValue, impl.sender.committedThisSession = "newer", true
	impl.setSurroundingTextToTextarea("older", "")
	if element.Get("value").String() != "newer" || impl.sender.committedValue != "newer" {
		t.Fatal("intermediate application state overwrote newer native input")
	}
	events.clearQueue()
	counter := js.Global().Get("Function").New("e", `const d=Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype,"value");let n=0;Object.defineProperty(e,"value",{get(){return d.get.call(this)},set(v){n++;d.set.call(this,v)}});return ()=>n;`).Invoke(element)
	impl.setSurroundingTextToTextarea("newer", "")
	if counter.Invoke().Int() != 0 {
		t.Fatal("ordinary equal-value commit restarted native editing")
	}
	impl.compositionReset = true
	impl.setSurroundingTextToTextarea("newer", "")
	if isVirtualKeyboard() && counter.Invoke().Int() != 2 {
		t.Fatal("marked composition was not cleared on mobile")
	}
	if impl.compositionReset {
		t.Fatal("composition cleanup was not consumed")
	}
	before := counter.Invoke().Int()
	impl.setSurroundingTextToTextarea("newer", "")
	if counter.Invoke().Int() != before {
		t.Fatal("composition cleanup repeated on ordinary commit")
	}
	impl.setSurroundingTextToTextarea("caller edit", "")
	if element.Get("value").String() != "caller edit" {
		t.Fatal("explicit caller change was not seeded")
	}
}

type browserTargetGame struct{ check func() }

func (g *browserTargetGame) Update() error            { g.check(); return gpu.Termination }
func (*browserTargetGame) Draw(*gpu.Image)            {}
func (*browserTargetGame) Layout(int, int) (int, int) { return 32, 32 }

func TestBrowserTargetChangeAfterCommitDropsOldQueuedInput(t *testing.T) {
	if err := gpu.RunGame(&browserTargetGame{check: func() { checkBrowserTargetChanges(t) }}); err != nil {
		t.Fatal(err)
	}
}

func checkBrowserTargetChanges(t *testing.T) {
	impl := &theTextInputImpl
	defer func() {
		theTextInput.cancelSessionIfNeeded()
		theTextInput.abandonTarget()
		theTextInput.events.selectTarget(Target{})
		impl.textareaElement.Call("blur")
	}()
	for _, changed := range []bool{false, true} {
		theTextInput.cancelSessionIfNeeded()
		theTextInput.abandonTarget()
		impl.textareaElement.Call("focus")
		target := NewTarget()
		first, err := startSession(&SessionOptions{Target: target, TextBeforeCaret: "alpha"})
		if err != nil || first == nil {
			t.Errorf("start: %v", err)
			return
		}
		for _, value := range []string{"alpha1", "alpha12"} {
			impl.textareaElement.Set("value", value)
			impl.trySend(commitRegular)
		}
		if err := first.Update(); err != nil || !first.IsCommitted() {
			t.Errorf("first commit: %v", err)
			return
		}
		if !theTextInput.events.pendingTargetStates() {
			t.Error("missing queued second native edit")
			return
		}
		before := "alpha1"
		if changed {
			target, before = NewTarget(), "beta"
		}
		next, err := startSession(&SessionOptions{Target: target, TextBeforeCaret: before})
		if err != nil || next == nil {
			t.Errorf("restart: %v", err)
			return
		}
		if err := next.Update(); err != nil {
			t.Error(err)
			return
		}
		if changed {
			if next.IsCommitted() || impl.textareaElement.Get("value").String() != "beta" {
				t.Error("old committed queue reached replacement target")
				return
			}
		} else if !next.IsCommitted() || impl.textareaElement.Get("value").String() != "alpha12" {
			t.Error("same target lost newer native DOM state while draining")
			return
		}
	}
}
