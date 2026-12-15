package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	liveTimelineSecret = "correct horse battery"
	// liveTimelineGo gives the project a slow action and a failing one, which is what
	// the panel is for, and a password that must never reach it.
	liveTimelineGo = `package views

import (
	"errors"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Slow takes long enough to draw as a bar.
func (p *Preferences) Slow() error {
	p.Status.Set("Working")
	time.Sleep(180 * time.Millisecond)
	p.Status.Set("Done")
	return nil
}

// Fail does nothing but fail.
func (p *Preferences) Fail() error { return errors.New("the disk is full") }

var _ = fluidui.Action{}
`
	liveTimelineNodes = `{ "id": "slow", "type": "button", "props": { "label": "Slow" }, "events": { "click": "preferences.slow" } },
          { "id": "fail", "type": "button", "props": { "label": "Fail" }, "events": { "click": "preferences.fail" } },
          { "id": "pin", "type": "input", "props": { "label": "Pin", "inputType": "password" }, "bindings": { "value": { "source": "preferences.pin", "mode": "twoWay" } } },
          {
            "id": "save",`
)

// newTimelineProject adds those to a new project.
func newTimelineProject(t *testing.T, wails3 string) string {
	t.Helper()
	root := newLiveProject(t, wails3)
	writeFile(t, filepath.Join(root, "views", "extra.go"), []byte(liveTimelineGo))
	source := filepath.Join(root, "views", "preferences.go")
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, source, []byte(strings.Replace(string(data), "	Status  fluidui.Property[string]\n", "	Status  fluidui.Property[string]\n	Pin     fluidui.Property[string]\n", 1)))
	view := filepath.Join(root, "views", "preferences.view.json")
	data, err = os.ReadFile(view)
	if err != nil {
		t.Fatal(err)
	}
	marker := "{\n            \"id\": \"save\","
	if !strings.Contains(string(data), marker) {
		t.Fatal("the template's Save button moved")
	}
	text := strings.Replace(string(data), marker, liveTimelineNodes, 1)
	if family := os.Getenv("FLUIDUI_CONSTRUCTOR_FAMILY"); family != "" {
		text = strings.Replace(text, `"family": "borealis"`, fmt.Sprintf(`"family": %q`, family), 1)
	}
	writeFile(t, view, []byte(text))
	return root
}

// control finds an application's control by what it shows.
func (l *liveApplication) control(t *testing.T, id string) fluidui.WidgetInfo {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		var state struct {
			Widgets []fluidui.WidgetInfo `json:"widgets"`
		}
		if result := l.call("inspect", nil); result != nil {
			raw, _ := json.Marshal(result.StructuredContent)
			_ = json.Unmarshal(raw, &state)
			for _, w := range state.Widgets {
				if strings.HasSuffix(w.ID, id) && w.Bounds.W > 0 {
					return w
				}
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("the application has no %q", id)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (l *liveApplication) click(t *testing.T, id string) {
	t.Helper()
	w := l.control(t, id)
	l.call("input", map[string]any{"events": []automation.InputEvent{{Type: "click", X: w.Bounds.X + w.Bounds.W/2, Y: w.Bounds.Y + w.Bounds.H/2}}})
}

func (l *liveApplication) typeInto(t *testing.T, id, text string) {
	t.Helper()
	l.click(t, id)
	l.call("input", map[string]any{"events": []automation.InputEvent{{Type: "key", Key: "a", Control: true}, {Type: "text", Text: text}}})
}

// trace reads the whole recording through view_trace, as an agent does.
func (l *liveApplication) trace(t *testing.T) []viewtrace.Record {
	t.Helper()
	var records []viewtrace.Record
	since := uint64(0)
	for {
		result := l.call("view_trace", map[string]any{"since": since})
		if result == nil || result.IsError {
			t.Fatalf("view_trace: %+v", result)
		}
		raw, err := json.Marshal(result.StructuredContent)
		if err != nil {
			t.Fatal(err)
		}
		var page viewtrace.Page
		if err := json.Unmarshal(raw, &page); err != nil {
			t.Fatal(err)
		}
		records = append(records, page.Records...)
		if page.Next >= page.Latest {
			return records
		}
		since = page.Next
	}
}

func timelineText(state []fluidui.WidgetInfo) string {
	return findConstructorWidget(state, "editor:timeline-lanes").Text
}

func detailText(state []fluidui.WidgetInfo) string {
	return findConstructorWidget(state, "editor:timeline-detail").Text
}

func (a *constructorLive) key(key string) {
	a.t.Helper()
	a.input(automation.InputEvent{Type: "key", Key: key})
}

// selectRecord steps from the end of the timeline to a record the detail recognises.
func (a *constructorLive) selectRecord(text string) []fluidui.WidgetInfo {
	a.t.Helper()
	a.click(a.widget(a.inspect(), "editor:timeline-lanes"))
	a.key("end")
	for range 200 {
		state := a.inspect()
		if strings.HasPrefix(detailText(state), text) {
			return state
		}
		a.key("left")
		time.Sleep(30 * time.Millisecond)
	}
	a.t.Fatalf("no record shows %q", text)
	return nil
}

// TestLiveTimeline presses Run on a real project and works the application as a
// person would, then reads the panel: the records, what they sent and returned, their
// causes, the state at a moment, a saved trace opened again, and view_trace agreeing
// with all of it. Set FLUIDUI_CONSTRUCTOR_LIVE and FLUIDUI_CONSTRUCTOR_WAILS3.
func TestLiveTimeline(t *testing.T) {
	wails3 := liveWails3(t)
	useSmallScreen(t)
	root := newTimelineProject(t, wails3)
	view := filepath.Join(root, "views", "preferences.view.json")
	app := launchProject(t, view, "--wails3="+wails3, "--width=1440", "--height=900")
	app.settled()

	running := app.run()
	if console := app.console(app.inspect()); !strings.Contains(console, traceNote) {
		t.Fatalf("the Console does not say recording is on:\n%s", console)
	}
	running.typeInto(t, "name", "Grace Hopper")
	running.typeInto(t, "pin", liveTimelineSecret)
	running.click(t, "save")
	running.click(t, "slow")
	time.Sleep(300 * time.Millisecond)
	running.click(t, "fail")

	app.showStage("test")
	app.click(app.tab(app.inspect(), "timeline"))
	state := app.waitLonger(10*time.Second, func(s []fluidui.WidgetInfo) bool {
		return strings.Contains(timelineText(s), "live") && !strings.HasPrefix(timelineText(s), "0 ")
	})
	t.Logf("timeline: %s", timelineText(state))
	app.settled()
	app.screenshot("timeline-records.png")

	// What a failed action sent, returned and took, and where it lives.
	state = app.selectRecord("action preferences.fail")
	for deadline := time.Now().Add(20 * time.Second); !strings.Contains(detailText(state), "Source"); time.Sleep(100 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("the action was never found:\n%s", detailText(state))
		}
		state = app.inspect()
	}
	detail := detailText(state)
	for _, want := range []string{"the disk is full", "views/extra.go:", "Took", "Cause    #"} {
		if !strings.Contains(detail, want) {
			t.Fatalf("the record does not show %q:\n%s", want, detail)
		}
	}
	app.screenshot("timeline-failed-action.png")

	// A long action shows how long it took.
	state = app.selectRecord("action preferences.slow")
	if detail := detailText(state); !strings.Contains(detail, "Took") || !strings.Contains(detail, "ms") {
		t.Fatalf("no duration:\n%s", detail)
	}
	app.screenshot("timeline-slow-action.png")

	// The ruler scrubs to the last record at or before a point: its start is the run's.
	lanes := app.widget(state, "editor:timeline-lanes")
	app.input(automation.InputEvent{Type: "click", X: lanes.Bounds.X + 78, Y: lanes.Bounds.Y + 8})
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return strings.HasPrefix(detailText(s), "session run 1") })

	// The wheel zooms, and the record stays reachable by key.
	app.input(automation.InputEvent{Type: "scroll", X: lanes.Bounds.X + lanes.Bounds.W*.8, Y: lanes.Bounds.Y + 60, DeltaY: -600})
	app.settled()
	app.screenshot("timeline-zoomed.png")
	app.click(app.widget(app.inspect(), "editor:timeline-fit"))

	// Clicking a node in the graph selects that record. Selecting a failed action
	// leaves event and action side by side about the middle of the graph.
	state = app.selectRecord("action preferences.fail")
	app.settled()
	graph := app.widget(state, "editor:timeline-graph")
	app.click(fluidui.WidgetInfo{Bounds: fluidui.Rect{X: graph.Bounds.X + graph.Bounds.W/2 - 120, Y: graph.Bounds.Y + graph.Bounds.H/2, W: 1, H: 1}})
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return strings.HasPrefix(detailText(s), "event fail click") })

	// The action opens at its method.
	state = app.selectRecord("action preferences.slow")
	app.click(app.widget(state, "editor:timeline-open-code"))
	app.waitLonger(10*time.Second, func(s []fluidui.WidgetInfo) bool {
		return strings.Contains(findConstructorWidget(s, "code:source").Text, "func (p *Preferences) Slow() error")
	})

	// The Pin's text never reached the panel, which reads the file.
	for _, w := range app.inspect() {
		if strings.Contains(w.Text, liveTimelineSecret) && strings.HasPrefix(w.ID, "editor:timeline") {
			t.Fatalf("%s shows the secret: %q", w.ID, w.Text)
		}
	}

	// The event that ran the action selects its control on the canvas.
	app.showStage("test")
	state = app.selectRecord("event save click")
	app.click(app.widget(state, "editor:timeline-show-control"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return strings.HasSuffix(findConstructorWidget(s, "inspector:type").Text, " · save")
	})

	// What an action changed, at that moment: the status as Slow left it.
	app.showStage("test")
	state = app.selectRecord("action preferences.slow")
	app.click(app.widget(state, "editor:timeline-tab-state"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return strings.Contains(detailText(s), "preferences.status") })
	app.screenshot("timeline-state.png")
	app.click(app.widget(app.inspect(), "editor:timeline-tab-record"))

	// Dark, while there is something to see.
	app.click(app.widget(app.inspect(), "editor:theme"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:theme").Text == "Light" })
	app.settled()
	time.Sleep(800 * time.Millisecond) // The look eases across, and settled watches positions.
	app.screenshot("timeline-dark.png")
	app.click(app.widget(app.inspect(), "editor:theme"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:theme").Text == "Dark" })

	// An agent gets the same records. Saving reads them from the panel.
	saved := filepath.Join(t.TempDir(), "sent-by-a-tester.jsonl")
	app.saveTrace(saved)
	file, err := os.Open(saved)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var panel []viewtrace.Record
	if _, err := viewtrace.Decode(file, func(record viewtrace.Record) { panel = append(panel, record) }); err != nil {
		t.Fatal(err)
	}
	agent := running.trace(t)
	if len(agent) < len(panel) {
		t.Fatalf("view_trace has %d records, and the panel %d", len(agent), len(panel))
	}
	for i := range panel {
		if !reflect.DeepEqual(comparable(panel[i]), comparable(agent[i])) {
			t.Fatalf("record %d differs:\npanel %+v\nagent %+v", i, panel[i], agent[i])
		}
	}
	data, err := os.ReadFile(saved)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), liveTimelineSecret) {
		t.Fatal("the saved trace holds the secret")
	}
	t.Logf("view_trace and the panel agree on %d records, and view_trace holds %d", len(panel), len(agent))

	// A rebuild starts a new process, appending to the same file with its numbers
	// starting again. It shows as a second run, after the first.
	writeFile(t, filepath.Join(root, "views", "extra.go"), []byte(liveTimelineGo+"\nvar rebuilt = true\n"))
	state = app.waitLonger(buildLimit, func(s []fluidui.WidgetInfo) bool { return strings.Contains(timelineText(s), "2 runs") })
	t.Logf("after a rebuild: %s", timelineText(state))
	app.settled()
	app.screenshot("timeline-second-run.png")
	running = app.automation()
	running.click(t, "save")
	app.waitLonger(10*time.Second, func(s []fluidui.WidgetInfo) bool { return timelineText(s) != timelineText(state) })

	app.click(app.widget(app.inspect(), "editor:stop-app"))
	app.waitRunnable()
	running.waitGone(t)

	// Clear, then the saved trace opens with nothing running.
	app.click(app.widget(app.inspect(), "editor:timeline-clear"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return strings.HasPrefix(timelineText(s), "0 records") })
	app.click(app.widget(app.inspect(), "editor:timeline-open"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:trace-dialog").Open })
	app.typeInto(app.widget(state, "editor:trace-path"), saved)
	app.click(app.widget(app.inspect(), "editor:trace-confirm"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return strings.Contains(timelineText(s), filepath.Base(saved))
	})
	if want := fmt.Sprintf("%d records", len(panel)); !strings.HasPrefix(timelineText(state), want) {
		t.Fatalf("reopened %q, want %s", timelineText(state), want)
	}
	state = app.selectRecord("action preferences.fail")
	app.settled()
	app.screenshot("timeline-saved.png")
	if !strings.Contains(detailText(state), "the disk is full") {
		t.Fatalf("the saved trace lost the error:\n%s", detailText(state))
	}
}

// comparable leaves out how JSON carries a list, which is the same either way.
func comparable(record viewtrace.Record) string {
	raw, _ := json.Marshal(record)
	return string(raw)
}

func (a *constructorLive) saveTrace(path string) {
	a.t.Helper()
	a.click(a.widget(a.inspect(), "editor:timeline-save"))
	state := a.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:trace-dialog").Open })
	a.typeInto(a.widget(state, "editor:trace-path"), path)
	a.click(a.widget(a.inspect(), "editor:trace-confirm"))
	deadline := time.Now().Add(5 * time.Second)
	for {
		if info, err := os.Stat(path); err == nil && info.Size() > 0 {
			return
		}
		if time.Now().After(deadline) {
			a.t.Fatal("the trace was not saved")
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// fullRecording writes what a busy run leaves: a whole buffer, restarted once.
func fullRecording(t *testing.T, path string) int {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	total := 0
	for _, records := range []int{3000, viewtrace.SessionCapacity - 3000 - 1} {
		recorder := viewtrace.New(records + 1)
		for added := 1; added < records; added += 9 {
			event := recorder.Add(viewtrace.Record{Kind: viewtrace.KindEvent, Node: "title", Event: "click", View: "billing.view.json", Value: recorder.Capture(true)})
			recorder.Delivering(event)
			start := recorder.Add(viewtrace.Record{Kind: viewtrace.KindAction, Phase: viewtrace.PhaseStart, Name: "billing.refresh", Cause: event, View: "billing.view.json"})
			recorder.Delivering(0)
			for n := range 3 {
				property := recorder.Add(viewtrace.Record{Kind: viewtrace.KindProperty, Name: fmt.Sprintf("billing.row%d", n), Before: recorder.Capture("before"), After: recorder.Capture("after")})
				recorder.Add(viewtrace.Record{Kind: viewtrace.KindControl, Name: fmt.Sprintf("billing.row%d", n), Node: "title", Target: "text", Cause: property, Phase: viewtrace.PhaseApplied})
			}
			time.Sleep(50 * time.Microsecond)
			recorder.Add(viewtrace.Record{Kind: viewtrace.KindAction, Phase: viewtrace.PhaseEnd, Name: "billing.refresh", Cause: start, Duration: 50_000})
		}
		page := recorder.Since(0, viewtrace.MaxPage)
		for {
			if err := viewtrace.WriteRecords(file, page.Records); err != nil {
				t.Fatal(err)
			}
			total += len(page.Records)
			if page.Next >= page.Latest {
				break
			}
			page = recorder.Since(page.Next, viewtrace.MaxPage)
		}
	}
	return total
}

// TestLiveTimelineFullBuffer opens a whole buffer in a small window, with every
// partial frame checked against a whole one, and works the lanes.
func TestLiveTimelineFullBuffer(t *testing.T) {
	t.Setenv("FLUIDUI_VERIFY_PARTIAL", "1")
	directory := t.TempDir()
	project := filepath.Join(directory, "billing.view.json")
	writeFile(t, project, []byte(fmt.Sprintf(liveCloseView, "Billing")))
	trace := filepath.Join(directory, "full.jsonl")
	total := fullRecording(t, trace)

	app := launchProject(t, project, "--width=1200", "--height=720")
	liveCaptureW, liveCaptureH = 1060, 660
	t.Cleanup(func() { liveCaptureW, liveCaptureH = smallestWidth, smallestHeight })
	app.settled()
	app.showStage("test")
	app.click(app.tab(app.inspect(), "timeline"))
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:timeline-open").ID != "" })
	app.settled()
	app.screenshot("timeline-empty.png")
	app.click(app.widget(app.inspect(), "editor:timeline-open"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:trace-dialog").Open })
	app.typeInto(app.widget(state, "editor:trace-path"), trace)
	app.click(app.widget(app.inspect(), "editor:trace-confirm"))
	opened := time.Now()
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return strings.Contains(timelineText(s), "full.jsonl") })
	t.Logf("opened %d records in %v: %s", total, time.Since(opened).Round(time.Millisecond), timelineText(state))
	if !strings.HasPrefix(timelineText(state), fmt.Sprintf("%d records", min(total, viewtrace.SessionCapacity))) || !strings.Contains(timelineText(state), "2 runs") {
		t.Fatalf("timeline %q, want %d records in 2 runs", timelineText(state), total)
	}
	app.settled()
	app.screenshot("timeline-full.png")

	// Each of these is an input through the window and an inspection of the result, so
	// the time per step bounds what the panel took, and includes the round trip.
	lanes := app.widget(app.inspect(), "editor:timeline-lanes")
	center := lanes.Bounds.X + lanes.Bounds.W/2
	began := time.Now()
	const steps = 40
	for i := range steps {
		delta := -60.
		if i%2 == 1 {
			delta = 60
		}
		app.input(automation.InputEvent{Type: "scroll", X: center, Y: lanes.Bounds.Y + 50, DeltaY: delta})
	}
	t.Logf("zoom: %v a step over %d steps", (time.Since(began) / steps).Round(100*time.Microsecond), steps)
	began = time.Now()
	for i := range steps {
		app.input(automation.InputEvent{Type: "click", X: lanes.Bounds.X + 90 + float64(i)*(lanes.Bounds.W-100)/steps, Y: lanes.Bounds.Y + 8})
	}
	t.Logf("scrub: %v a step over %d steps", (time.Since(began) / steps).Round(100*time.Microsecond), steps)
	app.settled()
	app.screenshot("timeline-full-scrubbed.png")

	began = time.Now()
	app.typeInto(app.widget(app.inspect(), "editor:timeline-filter"), "row1")
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return strings.Contains(timelineText(s), " of ") })
	t.Logf("filter: %v, %s", time.Since(began).Round(time.Millisecond), timelineText(state))

	app.click(app.widget(app.inspect(), "editor:theme"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:theme").Text == "Light" })
	time.Sleep(800 * time.Millisecond)
	app.screenshot("timeline-full-dark.png")

	data, err := os.ReadFile(filepath.Join(app.directory, "constructor.log"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "differs from a full draw") {
		t.Fatalf("a partial frame differs from a whole one:\n%s", data)
	}
}
