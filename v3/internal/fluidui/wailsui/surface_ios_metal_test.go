//go:build ios

package wailsui

import (
	"errors"
	"fmt"
	"image/color"
	"os"
	"runtime"
	"slices"
	"sync"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/inpututil"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/textinput"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// UIKit and the hosted Metal renderer run on the main thread, which only the
// test binary's main goroutine has. The end-to-end run happens there, before
// the tests, which report it.
func init() { runtime.LockOSThread() }

var metalEndToEnd error

func TestMain(m *testing.M) {
	metalEndToEnd = runMetalEndToEnd()
	os.Exit(m.Run())
}

func TestIOSRendererEndToEnd(t *testing.T) {
	if metalEndToEnd != nil {
		t.Fatal(metalEndToEnd)
	}
}

// inputGame records what the game reads of its input, each frame.
type inputGame struct {
	plainGame
	frames  int
	touches [][]gpu.TouchID
	cursor  [2]int
	wheel   float64
	keyA    bool
	runes   []rune
	size    [2]int

	field                   textinput.Field
	editing                 bool
	enter, backspace, keyUp bool
}

func (g *inputGame) Update() error {
	g.frames++
	g.touches = append(g.touches, gpu.AppendTouchIDs(nil))
	g.cursor[0], g.cursor[1] = gpu.CursorPosition()
	_, y := gpu.Wheel()
	g.wheel += y
	g.keyA = g.keyA || inpututil.IsKeyJustPressed(gpu.KeyA)
	g.runes = gpu.AppendInputChars(g.runes)
	if g.editing {
		g.field.Focus()
		if _, err := g.field.HandleInput(10, 10); err != nil {
			return err
		}
	}
	g.enter = g.enter || inpututil.IsKeyJustPressed(gpu.KeyEnter)
	g.backspace = g.backspace || inpututil.IsKeyJustPressed(gpu.KeyBackspace)
	return nil
}

func (g *inputGame) Draw(screen *gpu.Image) {
	screen.Fill(color.NRGBA{R: 0x20, G: 0x40, B: 0x80, A: 0xff})
}

func (g *inputGame) Layout(w, h int) (int, int) { g.size = [2]int{w, h}; return w, h }

type cgRect struct{ x, y, w, h float64 }

// runMainLoop lets what was dispatched to the main thread run.
func runMainLoop() {
	until := objc.ID(objc.GetClass("NSDate")).Send(objc.RegisterName("dateWithTimeIntervalSinceNow:"), 0.2)
	objc.ID(objc.GetClass("NSRunLoop")).Send(objc.RegisterName("mainRunLoop")).Send(objc.RegisterName("runUntilDate:"), until)
}

// sessionTextView is the text view the text input put in view.
func sessionTextView(view objc.ID) (objc.ID, error) {
	class := objc.GetClass("EbitengineTextInputTextView")
	subviews := view.Send(objc.RegisterName("subviews"))
	for i := range objc.Send[uint](subviews, objc.RegisterName("count")) {
		v := subviews.Send(objc.RegisterName("objectAtIndex:"), i)
		if objc.Send[bool](v, objc.RegisterName("isKindOfClass:"), class) {
			return v, nil
		}
	}
	return 0, errors.New("the session has no text view")
}

// newTestWindow puts a content view in a window of its own, as a Wails view
// controller's is.
func newTestWindow() (window, content objc.ID) {
	window = objc.ID(objc.GetClass("UIWindow")).Send(objc.RegisterName("alloc"))
	window = objc.Send[objc.ID](window, objc.RegisterName("initWithFrame:"), cgRect{0, 0, 200, 100})
	cell := objc.ID(objc.GetClass("UITableViewCell")).Send(objc.RegisterName("alloc"))
	cell = cell.Send(objc.RegisterName("initWithStyle:reuseIdentifier:"), 0, objc.ID(0))
	objc.Send[struct{}](cell, objc.RegisterName("setFrame:"), cgRect{0, 0, 200, 100})
	window.Send(objc.RegisterName("addSubview:"), cell)
	window.Send(objc.RegisterName("setHidden:"), false)
	contentView := cell.Send(objc.RegisterName("contentView"))
	objc.Send[struct{}](contentView, objc.RegisterName("setFrame:"), cgRect{0, 0, 200, 100})
	return window, cell
}

func runMetalEndToEnd() (err error) {
	testApp()
	saved := iosCalls
	defer func() { iosCalls = saved; desktopRendering = nil; desktopDeferred = nil }()
	iosCalls.verify = func(*Window) error { return nil }

	window, cell := newTestWindow()
	defer window.Send(objc.RegisterName("release"))
	game := &inputGame{}
	// The content VoiceOver reads: a button.
	semantics := fluidui.NewUI()
	clicked := 0
	if err := semantics.Add(&fluidui.Widget{ID: "go", Kind: fluidui.ButtonKind, Text: "Go", Bounds: fluidui.Rect{X: 10, Y: 10, W: 80, H: 30},
		OnEvent: func(e fluidui.Event) {
			if e.Type == fluidui.Click {
				clicked++
			}
		}}); err != nil {
		return err
	}
	s, err := attachSurface(*(*unsafe.Pointer)(unsafe.Pointer(&cell)), &application.WebviewWindow{}, &Window{done: make(chan struct{})},
		Options{NewSession: func(Metrics) (Session, error) { return Session{Game: game, Accessibility: semantics}, nil }})
	if err != nil {
		return err
	}
	if m := s.metrics(); m.Width != 200 || m.Height != 100 || m.Scale <= 0 {
		return fmt.Errorf("metrics=%+v", m)
	}
	s.beforeShow()
	if err := s.result.Err(); err != nil || game.frames != 1 || game.size != [2]int{200, 100} {
		return fmt.Errorf("first frame: err=%v frames=%d size=%v", err, game.frames, game.size)
	}
	h := uintptr(s.handle)

	// VoiceOver reads the button, and activating it clicks it.
	view := objc.ID(uintptr(s.view))
	elements := view.Send(objc.RegisterName("accessibilityElements"))
	if count := objc.Send[uint](elements, objc.RegisterName("count")); count != 1 {
		return fmt.Errorf("accessibility elements: %d", count)
	}
	button := elements.Send(objc.RegisterName("objectAtIndex:"), uint(0))
	if label := objc.Send[string](button.Send(objc.RegisterName("accessibilityLabel")), objc.RegisterName("UTF8String")); label != "Go" {
		return fmt.Errorf("label=%q", label)
	}
	if traits := objc.Send[uint64](button, objc.RegisterName("accessibilityTraits")); traits&1 == 0 { // UIAccessibilityTraitButton
		return fmt.Errorf("traits=%#x", traits)
	}
	if !objc.Send[bool](button, objc.RegisterName("accessibilityActivate")) {
		return errors.New("activation refused")
	}
	s.frame()
	if clicked != 1 {
		return fmt.Errorf("clicked=%d", clicked)
	}
	if objc.Send[bool](view, objc.RegisterName("isAccessibilityElement")) {
		return errors.New("the view is an element itself")
	}
	objc.Send[struct{}](button, objc.RegisterName("accessibilityIncrement"))
	objc.Send[struct{}](button, objc.RegisterName("accessibilityDecrement"))
	if objc.Send[bool](button, objc.RegisterName("accessibilityScroll:"), 1) {
		return errors.New("a button scrolled")
	}
	s.semantics.PublishAnnouncements([]fluidui.AccessibilityAnnouncement{{Text: "Done"}})

	// A finger down, moved and up between two frames, which the next frame ends.
	callExport(wailsuiTouch, h, 0xbeef, touchDown, 10.0, 10.0)
	callExport(wailsuiTouch, h, 0xbeef, touchMoved, 20.0, 10.0)
	callExport(wailsuiTouch, h, 0xbeef, touchUp, 20.0, 10.0)
	s.frame()
	if got := game.touches[len(game.touches)-1]; len(got) != 1 {
		return fmt.Errorf("touches while down: %v", got)
	}
	s.frame()
	if got := game.touches[len(game.touches)-1]; len(got) != 0 {
		return fmt.Errorf("touches after up: %v", got)
	}

	// A trackpad: pointer and scroll. Keys and text.
	callExport(wailsuiPointer, h, 40.0, 20.0)
	callExport(wailsuiScroll, h, 0.0, 80.0, 4, 1.0)
	callExport(wailsuiKey, h, 4, true)
	s.enqueue(gpu.HostInput{Kind: "text", Text: "雪"})
	s.frame()
	if game.cursor != [2]int{40, 20} || game.wheel != 2 || !game.keyA || !slices.Contains(game.runes, '雪') {
		return fmt.Errorf("input: cursor=%v wheel=%v A=%v runes=%q", game.cursor, game.wheel, game.keyA, string(game.runes))
	}
	callExport(wailsuiKey, h, 4, false)
	s.frame()

	// A hardware key reaches the content through the view's presses. UIKit makes
	// presses only from a keyboard, so the press is a test's own, of the A key.
	game.keyA = false
	press, err := newTestPress(4)
	if err != nil {
		return err
	}
	presses := objc.ID(objc.GetClass("NSSet")).Send(objc.RegisterName("setWithObject:"), press)
	view = objc.ID(uintptr(s.view))
	view.Send(objc.RegisterName("pressesBegan:withEvent:"), presses, objc.ID(0))
	s.frame()
	if !game.keyA {
		return errors.New("the hardware key did not reach the content")
	}
	view.Send(objc.RegisterName("pressesEnded:withEvent:"), presses, objc.ID(0))
	view.Send(objc.RegisterName("pressesCancelled:withEvent:"), presses, objc.ID(0))
	s.frame()
	if !objc.Send[bool](view, objc.RegisterName("canBecomeFirstResponder")) {
		return errors.New("the view cannot take the keyboard")
	}

	// The software keyboard's Return, and its Backspace at the head of the text,
	// reach the game as keys, through the text view UIKit edits in.
	game.editing = true
	s.frame()
	textView := objc.ID(objc.GetClass("EbitengineTextInputTextView"))
	if textView == 0 {
		return errors.New("text input registered no text view")
	}
	textView = textView.Send(objc.RegisterName("alloc")).Send(objc.RegisterName("init"))
	defer textView.Send(objc.RegisterName("release"))
	newline := objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), "\n")
	// UIKit tells the text view, not the host, so each must ask for a frame: an
	// idle window draws nothing that would show it.
	woke := func(what string, act func()) error {
		s.schedule.queued.Store(false)
		act()
		if !s.schedule.queued.Load() {
			return fmt.Errorf("%s asked for no frame", what)
		}
		return nil
	}
	if err := woke("Return", func() { textView.Send(objc.RegisterName("insertText:"), newline) }); err != nil {
		return err
	}
	if err := woke("Backspace", func() { textView.Send(objc.RegisterName("deleteBackward")) }); err != nil {
		return err
	}
	// The session's own text view, which it seeds on the main thread's run loop.
	runMainLoop()
	edited, err := sessionTextView(view)
	if err != nil {
		return err
	}
	letter := objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), "a")
	if err := woke("text", func() { edited.Send(objc.RegisterName("insertText:"), letter) }); err != nil {
		return err
	}
	// UIKit reports a person's selection to the delegate.
	delegate := edited.Send(objc.RegisterName("delegate"))
	if err := woke("a selection", func() { delegate.Send(objc.RegisterName("textViewDidChangeSelection:"), edited) }); err != nil {
		return err
	}
	if err := woke("the end of editing", func() { delegate.Send(objc.RegisterName("textViewDidEndEditing:"), edited) }); err != nil {
		return err
	}
	game.editing = false
	s.frame()
	if !game.enter || !game.backspace {
		return fmt.Errorf("software keys: Return=%v Backspace=%v", game.enter, game.backspace)
	}

	if err := runEditorEndToEnd(s, semantics); err != nil {
		return fmt.Errorf("text editor: %w", err)
	}

	// What the renderer refuses, and what it has no use for on iOS.
	r := s.renderer.(*gpu.HostedMetalGame)
	r.Activate()
	if _, err := r.Capture(); err == nil {
		return errors.New("a capture on iOS")
	}
	if _, err := gpu.NewHostedMetalGame(nil, s); err == nil {
		return errors.New("a renderer without a game")
	}
	if _, err := gpu.NewHostedMetalGame(game, s); err == nil {
		return errors.New("a second game in one process")
	}
	if _, err := iosCalls.newRenderer(game, nil); err == nil {
		return errors.New("a renderer without a host")
	}

	if err := s.stop(); err != nil {
		return err
	}
	if s.renderer != nil || !s.closed {
		return errors.New("the renderer was not closed")
	}
	return nil
}

var testPressClasses struct {
	once       sync.Once
	press, key objc.Class
	err        error
}

// newTestPress makes a UIPress of the key with HID usage code, as a keyboard
// would: a press and a key of classes whose getters answer for the key.
func newTestPress(code int) (objc.ID, error) {
	c := &testPressClasses
	c.once.Do(func() {
		c.key, c.err = objc.RegisterClass("WailsuiTestKey", objc.GetClass("UIKey"), nil, nil, []objc.MethodDef{
			{Cmd: objc.RegisterName("keyCode"), Fn: func(self objc.ID, _ objc.SEL) int { return testKeyCode }},
		})
		if c.err != nil {
			return
		}
		c.press, c.err = objc.RegisterClass("WailsuiTestPress", objc.GetClass("UIPress"), nil, nil, []objc.MethodDef{
			{Cmd: objc.RegisterName("key"), Fn: func(self objc.ID, _ objc.SEL) objc.ID {
				return objc.ID(c.key).Send(objc.RegisterName("alloc")).Send(objc.RegisterName("init"))
			}},
		})
	})
	testKeyCode = code
	if c.err != nil {
		return 0, c.err
	}
	return objc.ID(c.press).Send(objc.RegisterName("alloc")).Send(objc.RegisterName("init")), nil
}

var testKeyCode int
