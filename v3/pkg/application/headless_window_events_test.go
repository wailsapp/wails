//go:build !ios && !android

package application

// Custom and application events.

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/events"
)

type stringerData struct{}

func (stringerData) String() string { return "s" }

type payload struct {
	A int `json:"a"`
}

// registerEventForTest registers an event type and forgets it afterwards, so
// that -count can run the test again in the same process.
func registerEventForTest[T any](t *testing.T, name string) {
	t.Helper()
	RegisterEvent[T](name)
	t.Cleanup(func() { registeredEvents.Delete(name) })
}

func panicMessage(f func()) (message string) {
	defer func() {
		if r := recover(); r != nil {
			message = fmt.Sprint(r)
		}
	}()
	f()
	return ""
}

func TestHeadlessWindowRegisteredEvents(t *testing.T) {
	h := newWinHarness(t)
	const prefix = "headless-window:typed:"
	registerEventForTest[payload](t, prefix+"struct")
	registerEventForTest[Void](t, prefix+"void")
	registerEventForTest[fmt.Stringer](t, prefix+"interface")

	results := map[string]any{}
	validate := func(label, name string, data any) {
		results[label] = errString(validateCustomEvent(&CustomEvent{Name: prefix + name, Data: data}))
	}
	validate("struct ok", "struct", payload{1})
	validate("struct pointer", "struct", &payload{1})
	validate("struct nil", "struct", nil)
	validate("void ok", "void", nil)
	validate("void data", "void", 1)
	validate("interface ok", "interface", stringerData{})
	validate("interface mismatch", "interface", 1)
	validate("unregistered", "unknown", 1)

	for label, in := range map[string]struct{ name, data string }{
		"decode struct":       {"struct", `{"a":2}`},
		"decode struct error": {"struct", `{"a":"x"}`},
		"decode void":         {"void", `null`},
		"decode void data":    {"void", `1`},
		"decode unregistered": {"unknown", `{"a":2}`},
	} {
		value, err := decodeEventData(prefix+in.name, []byte(in.data))
		message := errString(err)
		var typeError *json.UnmarshalTypeError
		if errors.As(err, &typeError) {
			// The wording belongs to the Go toolchain.
			message = "json type error"
		}
		results[label] = map[string]any{"value": value, "type": fmt.Sprintf("%T", value), "err": message}
	}
	results["register duplicate"] = panicMessage(func() { RegisterEvent[int](prefix + "struct") })
	results["register system event"] = panicMessage(func() { RegisterEvent[int]("common:WindowClosing") })
	h.snapshot("window/registered_events", results)

	// Nil data for an event registered with an interface type panics instead of
	// being reported as a mismatch.
	if got := panicMessage(func() {
		_ = validateCustomEvent(&CustomEvent{Name: prefix + "interface"})
	}); !strings.Contains(got, "nil pointer dereference") {
		t.Errorf("panic = %q", got)
	}

	// A mismatch cancels the event and reaches the error handler.
	h.log.Errors()
	if !h.app.Event.Emit(prefix+"struct", "wrong") {
		t.Error("mismatched Emit not cancelled")
	}
	if !h.app.Event.EmitEvent(&CustomEvent{Name: prefix + "struct"}) {
		t.Error("mismatched EmitEvent not cancelled")
	}
	if errs := h.log.Errors(); len(errs) != 2 || !strings.Contains(errs[0], "does not match registered data type") {
		t.Errorf("errors = %q", errs)
	}
}

func TestHeadlessWindowEventProcessorEdges(t *testing.T) {
	newWinHarness(t)
	dispatched := make(chan *CustomEvent, 4)
	processor := NewWailsEventProcessor(func(e *CustomEvent) { dispatched <- e })

	if err := processor.Emit(nil); err != nil {
		t.Error(err)
	}

	const name = "headless-window:processor"
	heard := make(chan struct{}, 4)
	removeListener := processor.On(name, func(*CustomEvent) { heard <- struct{}{} })
	cancel := processor.RegisterHook(name, func(e *CustomEvent) { e.Cancel() })
	event := &CustomEvent{Name: name}
	if err := processor.Emit(event); err != nil || !event.IsCancelled() {
		t.Error("hook did not cancel", err)
	}
	cancel()
	cancel()
	if len(processor.hooks[name]) != 0 {
		t.Error("hook not removed")
	}

	if err := processor.Emit(&CustomEvent{Name: name}); err != nil {
		t.Error(err)
	}
	receive(t, heard, "listener")
	if got := receive(t, dispatched, "dispatch"); got.IsCancelled() || got.Name != name {
		t.Errorf("dispatched %+v", got)
	}

	// Removing after Off finds nothing to remove.
	processor.Off(name)
	removeListener()
	if _, ok := processor.listeners[name]; ok {
		t.Error("listeners left")
	}

	// A cancelled or removed listener delivery never calls back.
	calls := 0
	listener := newEventListener(func(*CustomEvent) { calls++ }, -1)
	cancelled := &CustomEvent{}
	cancelled.Cancel()
	listener.deliver(cancelled)
	listener.remove()
	listener.deliver(&CustomEvent{})
	if calls != 0 {
		t.Errorf("calls = %d", calls)
	}
}

func TestHeadlessWindowCustomEventJSON(t *testing.T) {
	assertSnapshot(t, "window/custom_event_json", []string{
		(&CustomEvent{Name: "a"}).ToJSON(),
		(&CustomEvent{Name: "b", Data: payload{3}, Sender: "w"}).ToJSON(),
		(&CustomEvent{Name: "<&>", Data: []any{1, "</script>"}}).ToJSON(),
		(&CustomEvent{Name: "unmarshalable", Data: func() {}}).ToJSON(),
	})
}

func TestHeadlessWindowApplicationEvents(t *testing.T) {
	h := newWinHarness(t)
	e := newApplicationEvent(events.Common.ThemeChanged)
	if e.Id != uint(events.Common.ThemeChanged) || e.Context() == nil || e.IsCancelled() {
		t.Error("new application event")
	}

	var order []string
	heard := make(chan struct{}, 1)
	removeHook := h.app.Event.RegisterApplicationEventHook(events.Common.ThemeChanged, func(*ApplicationEvent) {
		order = append(order, "hook")
	})
	off := h.app.Event.OnApplicationEvent(events.Common.ThemeChanged, func(*ApplicationEvent) { heard <- struct{}{} })
	eventually(t, "the platform to be asked for the event", func() bool {
		return slices.Contains(h.rec.Calls(), "app.on(1027)")
	})

	h.app.Event.handleApplicationEvent(e)
	receive(t, heard, "application listener")

	h.app.Event.RegisterApplicationEventHook(events.Common.ThemeChanged, func(e *ApplicationEvent) {
		order = append(order, "cancel")
		e.Cancel()
	})
	cancelled := newApplicationEvent(events.Common.ThemeChanged)
	h.app.Event.handleApplicationEvent(cancelled)
	if !cancelled.IsCancelled() {
		t.Error("not cancelled")
	}
	removeHook()
	off()
	h.app.Event.handleApplicationEvent(newApplicationEvent(events.Common.ThemeChanged))
	if !slices.Equal(order, []string{"hook", "hook", "cancel", "cancel"}) {
		t.Errorf("hooks = %v", order)
	}
}
