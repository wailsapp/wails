//go:build !production

package view

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// parityState is one run of the screen: its state and what its actions did.
type parityState struct {
	title, mode, status *fluidui.Property[string]
	done, shown         *fluidui.Property[bool]
	volume              *fluidui.Property[float64]
	saved               []string
	save, fail          fluidui.Snapshot
}

func newParityState() *parityState {
	state := &parityState{
		title: fluidui.NewProperty("Ada").Named("parity.title"), mode: fluidui.NewProperty("a").Named("parity.mode"), status: fluidui.NewProperty("idle").Named("parity.status"),
		done: fluidui.NewProperty(false).Named("parity.done"), shown: fluidui.NewProperty(true).Named("parity.shown"),
		volume: fluidui.NewProperty(10.0).Named("parity.volume"),
	}
	state.save = fluidui.With(state.title, func(title string) error {
		state.saved = append(state.saved, title)
		state.status.Set("saved " + title)
		return nil
	})
	state.fail = fluidui.With(state.mode, func(mode string) error { return errors.New("no disk for " + mode) })
	return state
}

// parityRun is the same screen built one way, seen through what both ways share.
type parityRun struct {
	state   *parityState
	view    *fluidui.UI
	flush   func()
	control func(id string) *fluidui.Widget
	r       *viewtrace.Recorder
}

// run drives a screen through a script, and returns everything that must match.
func (run parityRun) drive(t *testing.T) parityResult {
	t.Helper()
	var shown []map[string]controlState
	step := func(events ...fluidui.Event) {
		t.Helper()
		// Actions wait until every event of the step has been delivered, so the
		// order of the records is the same in every run, and each action shows it
		// took its argument when it was queued, not when it ran.
		gate := make(chan struct{})
		run.view.Enqueue(fluidui.Action{Run: func() error { <-gate; return nil }})
		for _, event := range events {
			event.ID = run.control(event.ID).ID
			run.view.Dispatch(event)
		}
		close(gate)
		// Nothing below reads a control until the queue has run dry, so what an
		// action sets always reaches its control after the action's end record.
		idle := make(chan struct{})
		run.view.Enqueue(fluidui.Action{Run: func() error { close(idle); return nil }})
		select {
		case <-idle:
		case <-time.After(5 * time.Second):
			t.Fatal("the queue did not settle")
		}
		run.flush()
		shown = append(shown, run.controls())
	}
	state := run.state
	step(fluidui.Event{Type: fluidui.Change, ID: "title", Value: "Lin"})
	step(fluidui.Event{Type: fluidui.Change, ID: "done", Value: true})
	step(fluidui.Event{Type: fluidui.Change, ID: "volume", Value: 30.0})
	step(fluidui.Event{Type: fluidui.Change, ID: "mode", Value: "b"})
	step(fluidui.Event{Type: fluidui.Click, ID: "save"})
	// Two quick clicks with an edit between them each save what they saw.
	step(fluidui.Event{Type: fluidui.Change, ID: "title", Value: "One"}, fluidui.Event{Type: fluidui.Click, ID: "save"},
		fluidui.Event{Type: fluidui.Change, ID: "title", Value: "Two"}, fluidui.Event{Type: fluidui.Click, ID: "save"})
	step(fluidui.Event{Type: fluidui.Click, ID: "fail"})
	// Go changes everything the screen shows.
	state.title.Set("from Go")
	state.done.Set(false)
	state.volume.Set(1000) // beyond the slider's range
	state.mode.Set("a")
	state.status.Set("reset")
	state.shown.Set(false)
	step()

	return parityResult{
		Title: state.title.Get(), Mode: state.mode.Get(), Status: state.status.Get(), Done: state.done.Get(), Volume: state.volume.Get(),
		Saved: state.saved, Shown: shown, Records: normalised(run.r),
	}
}

type controlState struct {
	Text, Choice    string
	Checked, Hidden bool
	Value           float64
}

func (run parityRun) controls() map[string]controlState {
	shown := map[string]controlState{}
	for _, id := range []string{"title", "done", "volume", "mode", "status", "save", "fail"} {
		w := run.control(id)
		state := controlState{Text: w.Text, Choice: w.Choice, Checked: w.Checked, Value: w.Value, Hidden: w.Hidden}
		if id == "volume" {
			state.Text = "" // the compiler leaves the default value here, and a slider draws no text
		}
		shown[id] = state
	}
	return shown
}

type parityResult struct {
	Title, Mode, Status string
	Done                bool
	Volume              float64
	Saved               []string
	Shown               []map[string]controlState
	Records             []viewtrace.Record
}

// normalised drops what differs between any two runs: when things happened.
func normalised(r *viewtrace.Recorder) []viewtrace.Record {
	var records []viewtrace.Record
	for _, record := range r.Since(0, 0).Records {
		if record.Kind == viewtrace.KindSession {
			continue
		}
		record.Time, record.Duration = 0, 0
		records = append(records, record)
	}
	return records
}

const parityView = `{"id": "title", "type": "input", "bindings": {"value": {"source": "parity.title", "mode": "twoWay"}}},
  {"id": "done", "type": "checkbox", "bindings": {"checked": {"source": "parity.done", "mode": "twoWay"}}},
  {"id": "volume", "type": "slider", "props": {"min": 0, "max": 100, "step": 1}, "bindings": {"value": {"source": "parity.volume", "mode": "twoWay"}}},
  {"id": "mode", "type": "select", "props": {"options": ["a", "b"]}, "bindings": {"value": {"source": "parity.mode", "mode": "twoWay"}}},
  {"id": "status", "type": "text", "bindings": {"text": {"source": "parity.status", "mode": "oneWay"}, "visible": {"source": "parity.shown", "mode": "oneWay"}}},
  {"id": "save", "type": "button", "props": {"label": "Save"}, "events": {"click": "save"}},
  {"id": "fail", "type": "button", "props": {"label": "Fail"}, "events": {"click": "fail"}}`

func runFromJSON(t *testing.T) parityRun {
	t.Helper()
	session := viewtrace.NewSession(viewtrace.SessionCapacity)
	restore := viewtrace.Use(session)
	t.Cleanup(restore)
	state := newParityState()
	b := NewBindings()
	Bind(b, "parity.title", state.title)
	Bind(b, "parity.mode", state.mode)
	Bind(b, "parity.status", state.status)
	Bind(b, "parity.done", state.done)
	Bind(b, "parity.shown", state.shown)
	Bind(b, "parity.volume", state.volume)
	b.ActionWith("save", state.save)
	b.ActionWith("fail", state.fail)
	view, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(wrap(parityView))}}, "a.view.json", b)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	return parityRun{state: state, view: native.UI, r: session.Recorder,
		flush:   func() { native.Update() },
		control: func(id string) *fluidui.Widget { return view.control(id) }}
}

func runFromGo(t *testing.T) parityRun {
	t.Helper()
	session := viewtrace.NewSession(viewtrace.SessionCapacity)
	restore := viewtrace.Use(session)
	t.Cleanup(restore)
	state := newParityState()
	view := fluidui.NewUI()
	t.Cleanup(view.Close)
	view.NameEvents("a.view.json", nil)
	view.OnActionError = func(*fluidui.ActionError) bool { return true }
	err := view.AddTree(fluidui.FlexColumn(
		fluidui.Input().ID("title").BindValue(state.title),
		fluidui.Checkbox().ID("done").BindChecked(state.done),
		fluidui.Slider().ID("volume").BindNumber(state.volume),
		fluidui.Select().ID("mode").Options([]fluidui.SelectOption{{Value: "a", Label: "a"}, {Value: "b", Label: "b"}}).BindValue(state.mode),
		fluidui.Text("").ID("status").BindText(state.status).BindVisible(state.shown),
		fluidui.Button("Save").ID("save").DoWith(state.save),
		fluidui.Button("Fail").ID("fail").DoWith(state.fail),
	).ID("root"))
	if err != nil {
		t.Fatal(err)
	}
	return parityRun{state: state, view: view, r: session.Recorder,
		flush: func() { view.Flush() },
		control: func(id string) *fluidui.Widget {
			w, ok := view.Lookup(id)
			if !ok {
				t.Fatalf("no widget %q", id)
			}
			return w
		}}
}

// A screen built in Go and the same screen in a view file are one system. Driven
// by the same events, they must end in the same state, having shown the same
// things, and leave the same recording, to the last cause and value.
func TestAViewAndGoBehaveTheSame(t *testing.T) {
	fromJSON := runFromJSON(t).drive(t)
	fromGo := runFromGo(t).drive(t)

	if fromGo.Title != "from Go" || fromGo.Volume != 1000 || fromGo.Status != "reset" || !reflect.DeepEqual(fromGo.Saved, []string{"Lin", "One", "Two"}) {
		t.Fatalf("the script did not do what it says: %+v", fromGo)
	}
	if last := fromGo.Shown[len(fromGo.Shown)-1]; last["volume"].Value != 100 || last["title"].Text != "from Go" || !last["status"].Hidden {
		t.Fatalf("the script did not reach the controls: %+v", last)
	}
	if !reflect.DeepEqual(fromJSON.Saved, fromGo.Saved) {
		t.Errorf("saved %v and %v", fromJSON.Saved, fromGo.Saved)
	}
	json, built := fromJSON, fromGo
	json.Records, built.Records, json.Shown, built.Shown = nil, nil, nil, nil
	if !reflect.DeepEqual(json, built) {
		t.Errorf("state differs:\nview %+v\ngo   %+v", json, built)
	}
	for step := range fromJSON.Shown {
		if !reflect.DeepEqual(fromJSON.Shown[step], fromGo.Shown[step]) {
			t.Errorf("step %d shows:\nview %+v\ngo   %+v", step, fromJSON.Shown[step], fromGo.Shown[step])
		}
	}
	if len(fromJSON.Records) != len(fromGo.Records) {
		t.Errorf("%d records and %d", len(fromJSON.Records), len(fromGo.Records))
	}
	for i := range min(len(fromJSON.Records), len(fromGo.Records)) {
		view, built := fromJSON.Records[i], fromGo.Records[i]
		if !reflect.DeepEqual(view, built) {
			t.Fatalf("record %d differs:\nview %s\ngo   %s", i, describeRecord(view), describeRecord(built))
		}
	}
	kinds := map[viewtrace.Kind]int{}
	for _, record := range fromGo.Records {
		kinds[record.Kind]++
	}
	if kinds[viewtrace.KindEvent] < 7 || kinds[viewtrace.KindProperty] < 6 || kinds[viewtrace.KindControl] < 6 || kinds[viewtrace.KindAction] != 8 {
		t.Fatalf("the recording is thinner than the script: %v", kinds)
	}
}

func describeRecord(record viewtrace.Record) string {
	values := func(value *viewtrace.Value) any {
		if value == nil {
			return nil
		}
		return value.Data
	}
	return fmt.Sprintf("%+v value=%v before=%v after=%v in=%v out=%v", record, values(record.Value), values(record.Before), values(record.After), values(record.In), values(record.Out))
}
