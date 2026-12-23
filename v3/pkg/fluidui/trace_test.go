//go:build !production

package fluidui

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
)

func recordingRun(t *testing.T) *viewtrace.Recorder {
	t.Helper()
	session := viewtrace.NewSession(1000)
	t.Cleanup(viewtrace.Use(session))
	return session.Recorder
}

func held(r *viewtrace.Recorder, kind viewtrace.Kind) []viewtrace.Record {
	return slices.DeleteFunc(r.Since(0, 0).Records, func(record viewtrace.Record) bool { return record.Kind != kind })
}

func awaitActionEnd(t *testing.T, r *viewtrace.Recorder, name string) viewtrace.Record {
	t.Helper()
	deadline := time.Now().Add(patience)
	for time.Now().Before(deadline) {
		for _, record := range held(r, viewtrace.KindAction) {
			if record.Phase == viewtrace.PhaseEnd && record.Name == name {
				return record
			}
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("no end for %s in %+v", name, r.Since(0, 0).Records)
	return viewtrace.Record{}
}

func TestAGoBuiltUIIsRecorded(t *testing.T) {
	r := recordingRun(t)
	title := NewProperty("Ada")
	view := mountTree(t, idInput("title").BindValue(title), idText("copy", "").BindText(title),
		idButton("save", "Save").DoWith(With(title, func(string) error { return errors.New("no disk") })))
	view.Dispatch(Event{Type: Change, ID: "title", Value: "Lin"})
	view.Dispatch(Event{Type: Click, ID: "save"})
	end := awaitActionEnd(t, r, "save")
	view.Flush()

	events := held(r, viewtrace.KindEvent)
	if len(events) != 2 || events[0].Node != "title" || events[0].Value.Data != "Lin" || events[1].Node != "save" {
		t.Fatalf("%+v", events)
	}
	changes := held(r, viewtrace.KindProperty)
	if len(changes) != 1 || changes[0].Name != "title.value" || changes[0].Cause != events[0].Seq || changes[0].Attribution != viewtrace.Certain ||
		changes[0].Before.Data != "Ada" || changes[0].After.Data != "Lin" {
		t.Fatalf("%+v", changes)
	}
	controls := held(r, viewtrace.KindControl)
	if len(controls) != 2 || controls[0].Cause != changes[0].Seq || controls[0].Name != "title.value" {
		t.Fatalf("%+v", controls)
	}
	targets := []string{controls[0].Node + "." + controls[0].Target, controls[1].Node + "." + controls[1].Target}
	slices.Sort(targets)
	if !slices.Equal(targets, []string{"copy.text", "title.value"}) {
		t.Fatalf("%v", targets)
	}
	var start viewtrace.Record
	for _, record := range held(r, viewtrace.KindAction) {
		if record.Phase == viewtrace.PhaseStart {
			start = record
		}
	}
	if start.Cause != events[1].Seq || start.Name != "save" || start.In.Data != "Lin" || start.Arg != "title.value" {
		t.Fatalf("start %+v", start)
	}
	if end.Cause != start.Seq || end.Error != "no disk" || end.Out.Data != "no disk" {
		t.Fatalf("end %+v", end)
	}
}

func TestASuccessHasNoOut(t *testing.T) {
	r := recordingRun(t)
	view := mountTree(t, idButton("save", "Save").Do(func() error { return nil }))
	view.Dispatch(Event{Type: Click, ID: "save"})
	if end := awaitActionEnd(t, r, "save"); end.Out != nil || end.Error != "" {
		t.Fatalf("%+v", end)
	}
	if start := held(r, viewtrace.KindAction)[0]; start.In != nil {
		t.Fatalf("a plain action recorded an argument: %+v", start)
	}
}

func TestASecretArgumentStaysSecret(t *testing.T) {
	r := recordingRun(t)
	token := NewProperty("hunter2").Named("token")
	token.MarkSecret()
	view := mountTree(t, idButton("save", "Save").DoWith(With(token, func(value string) error { return errors.New("bad token " + value) })))
	view.Dispatch(Event{Type: Click, ID: "save"})
	end := awaitActionEnd(t, r, "save")
	start := held(r, viewtrace.KindAction)[0]
	if start.In != nil || !start.Redacted || end.Out != nil || !end.Redacted || end.Error != redactedText {
		t.Fatalf("start %+v, end %+v", start, end)
	}
}

func TestAPanicWithASecretArgumentStaysSecret(t *testing.T) {
	r := recordingRun(t)
	view := mountTree(t)
	view.OnActionError = func(*ActionError) bool { return true }
	token := NewProperty("hunter2")
	token.MarkSecret()
	view.Enqueue(Action{Name: "bad", With: With(token, func(value string) error { panic("bad " + value) })})
	if end := awaitActionEnd(t, r, "bad"); end.Panic != redactedText || !end.Redacted {
		t.Fatalf("%+v", end)
	}
}

func TestMarkSecretLaterScrubsArguments(t *testing.T) {
	r := recordingRun(t)
	token := NewProperty("hunter2").Named("token")
	view := mountTree(t, idButton("save", "Save").DoWith(With(token, func(string) error { return nil })))
	view.Dispatch(Event{Type: Click, ID: "save"})
	awaitActionEnd(t, r, "save")
	if start := held(r, viewtrace.KindAction)[0]; start.In == nil {
		t.Fatal("the fixture recorded nothing to scrub")
	}
	token.MarkSecret()
	if start := held(r, viewtrace.KindAction)[0]; start.In != nil || !start.Redacted {
		t.Fatalf("%+v", start)
	}
}

func TestAPasswordIsSecretOnceBound(t *testing.T) {
	r := recordingRun(t)
	password := NewProperty("")
	field := idInput("pass")
	field.Widget.Password = true
	view := mountTree(t, field.BindValue(password))
	view.Dispatch(Event{Type: Change, ID: "pass", Value: "hunter2"})
	if !password.Secret() {
		t.Fatal("binding a password input did not make its property secret")
	}
	events, changes := held(r, viewtrace.KindEvent), held(r, viewtrace.KindProperty)
	if len(events) != 1 || !events[0].Redacted || events[0].Value != nil || len(changes) != 1 || !changes[0].Redacted || changes[0].After != nil {
		t.Fatalf("%+v %+v", events, changes)
	}
	if changes[0].Attribution != viewtrace.Certain || changes[0].Cause != events[0].Seq {
		t.Fatalf("%+v", changes[0])
	}
}

func TestAMappedRefKeepsItsCauseAndName(t *testing.T) {
	type mode string
	r := recordingRun(t)
	property := NewProperty(mode("a")).Named("mode")
	view := mountTree(t, idInput("mode").BindValue(Mapped[mode, string](property, func(m mode) string { return string(m) }, func(s string) mode { return mode(s) })))
	view.Dispatch(Event{Type: Change, ID: "mode", Value: "b"})
	view.Flush()
	changes := held(r, viewtrace.KindProperty)
	if len(changes) != 1 || changes[0].Name != "mode" || changes[0].Attribution != viewtrace.Certain {
		t.Fatalf("%+v", changes)
	}
	if controls := held(r, viewtrace.KindControl); len(controls) != 1 || controls[0].Name != "mode" {
		t.Fatalf("%+v", controls)
	}
}

func TestStagingATreeRecordsNothing(t *testing.T) {
	r := recordingRun(t)
	view := mountTree(t, idFlexColumn("box", idInput("title")))
	if err := view.Replace("box", &Widget{ID: "box", Kind: FlexKind}); err != nil {
		t.Fatal(err)
	}
	if events := held(r, viewtrace.KindEvent); len(events) != 0 {
		t.Fatalf("%+v", events)
	}
}

func TestAFocusedFieldIsRecordedAsWaiting(t *testing.T) {
	r := recordingRun(t)
	title := NewProperty("a")
	view := mountTree(t, idInput("title").BindValue(title))
	if err := view.Focus("title"); err != nil {
		t.Fatal(err)
	}
	title.Set("b")
	view.Flush()
	if controls := held(r, viewtrace.KindControl); len(controls) != 1 || controls[0].Phase != viewtrace.PhaseDeferred {
		t.Fatalf("%+v", controls)
	}
}

func TestEveryChangeReachesTheRecordWhenRecording(t *testing.T) {
	r := recordingRun(t)
	title := NewProperty("a")
	view := mountTree(t, idInput("title").BindValue(title))
	title.Set("b")
	title.Set("c")
	view.Flush()
	if controls := held(r, viewtrace.KindControl); len(controls) != 2 {
		t.Fatalf("a refresh swallowed a recorded change: %+v", controls)
	}
}

// WAILS_FLUIDUI_TRACE reaches a file with no view file anywhere in the run.
func TestAGoBuiltUIReachesTheFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "trace.jsonl")
	t.Setenv(viewtrace.FileEnv, file)
	session := viewtrace.FromEnv()
	t.Cleanup(session.Close) // the file goes before its folder does
	t.Cleanup(viewtrace.Use(session))
	title := NewProperty("a")
	view := mountTree(t, idInput("title").BindValue(title))
	view.Dispatch(Event{Type: Change, ID: "title", Value: "from the user"})
	deadline := time.Now().Add(patience)
	for time.Now().Before(deadline) {
		if data, err := os.ReadFile(file); err == nil && strings.Contains(string(data), `"kind":"event"`) && strings.Contains(string(data), `"kind":"property"`) {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("nothing reached the file")
}

func TestOffCostsNothing(t *testing.T) {
	t.Cleanup(viewtrace.Use(nil))
	view := mountTree(t, idInput("plain"))
	event := Event{Type: Change, ID: "plain", Value: "text"}
	if got := testing.AllocsPerRun(1000, func() { view.Dispatch(event) }); got != 0 {
		t.Fatalf("delivering an event costs %v allocations", got)
	}
	action := func() error { return nil }
	item := queuedAction{Action: Action{Name: "x"}}
	if got := testing.AllocsPerRun(1000, func() { _ = runRecorded(item, action) }); got != 0 {
		t.Fatalf("running an action costs %v allocations", got)
	}
	var trace uiTrace
	if got := testing.AllocsPerRun(1000, func() { trace.applied("name", "node", "value", 1, false) }); got != 0 {
		t.Fatalf("recording a control costs %v allocations", got)
	}
}

func TestAFailureInTheRecorderStaysThere(t *testing.T) {
	session := viewtrace.NewSession(8)
	t.Cleanup(viewtrace.Use(session))
	view := mountTree(t, idInput("title"))
	view.NameEvents("source", func(Event) (EventName, bool) { panic("a bad namer") })
	view.Dispatch(Event{Type: Change, ID: "title", Value: "x"})
	if got := session.Recorder.Since(0, 0).Failed; got != 1 {
		t.Fatalf("failed = %d", got)
	}
}

func TestAFailedKeepIsInTheRecordingWithItsCause(t *testing.T) {
	recorder := recordingRun(t)
	title := NewProperty("a").Named("title")
	failure := errors.New("disk full")
	Keep[string](title, func(string) error { return failure })
	view := mountTree(t, idInput("field").BindValue(title))
	reported := make(chan *ActionError, 1)
	view.OnActionError = func(err *ActionError) bool {
		reported <- err
		return true
	}
	view.Dispatch(Event{ID: "field", Type: Change, Value: "b"})
	for start := time.Now(); len(reported) == 0; time.Sleep(time.Millisecond) {
		view.Flush()
		if time.Since(start) > 5*time.Second {
			t.Fatal("the failure was not reported")
		}
	}
	var ended *viewtrace.Record
	for _, record := range held(recorder, viewtrace.KindAction) {
		if record.Name == "keep" && record.Phase == viewtrace.PhaseEnd {
			ended = &record
		}
	}
	if ended == nil || !strings.Contains(ended.Error, "disk full") {
		t.Fatalf("no failed keep in %+v", held(recorder, viewtrace.KindAction))
	}
	byID := map[uint64]viewtrace.Record{}
	for _, record := range recorder.Since(0, 0).Records {
		byID[record.Seq] = record
	}
	start := byID[ended.Cause]
	if start.Phase != viewtrace.PhaseStart || start.Arg != "title" {
		t.Fatalf("the end does not lead to its start: %+v", start)
	}
	change := byID[start.Cause]
	if change.Kind != viewtrace.KindProperty || change.Name != "title" {
		t.Fatalf("the save does not lead to the change: %+v", change)
	}
	if event := byID[change.Cause]; event.Kind != viewtrace.KindEvent || event.Node != "field" {
		t.Fatalf("the change does not lead to the control: %+v", event)
	}
}

type tracedComputer struct {
	Name         string
	PreventSleep bool
	Prefs        struct{ Volume float64 }
}

func (c tracedComputer) String() string { return c.Name }

func TestAFieldIsRecordedUnderItsOwnNameAndLeavesTheWholeAlone(t *testing.T) {
	r := recordingRun(t)
	whole := NewProperty(tracedComputer{Name: "studio-mac"})
	sleep := FieldOf(whole, func(c *tracedComputer) *bool { return &c.PreventSleep })
	volume := FieldOf(whole, func(c *tracedComputer) *float64 { return &c.Prefs.Volume })
	view := mountTree(t, idNewSwitch("prevent-sleep-switch", SwitchProps{}).BindChecked(sleep), idNewSlider("volume", SliderProps{}).BindNumber(volume))
	if got := whole.labelled(); got != "tracedComputer" {
		t.Fatalf("the whole is named %q, not after a control", got)
	}
	if got := recordingOf(sleep).labelled(); got != "tracedComputer.PreventSleep" {
		t.Fatalf("the field is %q", got)
	}
	if got := recordingOf(volume).labelled(); got != "tracedComputer.Prefs.Volume" {
		t.Fatalf("the nested field is %q", got)
	}
	nested := FieldOf(volume, func(f *float64) *float64 { return f })
	if got := recordingOf(nested).labelled(); !strings.HasPrefix(got, "tracedComputer.Prefs.Volume.") {
		t.Fatalf("a field of a field is %q", got)
	}
	sleep.Set(true)
	view.Flush()
	changes := held(r, viewtrace.KindProperty)
	if len(changes) != 1 || changes[0].Name != "tracedComputer" || changes[0].Before.Type != "json" || changes[0].After.Type != "json" ||
		strings.Contains(jsonText(changes[0].Before.Data), "true") || !strings.Contains(jsonText(changes[0].After.Data), `"PreventSleep":true`) {
		if len(changes) == 1 && changes[0].Before != nil && changes[0].After != nil {
			t.Fatalf("%s changed from %s to %s", changes[0].Name, jsonText(changes[0].Before.Data), jsonText(changes[0].After.Data))
		}
		t.Fatalf("%+v", changes)
	}
}

func TestANamedWholeKeepsItsNameForItsFields(t *testing.T) {
	recordingRun(t)
	whole := NewProperty(tracedComputer{}).Named("computers")
	sleep := FieldOf(whole, func(c *tracedComputer) *bool { return &c.PreventSleep })
	mountTree(t, idNewSwitch("s", SwitchProps{}).BindChecked(sleep))
	if whole.labelled() != "computers" || recordingOf(sleep).labelled() != "computers.PreventSleep" {
		t.Fatalf("whole %q, field %q", whole.labelled(), recordingOf(sleep).labelled())
	}
}

// jsonText is a json value's text. fmt prints a json.RawMessage as numbers or as
// text depending on the Go release, so it is not to be relied on.
func jsonText(data any) string {
	if raw, ok := data.(json.RawMessage); ok {
		return string(raw)
	}
	return fmt.Sprint(data)
}
