//go:build !production

package view

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type traceRecord = viewtrace.Record

// recorded returns bindings that record, as enabling it does before registration.
func recorded(t testing.TB) (*Bindings, *viewtrace.Recorder) {
	return recordedIn(t, viewtrace.SessionCapacity)
}

func recordedIn(t testing.TB, capacity int) (*Bindings, *viewtrace.Recorder) {
	return recording(t, viewtrace.NewSession(capacity))
}

// recording makes session the process's recording for the rest of the test.
func recording(t testing.TB, session *viewtrace.Session) (*Bindings, *viewtrace.Recorder) {
	t.Cleanup(session.Close) // after Use's restore: the file goes before its folder does
	t.Cleanup(viewtrace.Use(session))
	return NewBindings(), session.Recorder
}

func held(r *viewtrace.Recorder) []traceRecord {
	var records []traceRecord
	var since uint64
	for {
		page := r.Since(since, 0)
		if len(page.Records) == 0 {
			return records
		}
		records, since = append(records, page.Records...), page.Next
	}
}

func matching(r *viewtrace.Recorder, match func(traceRecord) bool) []traceRecord {
	records := held(r)
	return slices.DeleteFunc(records, func(record traceRecord) bool { return !match(record) })
}

func ofKind(r *viewtrace.Recorder, kind viewtrace.Kind) []traceRecord {
	return matching(r, func(record traceRecord) bool { return record.Kind == kind })
}

// await waits for a record from another goroutine.
func await(t *testing.T, r *viewtrace.Recorder, match func(traceRecord) bool) traceRecord {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if found := matching(r, match); len(found) > 0 {
			return found[0]
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("no such record in %+v", held(r))
	return traceRecord{}
}

func awaitEnd(t *testing.T, r *viewtrace.Recorder, action string) traceRecord {
	t.Helper()
	return await(t, r, func(record traceRecord) bool {
		return record.Kind == viewtrace.KindAction && record.Phase == viewtrace.PhaseEnd && record.Name == action
	})
}

func encoded(t *testing.T, r *viewtrace.Recorder) string {
	t.Helper()
	data, err := json.Marshal(held(r))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

const (
	saveButton = `{"id": "save", "type": "button", "props": {"label": "Save"}, "events": {"click": "t.save"}}`
	statusText = `{"id": "status", "type": "text", "bindings": {"text": {"source": "t.status", "mode": "oneWay"}}}`
	nameInput  = `{"id": "name", "type": "input", "bindings": {"value": {"source": "t.name", "mode": "twoWay"}}}`
)

func TestEventRecord(t *testing.T) {
	b, r := recorded(t)
	h := mountNodes(t, b, `{"id": "go", "type": "button", "props": {"label": "Go"}}`,
		`{"id": "text", "type": "input"}`, `{"id": "tick", "type": "checkbox"}`)
	h.press(h.view.control("go").ID)
	h.native.UI.Dispatch(fluidui.Event{Type: fluidui.Change, ID: h.view.control("text").ID, Value: "typed"})
	h.native.UI.Dispatch(fluidui.Event{Type: fluidui.Change, ID: h.view.control("tick").ID, Value: true})
	h.native.UI.Dispatch(fluidui.Event{Type: fluidui.Scroll, ID: h.view.control("tick").ID})
	events := ofKind(r, viewtrace.KindEvent)
	if len(events) != 3 {
		t.Fatalf("%+v", events)
	}
	click, change, tick := events[0], events[1], events[2]
	if click.View != "a.view.json" || click.Node != "go" || click.Event != "click" || click.Value != nil {
		t.Fatalf("click %+v", click)
	}
	if change.Node != "text" || change.Event != "change" || change.Value.Data != "typed" || change.Value.Type != "string" {
		t.Fatalf("change %+v %+v", change, change.Value)
	}
	if tick.Value.Data != true {
		t.Fatalf("tick %+v", tick.Value)
	}
}

func TestAColorPickerIsAnEventLikeAnyOther(t *testing.T) {
	b, r := recorded(t)
	h := mountNodes(t, b, `{"id": "tint", "type": "color-picker"}`)
	h.native.UI.Dispatch(fluidui.Event{Type: fluidui.Change, ID: viewdoc.WidgetID("tint"), Value: "#ff0000ff"})
	if events := ofKind(r, viewtrace.KindEvent); len(events) != 1 || events[0].Value.Data != "#ff0000ff" {
		t.Fatalf("%+v", events)
	}
}

func TestAWriteToAControlIsNotAnEvent(t *testing.T) {
	b, r := recorded(t)
	name := fluidui.NewProperty("a")
	Bind(b, "t.name", name)
	h := mountNodes(t, b, nameInput)
	h.native.UI.Quietly(func() {
		h.native.UI.Dispatch(fluidui.Event{Type: fluidui.Change, ID: h.view.control("name").ID, Value: "echo"})
	})
	if events := ofKind(r, viewtrace.KindEvent); len(events) != 0 {
		t.Fatalf("%+v", events)
	}
}

func TestActionRecords(t *testing.T) {
	b, r := recorded(t)
	b.Action("t.good", func() error { time.Sleep(time.Millisecond); return nil })
	b.Action("t.bad", func() error { return errors.New("no disk") })
	b.Action("t.broken", func() error { panic("off the end") })
	h := mountNodes(t, b, `{"id": "good", "type": "button", "events": {"click": "t.good"}}`,
		`{"id": "bad", "type": "button", "events": {"click": "t.bad"}}`, `{"id": "broken", "type": "button", "events": {"click": "t.broken"}}`)
	reported := make(chan error, 2)
	h.view.onError = func(err error) { reported <- err }

	h.press(h.view.control("good").ID)
	good := awaitEnd(t, r, "t.good")
	if good.Duration < int64(time.Millisecond) || good.Error != "" || good.Panic != "" {
		t.Fatalf("good %+v", good)
	}
	start := await(t, r, func(record traceRecord) bool { return record.Seq == good.Cause })
	if start.Kind != viewtrace.KindAction || start.Phase != viewtrace.PhaseStart || start.Name != "t.good" || start.View != "a.view.json" {
		t.Fatalf("start %+v", start)
	}
	event := await(t, r, func(record traceRecord) bool { return record.Seq == start.Cause })
	if event.Kind != viewtrace.KindEvent || event.Node != "good" {
		t.Fatalf("event %+v", event)
	}

	h.press(h.view.control("bad").ID)
	if bad := awaitEnd(t, r, "t.bad"); bad.Error != "no disk" || bad.Panic != "" {
		t.Fatalf("bad %+v", bad)
	}
	h.press(h.view.control("broken").ID)
	if broken := awaitEnd(t, r, "t.broken"); broken.Panic != "off the end" || broken.Error != "" {
		t.Fatalf("broken %+v", broken)
	}
	for _, want := range []string{"no disk", "view action panicked: off the end"} {
		if err := heard(t, reported); err.Error() != want {
			t.Fatalf("the application heard %q, not %q", err, want)
		}
	}
}

func heard(t *testing.T, reported <-chan error) error {
	t.Helper()
	select {
	case err := <-reported:
		return err
	case <-time.After(5 * time.Second):
		t.Fatal("the application heard nothing")
		return nil
	}
}

type explosiveError struct{}

func (explosiveError) Error() string { panic("boom") }

func TestWhatAnActionDoesStillReachesTheApplication(t *testing.T) {
	b, r := recorded(t)
	var failure error = explosiveError{}
	b.Action("t.value", func() error { return failure })
	b.Action("t.exit", func() error { runtime.Goexit(); return nil })
	b.Action("t.after", func() error { return nil })
	h := mountNodes(t, b, `{"id": "value", "type": "button", "events": {"click": "t.value"}}`,
		`{"id": "exit", "type": "button", "events": {"click": "t.exit"}}`, `{"id": "after", "type": "button", "events": {"click": "t.after"}}`)
	reported := make(chan error, 1)
	h.view.onError = func(err error) { reported <- err }
	h.press(h.view.control("value").ID)
	if err := heard(t, reported); !errors.Is(err, failure) {
		t.Fatal("heard a different error")
	}
	if end := awaitEnd(t, r, "t.value"); !strings.Contains(end.Error, "boom") {
		t.Fatalf("end %+v", end)
	}
	h.press(h.view.control("exit").ID)
	if end := awaitEnd(t, r, "t.exit"); end.Panic != "runtime.Goexit" {
		t.Fatalf("end %+v", end)
	}
	h.press(h.view.control("after").ID) // the first one released the lock
	awaitEnd(t, r, "t.after")
}

func TestPropertyRecords(t *testing.T) {
	type mode string
	b, r := recorded(t)
	bound := fluidui.NewProperty("a")
	flag := fluidui.NewProperty(false)
	ratio := fluidui.NewProperty(.25)
	list := fluidui.NewProperty([]string{"x"})
	defined := fluidui.NewProperty(mode("slow"))
	Bind(b, "t.unused", bound)
	BindReadOnly(b, "t.flag", flag)
	Bind(b, "t.ratio", ratio)
	Bind(b, "t.list", list)
	Bind(b, "t.mode", defined)
	bound.Set("b")
	bound.Set("b") // not a change
	flag.Set(true)
	ratio.Set(.5)
	list.Set([]string{"x", "y"})
	defined.Set("fast")
	changes := ofKind(r, viewtrace.KindProperty)
	if len(changes) != 5 {
		t.Fatalf("%+v", changes)
	}
	for i, want := range []struct {
		name          string
		before, after any
	}{
		{"t.unused", "a", "b"}, {"t.flag", false, true}, {"t.ratio", .25, .5},
		{"t.list", []string{"x"}, []string{"x", "y"}}, {"t.mode", "slow", "fast"},
	} {
		got := changes[i]
		if got.Name != want.name || fmt.Sprint(got.Before.Data) != fmt.Sprint(want.before) || fmt.Sprint(got.After.Data) != fmt.Sprint(want.after) {
			t.Errorf("%d: %+v %+v %+v", i, got, got.Before, got.After)
		}
		if got.Attribution != viewtrace.Background || got.Cause != 0 || got.View != "" {
			t.Errorf("%d: %+v", i, got)
		}
	}
}

func TestAPropertyIsRecordedOnceUnderItsFirstName(t *testing.T) {
	b, r := recorded(t)
	shared := fluidui.NewProperty("a")
	Bind(b, "t.first", shared)
	Bind(b, "t.second", shared)
	shared.Set("b")
	if changes := ofKind(r, viewtrace.KindProperty); len(changes) != 1 || changes[0].Name != "t.first" {
		t.Fatalf("%+v", changes)
	}
}

func TestATwoWayWriteIsCertain(t *testing.T) {
	b, r := recorded(t)
	name := fluidui.NewProperty("Ada")
	Bind(b, "t.name", name)
	h := mountNodes(t, b, nameInput)
	h.native.UI.Dispatch(fluidui.Event{Type: fluidui.Change, ID: h.view.control("name").ID, Value: "Lin"})
	event := ofKind(r, viewtrace.KindEvent)[0]
	change := ofKind(r, viewtrace.KindProperty)[0]
	if change.Attribution != viewtrace.Certain || change.Cause != event.Seq || change.View != "a.view.json" || change.Before.Data != "Ada" || change.After.Data != "Lin" {
		t.Fatalf("%+v", change)
	}
}

func TestASetDuringAnActionIsOnlyDuringIt(t *testing.T) {
	b, r := recorded(t)
	status := fluidui.NewProperty("idle")
	Bind(b, "t.status", status)
	entered, release := make(chan struct{}), make(chan struct{})
	b.Action("t.save", func() error {
		close(entered)
		<-release
		return nil
	})
	h := mountNodes(t, b, saveButton)
	h.press(h.view.control("save").ID)
	<-entered
	status.Set("from anywhere") // the action, or any goroutine: nothing can say
	close(release)
	awaitEnd(t, r, "t.save")
	start := ofKind(r, viewtrace.KindAction)[0]
	change := ofKind(r, viewtrace.KindProperty)[0]
	if change.Attribution != viewtrace.During || change.Cause != start.Seq || change.View != "a.view.json" {
		t.Fatalf("%+v", change)
	}
}

func TestAWatcherSettingDuringAnEventIsDuringIt(t *testing.T) {
	b, r := recorded(t)
	name, shout := fluidui.NewProperty("a"), fluidui.NewProperty("A")
	Bind(b, "t.name", name)
	Bind(b, "t.shout", shout)
	name.Watch(func(value string) { shout.Set(strings.ToUpper(value)) })
	h := mountNodes(t, b, nameInput)
	h.native.UI.Dispatch(fluidui.Event{Type: fluidui.Change, ID: h.view.control("name").ID, Value: "b"})
	event := ofKind(r, viewtrace.KindEvent)[0]
	changes := ofKind(r, viewtrace.KindProperty)
	if len(changes) != 2 || changes[0].Name != "t.name" || changes[1].Name != "t.shout" || changes[0].Seq > changes[1].Seq {
		t.Fatalf("a cause came after its effect: %+v", changes)
	}
	if changes[1].Attribution != viewtrace.During || changes[1].Cause != event.Seq {
		t.Fatalf("%+v", changes[1])
	}
}

func TestABackgroundSetReachesItsControls(t *testing.T) {
	b, r := recorded(t)
	status := fluidui.NewProperty("idle")
	Bind(b, "t.status", status)
	h := mountNodes(t, b, statusText)
	done := make(chan struct{})
	go func() {
		defer close(done)
		status.Set("working")
	}()
	<-done
	h.settle()
	if got := h.view.control("status").Text; got != "working" {
		t.Fatalf("control shows %q", got)
	}
	change := ofKind(r, viewtrace.KindProperty)[0]
	if change.Attribution != viewtrace.Background || change.Cause != 0 {
		t.Fatalf("%+v", change)
	}
	control := ofKind(r, viewtrace.KindControl)
	if len(control) != 1 || control[0].Cause != change.Seq || control[0].View != "a.view.json" || control[0].Node != "status" ||
		control[0].Target != "text" || control[0].Name != "t.status" || control[0].Phase != viewtrace.PhaseApplied {
		t.Fatalf("%+v", control)
	}
}

func TestAFocusedFieldTakesItsValueLater(t *testing.T) {
	b, r := recorded(t)
	name := fluidui.NewProperty("Ada")
	Bind(b, "t.name", name)
	h := mountNodes(t, b, nameInput)
	control := h.view.control("name")
	if err := h.native.UI.Focus(control.ID); err != nil {
		t.Fatal(err)
	}
	name.Set("Lin")
	h.settle()
	records := ofKind(r, viewtrace.KindControl)
	if len(records) != 1 || records[0].Phase != viewtrace.PhaseDeferred || control.Text == "Lin" {
		t.Fatalf("%+v, showing %q", records, control.Text)
	}
}

func TestChainFromAClickToAControl(t *testing.T) {
	b, r := recorded(t)
	status := fluidui.NewProperty("idle")
	Bind(b, "t.status", status)
	b.Action("t.save", func() error {
		status.Set("saved")
		return nil
	})
	h := mountNodes(t, b, saveButton, statusText)
	h.press(h.view.control("save").ID) // a pointer press through hit testing
	awaitEnd(t, r, "t.save")
	h.settle()
	if got := h.view.control("status").Text; got != "saved" {
		t.Fatalf("control shows %q", got)
	}

	records := map[uint64]traceRecord{}
	for _, record := range held(r) {
		records[record.Seq] = record
	}
	var chain []string
	for record := ofKind(r, viewtrace.KindControl)[0]; ; record = records[record.Cause] {
		chain = append(chain, fmt.Sprintf("%s:%s%s", record.Kind, record.Name, record.Node))
		if record.Cause == 0 {
			break
		}
		if record.Cause >= record.Seq {
			t.Fatalf("%d is caused by the later %d", record.Seq, record.Cause)
		}
	}
	want := []string{"control:t.statusstatus", "property:t.status", "action:t.save", "event:save"}
	if !slices.Equal(chain, want) {
		t.Fatalf("chain %q", chain)
	}
	change := ofKind(r, viewtrace.KindProperty)[0]
	if change.Before.Data != "idle" || change.After.Data != "saved" || change.Attribution != viewtrace.During {
		t.Fatalf("%+v", change)
	}
	for _, record := range ofKind(r, viewtrace.KindControl) {
		if record.Time < change.Time {
			t.Fatalf("control at %d before the property at %d", record.Time, change.Time)
		}
	}
}

func TestComponentRecord(t *testing.T) {
	b, r := recorded(t)
	if err := b.RegisterComponent("stat-tile", []byte(tile)); err != nil {
		t.Fatal(err)
	}
	h := mountNodes(t, b, `{"id": "t", "type": "stat-tile", "events": {"press": "t.fire"}}`)
	h.native.UI.Dispatch(fluidui.Event{ID: viewdoc.WidgetID("t/open"), Type: fluidui.Click})
	h.expectFired("t.fire")
	event := ofKind(r, viewtrace.KindEvent)[0]
	raised := ofKind(r, viewtrace.KindComponent)
	if len(raised) != 1 || raised[0].Name != "stat-tile" || raised[0].Node != "t" || raised[0].Event != "press" ||
		raised[0].Action != "t.fire" || raised[0].Cause != event.Seq || raised[0].View != "a.view.json" {
		t.Fatalf("%+v", raised)
	}
}

func TestComponentRecordWithoutAnAction(t *testing.T) {
	b, r := recorded(t)
	if err := b.RegisterComponent("stat-tile", []byte(tile)); err != nil {
		t.Fatal(err)
	}
	h := mountNodes(t, b, `{"id": "t", "type": "stat-tile"}`)
	h.native.UI.Dispatch(fluidui.Event{ID: viewdoc.WidgetID("t/open"), Type: fluidui.Click})
	if raised := ofKind(r, viewtrace.KindComponent); len(raised) != 1 || raised[0].Action != "" {
		t.Fatalf("%+v", raised)
	}
}

func TestReloadRecords(t *testing.T) {
	b, r := recorded(t)
	files := fstest.MapFS{"a.view.json": {Data: []byte(wrap(`{"id": "title", "type": "heading", "props": {"text": "One"}}`))}}
	view, err := LoadView(files, "a.view.json", b)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	reload := func(source string) traceRecord {
		t.Helper()
		files["a.view.json"].Data = []byte(source)
		view.requestReload()
		native.Update()
		reloads := ofKind(r, viewtrace.KindReload)
		return reloads[len(reloads)-1]
	}
	if got := reload(string(files["a.view.json"].Data)); got.Phase != viewtrace.PhaseUnchanged || got.View != "a.view.json" {
		t.Fatalf("same file: %+v", got)
	}
	if got := reload(wrap(`{"id": "title", "type": "heading", "props": {"text": "Two"}}`)); got.Phase != viewtrace.PhaseApplied || got.Reason == "" {
		t.Fatalf("changed file: %+v", got)
	}
	if got := reload(`{"broken`); got.Phase != viewtrace.PhaseRefused || !strings.Contains(got.Reason, "invalid JSON") {
		t.Fatalf("broken file: %+v", got)
	}
	if got := reload(wrap(`{"id": "x", "type": "nonsense"}`)); got.Phase != viewtrace.PhaseRefused || !strings.Contains(got.Reason, "nonsense") {
		t.Fatalf("unknown type: %+v", got)
	}
}

func TestReloadOfARegisteredComponentSaysSo(t *testing.T) {
	b, r := recorded(t)
	if err := b.RegisterComponent("stat-tile", []byte(tile)); err != nil {
		t.Fatal(err)
	}
	h := mountNodes(t, b, `{"id": "t", "type": "stat-tile"}`)
	if err := b.RegisterComponent("stat-tile", []byte(strings.ReplaceAll(tile, `"{caption}"`, `"Hello {caption}"`))); err != nil {
		t.Fatal(err)
	}
	h.settle()
	reloads := ofKind(r, viewtrace.KindReload)
	if len(reloads) != 1 || reloads[0].Reason != "a component was registered" || reloads[0].Phase != viewtrace.PhaseApplied {
		t.Fatalf("%+v", reloads)
	}
}

func TestViewsSharingBindingsShareOneTimeline(t *testing.T) {
	b, r := recorded(t)
	status := fluidui.NewProperty("idle")
	Bind(b, "t.status", status)
	entered := make(chan struct{}, 2)
	release := make(chan struct{})
	b.Action("t.save", func() error {
		entered <- struct{}{}
		<-release
		return nil
	})
	files := fstest.MapFS{
		"one.view.json": {Data: []byte(wrap(saveButton, statusText))},
		"two.view.json": {Data: []byte(wrap(saveButton, statusText))},
	}
	var views [2]*View
	for i, name := range []string{"one.view.json", "two.view.json"} {
		view, err := LoadView(files, name, b)
		if err != nil {
			t.Fatal(err)
		}
		mountedView(t, view)
		views[i] = view
	}
	for _, view := range views {
		view.native.UI.Dispatch(fluidui.Event{Type: fluidui.Click, ID: view.control("save").ID})
	}
	<-entered
	<-entered // each view runs its own actions, so these overlap
	status.Set("saved")
	close(release)
	for _, view := range views {
		view.native.Update()
	}
	await(t, r, func(record traceRecord) bool {
		return len(matching(r, func(end traceRecord) bool { return end.Phase == viewtrace.PhaseEnd })) == 2
	})
	starts := matching(r, func(record traceRecord) bool { return record.Phase == viewtrace.PhaseStart })
	change := ofKind(r, viewtrace.KindProperty)[0]
	if change.Attribution != viewtrace.During || change.Cause != starts[1].Seq || !slices.Equal(change.Also, []uint64{starts[0].Seq}) {
		t.Fatalf("%+v, starts %+v", change, starts)
	}
	shown := map[string]bool{}
	for _, record := range ofKind(r, viewtrace.KindControl) {
		if record.Cause != change.Seq {
			t.Fatalf("%+v", record)
		}
		shown[record.View] = true
	}
	if !shown["one.view.json"] || !shown["two.view.json"] {
		t.Fatalf("control records in %v", shown)
	}
	seen := map[string]bool{}
	for _, record := range ofKind(r, viewtrace.KindEvent) {
		seen[record.View] = true
	}
	if len(seen) != 2 {
		t.Fatalf("events in %v", seen)
	}
}

const passwordInput = `{"id": "pass", "type": "input", "props": {"inputType": "password"},
  "bindings": {"value": {"source": "t.pass", "mode": "twoWay"}}, "events": {"change": "t.fire"}}`

func TestAPasswordIsNeverStored(t *testing.T) {
	b, r := recorded(t)
	pass := fluidui.NewProperty("")
	Bind(b, "t.pass", pass)
	h := mountNodes(t, b, passwordInput)
	control := h.view.control("pass")
	h.native.UI.Dispatch(fluidui.Event{Type: fluidui.Change, ID: control.ID, Value: "hunter2"})
	h.expectFired("t.fire")
	if pass.Get() != "hunter2" {
		t.Fatal("redaction changed the application")
	}
	pass.Set("correct horse")
	h.settle()
	if trace := encoded(t, r); strings.Contains(trace, "hunter2") || strings.Contains(trace, "correct horse") {
		t.Fatalf("stored: %s", trace)
	}
	event := ofKind(r, viewtrace.KindEvent)[0]
	if !event.Redacted || event.Value != nil {
		t.Fatalf("%+v", event)
	}
	changes := ofKind(r, viewtrace.KindProperty)
	if len(changes) != 2 {
		t.Fatalf("%+v", changes)
	}
	for _, change := range changes {
		if !change.Redacted || change.Before != nil || change.After != nil {
			t.Fatalf("%+v", change)
		}
	}
	if changes[0].Cause != event.Seq || changes[0].Attribution != viewtrace.Certain {
		t.Fatalf("redaction lost the chain: %+v", changes[0])
	}
}

func TestAnUnboundPasswordEventIsRedacted(t *testing.T) {
	b, r := recorded(t)
	h := mountNodes(t, b, `{"id": "pass", "type": "input", "props": {"inputType": "password"}, "events": {"change": "t.fire"}}`)
	h.native.UI.Dispatch(fluidui.Event{Type: fluidui.Change, ID: h.view.control("pass").ID, Value: "hunter2"})
	h.expectFired("t.fire")
	if trace := encoded(t, r); strings.Contains(trace, "hunter2") {
		t.Fatalf("stored: %s", trace)
	}
}

func TestOtherControlsOfASecretPropertyAreRedacted(t *testing.T) {
	b, r := recorded(t)
	pass := fluidui.NewProperty("")
	Bind(b, "t.pass", pass)
	h := mountNodes(t, b, passwordInput, `{"id": "plain", "type": "textarea", "bindings": {"value": {"source": "t.pass", "mode": "twoWay"}}}`)
	h.native.UI.Dispatch(fluidui.Event{Type: fluidui.Change, ID: h.view.control("plain").ID, Value: "hunter2"})
	if trace := encoded(t, r); strings.Contains(trace, "hunter2") {
		t.Fatalf("stored: %s", trace)
	}
}

func TestAPasswordInsideAComponentIsSecret(t *testing.T) {
	b, r := recorded(t)
	pass := fluidui.NewProperty("")
	Bind(b, "t.pass", pass)
	const field = `{"version": 1, "props": [{"name": "secret"}], "root": {"id": "box", "type": "column", "children": [
	  {"id": "pass", "type": "input", "props": {"inputType": "password", "value": "{secret}"}}]}}`
	if err := b.RegisterComponent("secret-field", []byte(field)); err != nil {
		t.Fatal(err)
	}
	h := mountNodes(t, b, `{"id": "login", "type": "secret-field", "bindings": {"secret": {"source": "t.pass", "mode": "twoWay"}}}`)
	h.native.UI.Dispatch(fluidui.Event{Type: fluidui.Change, ID: h.view.control("login/pass").ID, Value: "hunter2"})
	if pass.Get() != "hunter2" {
		t.Fatal("the fixture did not write through the component")
	}
	if trace := encoded(t, r); strings.Contains(trace, "hunter2") {
		t.Fatalf("stored: %s", trace)
	}
}

func TestMarkSecret(t *testing.T) {
	b, r := recorded(t)
	before, after := fluidui.NewProperty("a"), fluidui.NewProperty("b")
	before.MarkSecret()
	Bind(b, "t.before", before)
	Bind(b, "t.after", after)
	before.Set("token-one")
	after.Set("token-two")
	after.MarkSecret() // what was already recorded goes too
	after.Set("token-three")
	if trace := encoded(t, r); strings.Contains(trace, "token") {
		t.Fatalf("stored: %s", trace)
	}
	for _, change := range ofKind(r, viewtrace.KindProperty) {
		if !change.Redacted {
			t.Fatalf("%+v", change)
		}
	}
}

func TestASetRacingToBecomeSecretIsNotKept(t *testing.T) {
	for range 200 {
		b, r := recordedIn(t, 64)
		token := fluidui.NewProperty("")
		Bind(b, "t.token", token)
		var writer sync.WaitGroup
		writer.Go(func() {
			for i := range 16 {
				token.Set(fmt.Sprint("token-", i))
			}
		})
		b.properties["t.token"].markSecret()
		writer.Wait()
		if trace := encoded(t, r); strings.Contains(trace, "token-") {
			t.Fatalf("stored: %s", trace)
		}
	}
}

func TestMarkSecretCoversItsEvents(t *testing.T) {
	b, r := recorded(t)
	token := fluidui.NewProperty("")
	token.MarkSecret()
	Bind(b, "t.name", token)
	h := mountNodes(t, b, nameInput)
	h.native.UI.Dispatch(fluidui.Event{Type: fluidui.Change, ID: h.view.control("name").ID, Value: "token-one"})
	if trace := encoded(t, r); strings.Contains(trace, "token-one") {
		t.Fatalf("stored: %s", trace)
	}
}

func TestAReloadMakingAFieldSecretScrubsWhatWasHeld(t *testing.T) {
	b, r := recorded(t)
	name := fluidui.NewProperty("Ada")
	Bind(b, "t.name", name)
	files := fstest.MapFS{"a.view.json": {Data: []byte(wrap(nameInput))}}
	view, err := LoadView(files, "a.view.json", b)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	native.UI.Dispatch(fluidui.Event{Type: fluidui.Change, ID: view.control("name").ID, Value: "hunter2"})
	if !strings.Contains(encoded(t, r), "hunter2") {
		t.Fatal("the fixture recorded nothing to scrub")
	}
	files["a.view.json"].Data = []byte(wrap(strings.Replace(nameInput, `"type": "input"`, `"type": "input", "props": {"inputType": "password"}`, 1)))
	view.requestReload()
	native.Update()
	native.UI.Dispatch(fluidui.Event{Type: fluidui.Change, ID: view.control("name").ID, Value: "correct horse"})
	if trace := encoded(t, r); strings.Contains(trace, "hunter2") || strings.Contains(trace, "correct horse") || strings.Contains(trace, "Ada") {
		t.Fatalf("stored: %s", trace)
	}
}

// fileSession records to a file, as WAILS_FLUIDUI_TRACE does.
func fileSession(t *testing.T) (*Bindings, *viewtrace.Recorder, string) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "trace.jsonl")
	t.Setenv(viewtrace.FileEnv, file)
	bindings, recorder := recording(t, viewtrace.FromEnv())
	return bindings, recorder, file
}

func awaitFile(t *testing.T, file, text string) string {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		data, _ := os.ReadFile(file)
		if strings.Contains(string(data), text) {
			return string(data)
		}
		if time.Now().After(deadline) {
			t.Fatalf("%q never reached the file: %s", text, data)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func TestAPasswordSetBeforeTheViewLoadsNeverReachesTheFile(t *testing.T) {
	b, r, file := fileSession(t)
	pass, status := fluidui.NewProperty(""), fluidui.NewProperty("idle")
	Bind(b, "t.pass", pass)
	Bind(b, "t.status", status)
	pass.Set("hunter2") // nothing yet says this is secret
	if !strings.Contains(encoded(t, r), "hunter2") {
		t.Fatal("the fixture recorded nothing to protect")
	}
	if _, err := os.Stat(file); err == nil {
		t.Fatal("the file started before anything was known to be secret")
	}
	h := mountNodes(t, b, passwordInput, statusText)
	h.settle()
	status.Set("sentinel")
	trace := awaitFile(t, file, "sentinel")
	if strings.Contains(trace, "hunter2") || strings.Contains(encoded(t, r), "hunter2") {
		t.Fatalf("stored: %s", trace)
	}
}

func TestAPasswordInAViewNotYetOpenIsSecretFromTheStart(t *testing.T) {
	b, r, file := fileSession(t)
	pass, status := fluidui.NewProperty(""), fluidui.NewProperty("idle")
	Bind(b, "t.pass", pass)
	Bind(b, "t.status", status)
	pass.Set("hunter2")
	files := fstest.MapFS{
		"main.view.json":  {Data: []byte(wrap(statusText))},
		"login.view.json": {Data: []byte(wrap(`{"id": "pass", "type": "input", "props": {"inputType": "password"}, "bindings": {"value": {"source": "t.pass", "mode": "twoWay"}}}`))},
	}
	if _, err := LoadView(files, "main.view.json", b); err != nil {
		t.Fatal(err)
	}
	pass.Set("correct horse")
	status.Set("sentinel")
	trace := awaitFile(t, file, "sentinel")
	if strings.Contains(trace, "hunter2") || strings.Contains(trace, "correct horse") || strings.Contains(encoded(t, r), "hunter2") {
		t.Fatalf("stored: %s", trace)
	}
}

func TestTheFileIsJSONLinesAndAppends(t *testing.T) {
	file := filepath.Join(t.TempDir(), "trace.jsonl")
	t.Setenv(viewtrace.FileEnv, file)
	if err := os.WriteFile(file, []byte(`{"seq":1,"kind":"session"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	b, _ := recording(t, viewtrace.FromEnv())
	status := fluidui.NewProperty("idle")
	Bind(b, "t.status", status)
	h := mountNodes(t, b, statusText)
	status.Set("working")
	h.settle()
	trace := awaitFile(t, file, `"kind":"control"`)
	lines := strings.Split(strings.TrimSpace(trace), "\n")
	if len(lines) != 4 {
		t.Fatalf("%q", lines)
	}
	var change traceRecord
	if err := json.Unmarshal([]byte(lines[2]), &change); err != nil {
		t.Fatal(err)
	}
	if change.Kind != viewtrace.KindProperty || change.After.Data != "working" {
		t.Fatalf("%+v", change)
	}
}

func TestLongValuesAreCut(t *testing.T) {
	b, r := recorded(t)
	text, list := fluidui.NewProperty(""), fluidui.NewProperty([]string(nil))
	Bind(b, "t.text", text)
	Bind(b, "t.list", list)
	text.Set(strings.Repeat("x", 1<<20))
	long := make([]string, 100_000)
	list.Set(long)
	page := r.Since(0, 0)
	if page.Truncated != 2 {
		t.Fatalf("truncated = %d", page.Truncated)
	}
	changes := ofKind(r, viewtrace.KindProperty)
	if after := changes[0].After; len(after.Data.(string)) != viewtrace.MaxBytes || after.Length != 1<<20 {
		t.Fatalf("%d bytes, length %d", len(after.Data.(string)), after.Length)
	}
	if after := changes[1].After; len(after.Data.([]string)) >= len(long) || after.Length != len(long) {
		t.Fatalf("%d items, length %d", len(after.Data.([]string)), after.Length)
	}
	if got := len(text.Get()); got != 1<<20 {
		t.Fatalf("the property holds %d bytes", got)
	}
}

func TestTheRingForgetsTheOldest(t *testing.T) {
	b, r := recordedIn(t, 8)
	count := fluidui.NewProperty(0.)
	Bind(b, "t.count", count)
	for i := range 100 {
		count.Set(float64(i + 1))
	}
	page := r.Since(0, 0)
	if len(page.Records) != 8 || page.Dropped != 93 || page.Missed != 93 || page.Latest != 101 {
		t.Fatalf("%+v", page)
	}
	if got := page.Records[7].After.Data; got != 100. {
		t.Fatalf("last = %v", got)
	}
}

func TestBeforeAndAfterFollowEachOtherUnderContention(t *testing.T) {
	b, r := recorded(t)
	value := fluidui.NewProperty("start")
	Bind(b, "t.value", value)
	h := mountNodes(t, b, `{"id": "shown", "type": "text", "bindings": {"text": {"source": "t.value", "mode": "oneWay"}}}`)
	var writers sync.WaitGroup
	for writer := range 8 {
		writers.Go(func() {
			for i := range 200 {
				value.Set(fmt.Sprint(writer, "-", i))
			}
		})
	}
	stop := make(chan struct{})
	var reader sync.WaitGroup
	reader.Go(func() {
		var since uint64
		for {
			select {
			case <-stop:
				return
			default:
				since = r.Since(since, 10).Next
			}
		}
	})
	for range 50 {
		h.native.Update() // the render thread keeps drawing throughout
	}
	writers.Wait()
	close(stop)
	reader.Wait()
	h.settle()
	changes := ofKind(r, viewtrace.KindProperty)
	if len(changes) != 1600 {
		t.Fatalf("%d changes", len(changes))
	}
	for i := 1; i < len(changes); i++ {
		if changes[i].Before.Data != changes[i-1].After.Data {
			t.Fatalf("change %d starts from %v, not %v", i, changes[i].Before.Data, changes[i-1].After.Data)
		}
	}
	if got := changes[len(changes)-1].After.Data; got != value.Get() {
		t.Fatalf("last record %v, property %q", got, value.Get())
	}
}

func TestWatchersMayUseThePropertyWhileRecording(t *testing.T) {
	b, r := recorded(t)
	value := fluidui.NewProperty(0.)
	Bind(b, "t.value", value)
	value.Watch(func(current float64) {
		if value.Get() < 3 {
			value.Set(current + 1)
		}
	})
	done := make(chan struct{})
	go func() {
		defer close(done)
		value.Set(1)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("a watcher deadlocked")
	}
	if changes := ofKind(r, viewtrace.KindProperty); len(changes) != 3 {
		t.Fatalf("%+v", changes)
	}
}

func TestOffCostsNothing(t *testing.T) {
	b := NewBindings()
	if b.trace.session != nil {
		t.Skip("recording is on in this environment")
	}
	alternating := func(p *fluidui.Property[string]) func() {
		flip := false
		return func() {
			flip = !flip
			if flip {
				p.Set("b")
			} else {
				p.Set("a")
			}
		}
	}
	plain, bound := fluidui.NewProperty("a"), fluidui.NewProperty("a")
	Bind(b, "t.bound", bound)
	base := testing.AllocsPerRun(1000, alternating(plain))
	if got := testing.AllocsPerRun(1000, alternating(bound)); got != base {
		t.Fatalf("a registered property costs %v allocations, an unregistered one %v", got, base)
	}

	on, _ := recorded(t)
	traced := fluidui.NewProperty("a")
	Bind(on, "t.traced", traced)
	if got := testing.AllocsPerRun(100, alternating(traced)); got <= base {
		t.Fatalf("recording costs %v allocations and off %v, so this test measures nothing", got, base)
	}

	t.Cleanup(viewtrace.Use(nil))
	h := mountNodes(t, b, `{"id": "x", "type": "input"}`)
	event := fluidui.Event{Type: fluidui.Change, ID: viewdoc.WidgetID("x"), Value: "text"}
	if got := testing.AllocsPerRun(1000, func() { h.native.UI.Dispatch(event) }); got != 0 {
		t.Fatalf("delivering an event costs %v allocations", got)
	}
	if got := testing.AllocsPerRun(1000, func() { h.view.trace.reload(h.view, nil, nil) }); got != 0 {
		t.Fatalf("the other hooks cost %v allocations", got)
	}
}

func TestRecordingIsOffUnlessAsked(t *testing.T) {
	t.Setenv(viewtrace.FileEnv, "")
	t.Setenv(LiveAutomationEnv, "")
	if viewtrace.FromEnv() != nil {
		t.Fatal("recording with nothing set")
	}
	t.Setenv(LiveAutomationEnv, "127.0.0.1:8765")
	if session := viewtrace.FromEnv(); session == nil || session.File != "" {
		t.Fatalf("with MCP: %+v", session)
	}
	t.Setenv(LiveAutomationEnv, "")
	t.Setenv(viewtrace.FileEnv, "trace.jsonl")
	if session := viewtrace.FromEnv(); session == nil || session.File != "trace.jsonl" {
		t.Fatalf("with a file: %+v", session)
	}
}

func TestOneProcessHasOneRecordingAndToolsAreNotPartOfIt(t *testing.T) {
	session := viewtrace.NewSession(8)
	t.Cleanup(viewtrace.Use(session))
	if NewBindings().trace.session != session || NewBindings().trace.session != session {
		t.Fatal("bindings did not join the recording")
	}
	listed, err := ManifestBindings([]byte(`{"version": 1, "properties": [{"name": "t.name", "type": "string"}], "actions": []}`))
	if err != nil {
		t.Fatal(err)
	}
	if listed.trace.session != nil {
		t.Fatal("a tool's stand-in bindings would write to the application's trace")
	}
}

func BenchmarkPropertySetRecording(b *testing.B) {
	bindings, _ := recorded(b)
	benchSet(b, bindings)
}

func BenchmarkEventDeliveryRecording(b *testing.B) {
	bindings, _ := recorded(b)
	benchDelivery(b, bindings)
}

func TestAProductionBuildHasNoRecorder(t *testing.T) {
	dependencies := func(tags ...string) string {
		t.Helper()
		out, err := exec.Command("go", append(append([]string{"list"}, tags...), "-deps", ".")...).Output()
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}
	for _, unwanted := range []string{"internal/fluidui/viewtrace", "internal/fluidui/automation"} {
		if !strings.Contains(dependencies(), unwanted) {
			t.Fatal("this test looks for the wrong package")
		}
		if strings.Contains(dependencies("-tags", "production"), unwanted) {
			t.Fatal("a production build links " + unwanted)
		}
	}
}
