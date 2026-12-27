package automation

import (
	"encoding/json"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
	"slices"
	"strings"
)

// InputEvent uses logical app coordinates. Key is a fluidui key name; text
// supplies composed Unicode characters independently of keyboard shortcuts.
type InputEvent struct {
	Type   string  `json:"type"`
	X      float64 `json:"x,omitempty"`
	Y      float64 `json:"y,omitempty"`
	Button string  `json:"button,omitempty"`
	Key    string  `json:"key,omitempty"`
	Text   string  `json:"text,omitempty"`
	DeltaX float64 `json:"delta_x,omitempty"`
	DeltaY float64 `json:"delta_y,omitempty"`
	// Wheel makes a scroll a mouse wheel's. Without it a scroll is a trackpad's.
	Wheel   bool `json:"wheel,omitempty"`
	Shift   bool `json:"shift,omitempty"`
	Control bool `json:"control,omitempty"`
	Alt     bool `json:"alt,omitempty"`
	Meta    bool `json:"meta,omitempty"`
	// DurationMS eases a move from the previous virtual pointer position over
	// update ticks. Zero moves instantly; the first position always snaps.
	DurationMS int `json:"duration_ms,omitempty"`
	// Target names a widget by ID instead of giving X and Y: a pointer event
	// goes to the widget's hit point as the tree stands when the event runs
	// (input_target.go).
	Target string `json:"target,omitempty"`
}

// Dispatch sends one synthetic event through the ordinary UI input path.
// Call on the UI goroutine. Timed motion requires Session instead.
func Dispatch(app *fluidui.UI, event InputEvent) error {
	if err := event.validate(); err != nil {
		return err
	}
	if event.DurationMS != 0 {
		return fmt.Errorf("timed input requires an automation session")
	}
	event, err := resolveTarget(app, event)
	if err != nil {
		return err
	}
	return dispatchInput(app, event)
}

func validateInput(raw json.RawMessage) ([]InputEvent, error) {
	events, _, err := parseInput(raw)
	return events, err
}

// parseInput returns the events and how much of the tree to reply with.
func parseInput(raw json.RawMessage) ([]InputEvent, string, error) {
	var args struct {
		Events  []InputEvent `json:"events"`
		Inspect string       `json:"inspect"`
	}
	if err := decode(raw, &args); err != nil {
		return nil, "", err
	}
	if err := checkInspectMode(args.Inspect); err != nil {
		return nil, "", err
	}
	if len(args.Events) == 0 || len(args.Events) > 256 {
		return nil, "", fmt.Errorf("supply 1–256 input events")
	}
	duration := 0
	for _, e := range args.Events {
		if err := e.validate(); err != nil {
			return nil, "", err
		}
		duration += e.DurationMS
	}
	if duration > 15000 {
		return nil, "", fmt.Errorf("input batch duration exceeds 15,000 ms")
	}
	return args.Events, args.Inspect, nil
}

func (e InputEvent) validate() error {
	if err := e.validateTarget(); err != nil {
		return err
	}
	if e.DurationMS < 0 || e.DurationMS > 3000 {
		return fmt.Errorf("duration_ms must be between 0 and 3,000")
	}
	if e.DurationMS != 0 && e.Type != "move" {
		return fmt.Errorf("duration_ms is only supported for move events")
	}
	for _, n := range []float64{e.X, e.Y, e.DeltaX, e.DeltaY} {
		if math.IsNaN(n) || math.IsInf(n, 0) || math.Abs(n) > 1e6 {
			return fmt.Errorf("input coordinates must be finite and within 1,000,000")
		}
	}
	if e.Button != "" && e.Button != "left" && e.Button != "right" {
		return fmt.Errorf("button must be left or right")
	}
	switch e.Type {
	case "move", "down", "up", "click", "scroll", "reset":
	case "text":
		if len(e.Text) > 65536 {
			return fmt.Errorf("text exceeds 64 KiB")
		}
	case "key", "key_up":
		if !validKey(e.Key) {
			return fmt.Errorf("unknown key %q", e.Key)
		}
	default:
		return fmt.Errorf("unknown input type %q", e.Type)
	}
	return nil
}

func validKey(key string) bool {
	return slices.Contains(strings.Fields("tab enter space left right up down home end backspace delete insert escape context-menu f1 f2 f3 f4 f5 f6 f7 f8 f9 f10 f11 f12 page-up page-down numpad-0 numpad-1 numpad-2 numpad-3 numpad-4 numpad-5 numpad-6 numpad-7 numpad-8 numpad-9 numpad-decimal numpad-divide numpad-multiply numpad-subtract numpad-add numpad-enter numpad-equal a b c d e f g h i j k l m n o p q r s t u v w x y z 0 1 2 3 4 5 6 7 8 9 , . /"), key)
}

func dispatchInput(app *fluidui.UI, e InputEvent) error {
	mods := fluidui.Modifiers{Shift: e.Shift, Control: e.Control, Alt: e.Alt, Meta: e.Meta}
	switch e.Type {
	case "move":
		app.PointerMove(e.X, e.Y)
	case "down":
		pointerDown(app, e, mods)
	case "up":
		if e.Button == "right" {
			app.SecondaryPointerUp(e.X, e.Y)
		} else {
			app.PointerUp(e.X, e.Y)
		}
	case "click":
		pointerDown(app, e, mods)
		if e.Button == "right" {
			app.SecondaryPointerUp(e.X, e.Y)
		} else {
			app.PointerUp(e.X, e.Y)
		}
	case "scroll":
		app.HandleScroll(fluidui.ScrollInput{X: e.X, Y: e.Y, DeltaX: e.DeltaX, DeltaY: e.DeltaY, Precise: !e.Wheel, Modifiers: mods})
	case "key":
		return app.KeyDownWithModifiers(fluidui.Key(e.Key), mods)
	case "key_up":
		app.KeyUpWithModifiers(fluidui.Key(e.Key), mods)
	case "text":
		app.TextInput(e.Text)
	case "reset":
		app.CancelPointer()
	}
	return nil
}

func pointerDown(app *fluidui.UI, e InputEvent, mods fluidui.Modifiers) {
	app.PointerMove(e.X, e.Y)
	if e.Button == "right" {
		app.SecondaryPointerDown(e.X, e.Y)
	} else {
		app.PointerDownWithModifiers(e.X, e.Y, mods)
	}
}

type memoryClipboard struct{ text string }

func (c *memoryClipboard) ReadText() (string, error)   { return c.text, nil }
func (c *memoryClipboard) WriteText(text string) error { c.text = text; return nil }
