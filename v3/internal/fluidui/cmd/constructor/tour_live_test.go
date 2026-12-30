package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// tourWalk is someone taking the tour: it reads the card with tour_state, and does every
// step with the pointer and the keyboard. Nothing is skipped, and no step is passed with
// Next where the card asks for something to be done.
type tourWalk struct {
	*liveStart
	t       *testing.T
	look    string
	running *liveApplication
	node    string // the button the tour is about, as the canvas knows it
	label   string // what the first tutorial's button says
	app     string // the address of the last app the walk pressed in
	did     []string
}

func (w *tourWalk) card() constructor.TourStatus {
	w.t.Helper()
	var status constructor.TourStatus
	raw, err := json.Marshal(w.call("tour_state", nil).StructuredContent)
	if err == nil {
		err = json.Unmarshal(raw, &status)
	}
	if err != nil {
		w.t.Fatal(err)
	}
	return status
}

func (w *tourWalk) note(format string, args ...any) {
	w.t.Helper()
	w.t.Logf(format, args...)
}

// press clicks one of the card's own buttons, as a person does.
func (w *tourWalk) press(id, text string) {
	w.t.Helper()
	button := w.widget(w.inspect(), id)
	if button.Hidden || button.Text != text {
		w.t.Fatalf("the card's %s says %q, hidden %v, and not %q", id, button.Text, button.Hidden, text)
	}
	w.click(button)
}

func (w *tourWalk) clickAt(b fluidui.Rect) {
	w.t.Helper()
	w.input(automation.InputEvent{Type: "click", X: b.X + b.W/2, Y: b.Y + b.H/2})
}

func target(status constructor.TourStatus, id string) (fluidui.Rect, bool) {
	for _, t := range status.Targets {
		if t.ID == id {
			return t.Bounds, true
		}
	}
	return fluidui.Rect{}, false
}

// first is what the card points at first, which is what to do next.
func first(status constructor.TourStatus) string {
	if len(status.Targets) == 0 {
		return ""
	}
	return status.Targets[0].ID
}

// during does a step. act is asked what to do for what the card shows, until the tour has
// moved on, and reports whether it did anything.
func (w *tourWalk) during(step string, limit time.Duration, act func(constructor.TourStatus) bool) {
	w.t.Helper()
	deadline := time.Now().Add(limit)
	shown := ""
	for {
		status := w.card()
		if !status.Active {
			w.t.Fatalf("the tour ended in %s: the card said %q %q\nConsole: %s", step, status.Text, status.Note, w.console(w.inspect()))
		}
		if status.Step != step {
			w.did = append(w.did, step)
			w.note("%s: done, and on to %s", step, status.Step)
			return
		}
		if key := status.Text + "|" + status.Note; key != shown {
			shown = key
			w.note("%s: %q %q, pointing at %q", step, status.Text, status.Note, first(status))
		}
		if time.Now().After(deadline) {
			w.screenshot(w.look + "-tour-stuck-" + step + ".png")
			w.t.Fatalf("%s did not finish: the card says %q %q, pointing at %+v\nConsole: %s", step, status.Text, status.Note, status.Targets, w.console(w.inspect()))
		}
		if act(status) {
			time.Sleep(350 * time.Millisecond)
		} else {
			time.Sleep(150 * time.Millisecond)
		}
	}
}

// common does what several steps begin with: selecting the button, opening a tab, and
// going to the stage a step is in.
func (w *tourWalk) common(status constructor.TourStatus) bool {
	w.t.Helper()
	id := first(status)
	switch {
	case id == w.node && w.node != "", strings.HasPrefix(id, "inspector:tab:"), id == "editor:wiring-toggle":
		w.clickAt(status.Targets[0].Bounds)
		return true
	case strings.HasPrefix(id, "editor:stage:"):
		w.press("tour:primary", "Take me there")
		return true
	}
	return false
}

// pressInApp presses a button of the running application, in its own window.
func (w *tourWalk) pressInApp(id string) {
	w.t.Helper()
	if w.running == nil {
		// The Console has the app's address a moment after the build has ended. An app
		// an earlier tutorial ran may have left its own there, so this waits for a new one.
		newest := func(s []fluidui.WidgetInfo) string {
			found := automationAddress.FindAllStringSubmatch(w.console(s), -1)
			if len(found) == 0 {
				return ""
			}
			return found[len(found)-1][1]
		}
		w.constructorLive.waitLonger(30*time.Second, func(s []fluidui.WidgetInfo) bool {
			address := newest(s)
			return address != "" && address != w.app
		})
		w.running = w.automation()
		w.app = w.running.address
	}
	w.running.click(w.t, id)
}

// tutorialWalk is one of the six tutorials as the walk takes it: its steps, the control its
// project comes with, if any, and what it leaves in its project.
type tutorialWalk struct {
	id, title, node string
	steps           []string
	made            string
	check           func(t *testing.T, w *tourWalk, project string)
}

var tutorialWalks = []tutorialWalk{
	{id: "first-screen", title: "Your first screen", steps: []string{"button", "label", "size", "run"}, made: "You laid out a screen and ran it",
		check: func(t *testing.T, w *tourWalk, project string) {
			waitForText(t, filepath.Join(project, "views", "home.view.json"), `"label": "`+w.label+`"`, `"width": "240px"`)
		}},
	{id: "connect", title: "Connect to Go", node: "greet", steps: []string{"wire", "code", "run"}, made: "Your button runs Go that you wrote",
		check: func(t *testing.T, w *tourWalk, project string) {
			design := waitForText(t, filepath.Join(project, "views", "home.view.json"), `"click": "home.`)
			source, err := os.ReadFile(filepath.Join(project, "views", "home.go"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(source), `h.Message.Set("It works")`) {
				t.Errorf("home.go has no line from the tutorial:\n%s\n%s", source, design)
			}
		}},
	{id: "timeline", title: "See what your app did", node: "count", steps: []string{"run", "timeline"}, made: "You can see what your app did"},
	{id: "motion", title: "Bring it to life", node: "start", steps: []string{"enter", "play"}, made: "Your button comes into view with motion",
		check: func(t *testing.T, w *tourWalk, project string) {
			waitForText(t, filepath.Join(project, "views", "home.view.json"), `"enter"`)
		}},
	{id: "components", title: "Make a component", steps: []string{"component", "place"}, made: "Your component is in the Library",
		check: func(t *testing.T, w *tourWalk, project string) {
			components, _ := filepath.Glob(filepath.Join(project, "views", "components", "*.component.json"))
			if len(components) == 0 {
				t.Errorf("the project has no component")
			}
		}},
	{id: "ship", title: "Ship it", steps: []string{"name", "package"}, made: "Your app is packaged",
		check: func(t *testing.T, w *tourWalk, project string) {
			packages, _ := filepath.Glob(filepath.Join(project, "bin", "*"))
			var made []string
			for _, path := range packages {
				if info, err := os.Stat(path); err == nil && (strings.HasSuffix(path, ".dmg") || strings.HasSuffix(path, ".app") || strings.HasSuffix(path, ".exe") || strings.HasSuffix(path, ".AppImage") || strings.HasSuffix(path, ".deb")) && (info.IsDir() || info.Size() > 0) {
					made = append(made, filepath.Base(path))
				}
			}
			if len(made) == 0 {
				t.Errorf("Package left nothing to hand over in %s: %v", filepath.Join(project, "bin"), packages)
			}
			t.Logf("packaged: %v", made)
		}},
}

// stopPracticeApps ends any practice app a tutorial left running.
func stopPracticeApps() {
	for _, u := range tutorialWalks {
		stopProcess("tutorial-" + u.id)
	}
}

// walkTour takes every tutorial as a newcomer does: the Start screen's first button, each
// step done as its card asks, and Next on each finish until the last. The button the
// first tutorial makes says label.
func walkTour(t *testing.T, look, label string) {
	wails3 := liveWails3(t)
	liveLimit = 8 * buildLimit
	t.Cleanup(func() { liveLimit = 45 * time.Second })
	// A walk that fails with a practice app up would leave it running.
	t.Cleanup(stopPracticeApps)
	// Practice projects go in a folder in the home folder, so the walk has a home of its
	// own: a test must not leave tutorials in a real one. Go keeps its caches.
	home := t.TempDir()
	for _, name := range []string{"GOPATH", "GOMODCACHE", "GOCACHE"} {
		value, err := exec.Command("go", "env", name).Output()
		if err != nil {
			t.Fatal(err)
		}
		t.Setenv(name, strings.TrimSpace(string(value)))
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	w := &tourWalk{liveStart: launchStart(t, wails3, "--appearance="+look), t: t, look: look, label: label}

	// The offer is the Start screen's first button, made because nobody has been here:
	// the state folder is new.
	w.waitFor(func(s []fluidui.WidgetInfo) bool {
		button := findConstructorWidget(s, "editor:start-first-tutorial")
		return button.ID != "" && !button.Hidden
	})
	if status := w.card(); status.Active {
		t.Fatalf("the tour is running before it was accepted: %+v", status)
	}
	w.screenshot(look + "-tour-00-offer.png")
	w.press("editor:start-first-tutorial", "Start the first tutorial")
	// The press is taken at the next frame: wait for the tour, and press again if the
	// first was lost, rather than read a tour not yet begun as one that has ended.
	for started, retried := time.Now(), false; !w.card().Active; time.Sleep(100 * time.Millisecond) {
		switch {
		case time.Since(started) > 15*time.Second:
			t.Fatal("Start the first tutorial did not start the tour")
		case !retried && time.Since(started) > 3*time.Second:
			retried = true
			t.Log("the first press did not start the tour: pressing again")
			w.press("editor:start-first-tutorial", "Start the first tutorial")
		}
	}

	for i, u := range tutorialWalks {
		w.did, w.running = nil, nil
		w.node = ""
		if u.node != "" {
			w.node = "design:" + u.node
		}
		// Each tutorial's practice project is made with wails3 init, in the tutorials folder.
		w.during("project", buildLimit, func(constructor.TourStatus) bool { return false })
		project := w.card().Project
		if want := filepath.Join(home, "Constructor tutorials"); filepath.Dir(project) != want {
			t.Fatalf("%s: the practice project is %s, outside %s", u.id, project, want)
		}
		if filepath.Base(project) != "tutorial-"+u.id {
			t.Errorf("%s: the practice project is called %s", u.id, filepath.Base(project))
		}
		for n, step := range u.steps {
			w.settled()
			w.screenshot(fmt.Sprintf("%s-tour-%d-%s-%d-%s.png", look, i+1, u.id, n+1, step))
			w.step(step)
		}

		// The finish says what was done, and claims nothing that was skipped.
		status := w.card()
		if status.Step != "finish" || len(status.Skipped) != 0 || !strings.Contains(status.Text, u.made) {
			t.Fatalf("%s: the finish is %+v", u.id, status)
		}
		if want := append([]string{"project"}, u.steps...); strings.Join(w.did, " ") != strings.Join(want, " ") {
			t.Fatalf("%s: walked %v, and the tutorial is %v", u.id, w.did, want)
		}
		w.settled()
		w.screenshot(fmt.Sprintf("%s-tour-%d-%s-finish.png", look, i+1, u.id))
		stopPracticeApps()
		// Next, or Done on the last, saves the project, which is theirs to keep: then it
		// has what the tutorial made.
		if i+1 < len(tutorialWalks) {
			w.press("tour:primary", "Next: "+tutorialWalks[i+1].title)
			// Taken at the next frame: until then the card is still this one's finish.
			w.waitFor(func([]fluidui.WidgetInfo) bool { return w.card().Step != "finish" })
		} else {
			w.press("tour:primary", "Done")
			w.waitFor(func([]fluidui.WidgetInfo) bool { return !w.card().Active })
		}
		if u.check != nil {
			u.check(t, w, project)
		}
	}
	remembered, err := os.ReadFile(filepath.Join(w.state, "tour.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range tutorialWalks {
		if !strings.Contains(string(remembered), u.id) {
			t.Errorf("the tutorials remembered are %s, without %s", remembered, u.id)
		}
	}
	if strings.Contains(string(remembered), `"skipped"`) {
		t.Errorf("the tutorials remember a skipped step: %s", remembered)
	}
	w.call("close_window", nil)
}

// step does one step of a tutorial as its card asks, with the pointer and the keyboard.
func (w *tourWalk) step(step string) {
	t := w.t
	t.Helper()
	switch step {
	case "button":
		// Add a button: dragged from the Library onto the page.
		w.during("button", 20*time.Second, func(s constructor.TourStatus) bool {
			from, ok := target(s, "palette:button")
			if !ok || len(s.Targets) < 2 {
				return false
			}
			page := s.Targets[1].Bounds
			w.drag(from, page.X+page.W/2, page.Y+page.H*0.8)
			return true
		})
	case "label":
		// Say what it does: typed in Label.
		w.during("label", 20*time.Second, func(s constructor.TourStatus) bool {
			if id := first(s); strings.HasPrefix(id, "design:") {
				w.node = id
			}
			if field, ok := target(s, "property:label"); ok {
				w.typeInto(fluidui.WidgetInfo{Bounds: field}, w.label)
				return true
			}
			return w.common(s)
		})
		if w.node == "" {
			// The drop left it selected, so the card never had to point at it.
			for _, widget := range w.inspect() {
				if widget.Text == w.label && strings.HasPrefix(widget.ID, "design:") {
					w.node = widget.ID
				}
			}
		}
		if w.node == "" {
			t.Fatal("the canvas has no button with the label typed")
		}
	case "size":
		// Make it wider: a number typed in Width.
		w.during("size", 20*time.Second, func(s constructor.TourStatus) bool {
			if field, ok := target(s, "style:width"); ok {
				w.typeInto(fluidui.WidgetInfo{Bounds: field}, "240")
				w.key("enter")
				return true
			}
			return w.common(s)
		})
	case "run":
		// Run it, and press the button in the app.
		pressed, tried := false, time.Time{}
		w.during("run", 2*buildLimit, func(s constructor.TourStatus) bool {
			switch {
			case s.Waiting:
				return false
			case first(s) == "editor:run-app":
				if pressed {
					return false // the Console has not said so yet
				}
				pressed = true
				w.clickAt(s.Targets[0].Bounds)
				return true
			case strings.Contains(s.Text, "Your app is open") && time.Since(tried) > 3*time.Second:
				tried = time.Now()
				w.screenshot(w.look + "-tour-run-open.png")
				w.pressInApp(strings.TrimPrefix(w.node, "design:"))
				return true
			}
			return false
		})
		if w.node == "design:greet" {
			w.running.waitForText(t, "It works")
		}
	case "wire":
		// Connect it to Go: the pin's list, and OnClick dragged onto the empty canvas.
		w.during("wire", 40*time.Second, func(s constructor.TourStatus) bool {
			switch {
			case first(s) == "editor:quick":
				w.key("enter")
				return true
			case first(s) == w.node && len(s.Targets) > 1:
				pins := s.Targets[1].Bounds
				if pins.W <= 24 { // the pin beside the button: clicked, it offers the Go to call
					w.clickAt(pins)
					time.Sleep(700 * time.Millisecond)
					return true
				}
				w.screenshot(w.look + "-tour-wire-pins.png")
				// OnClick is the first row, and its pin is at the row's right end.
				x, y := pins.X+pins.W-12, pins.Y+3+19./2
				tx, ty := pins.X+pins.W+90, pins.Y+pins.H+50
				w.input(automation.InputEvent{Type: "move", X: x, Y: y}, automation.InputEvent{Type: "down", X: x, Y: y},
					automation.InputEvent{Type: "move", X: x + 14, Y: y + 6, DurationMS: 120}, automation.InputEvent{Type: "move", X: tx, Y: ty, DurationMS: 450},
					automation.InputEvent{Type: "up", X: tx, Y: ty})
				return true
			}
			return w.common(s)
		})
	case "code":
		// See the Go it wrote: the line typed where the caret is put, and saved.
		typed, saved := false, false
		w.during("code", 2*buildLimit, func(s constructor.TourStatus) bool {
			switch {
			case s.Waiting:
				return false
			case s.Problem:
				w.screenshot(w.look + "-tour-code-problem.png")
				t.Fatalf("the line did not compile: %s\n%s", s.Note, panelText(w.inspect()))
			case first(s) == "code:source" && !typed:
				typed = true
				w.input(automation.InputEvent{Type: "text", Text: `h.Message.Set("It works")`}, automation.InputEvent{Type: "key", Key: "enter"})
				return true
			case first(s) == "editor:save" && !saved:
				saved = true
				w.screenshot(w.look + "-tour-code-typed.png")
				w.clickAt(s.Targets[0].Bounds)
				return true
			}
			return w.common(s)
		})
	case "enter":
		// Bring it in with motion.
		w.during("enter", 20*time.Second, func(s constructor.TourStatus) bool {
			if field, ok := target(s, "inspector:motion:enter"); ok {
				w.clickAt(field)
				w.input(automation.InputEvent{Type: "key", Key: "end"}, automation.InputEvent{Type: "key", Key: "enter"})
				return true
			}
			return w.common(s)
		})
	case "play":
		played := false
		w.during("play", 20*time.Second, func(s constructor.TourStatus) bool {
			if button, ok := target(s, "inspector:motion:replay"); ok && !played {
				played = true
				w.clickAt(button)
				return true
			}
			if played {
				return false // watching it come in
			}
			return w.common(s)
		})
	case "component":
		// Make a component: the wizard's steps, and Save.
		last := ""
		w.during("component", 30*time.Second, func(s constructor.TourStatus) bool {
			id := first(s)
			switch id {
			case "palette:action:new-component", "wizard:next", "component:save":
				if key := id + s.Text; key == last {
					return false // pressed, and not yet answered
				} else {
					last = key
				}
				w.clickAt(s.Targets[0].Bounds)
				return true
			}
			return w.common(s)
		})
	case "place":
		// Use it: dragged from the Library onto the page.
		w.during("place", 20*time.Second, func(s constructor.TourStatus) bool {
			if id := first(s); !strings.HasPrefix(id, "palette:") || len(s.Targets) < 2 {
				return w.common(s)
			}
			from, page := s.Targets[0].Bounds, s.Targets[1].Bounds
			w.drag(from, page.X+page.W/2, page.Y+page.H*0.8)
			return true
		})
	case "timeline":
		// See what happened: the button pressed in the app, its mark picked, and only it shown.
		pressedAt := time.Time{}
		w.during("timeline", buildLimit, func(s constructor.TourStatus) bool {
			id := first(s)
			switch {
			case id == "editor:timeline-only-control":
				w.screenshot(w.look + "-tour-timeline-picked.png")
				w.clickAt(s.Targets[0].Bounds)
				return true
			case id == "editor:timeline-lanes" && s.Waiting:
				if time.Since(pressedAt) < 3*time.Second {
					return false
				}
				pressedAt = time.Now()
				w.pressInApp(strings.TrimPrefix(w.node, "design:"))
				return true
			case id == "editor:timeline-lanes" && len(s.Targets) > 1:
				w.clickAt(s.Targets[1].Bounds) // the lit mark
				return true
			case id == "editor:run-app":
				t.Fatalf("the app is not running at the Timeline: %s", s.Text)
			case id == "" && len(s.Buttons) > 0 && s.Buttons[0] == "Take me there":
				w.press("tour:primary", "Take me there")
				return true
			}
			return w.common(s)
		})
	case "name":
		w.during("name", 20*time.Second, func(s constructor.TourStatus) bool {
			if field, ok := target(s, "settings:productName"); ok {
				w.typeInto(fluidui.WidgetInfo{Bounds: field}, "First App")
				w.key("enter")
				return true
			}
			return w.common(s)
		})
	case "package":
		// Package it. A running app is stopped first, when the Console offers to.
		packaging, stopped := false, false
		w.during("package", 3*buildLimit, func(s constructor.TourStatus) bool {
			switch id := first(s); {
			case s.Problem:
				w.screenshot(w.look + "-tour-package-failed.png")
				t.Fatalf("packaging failed: %s\n%s", s.Note, w.console(w.inspect()))
			case s.Waiting:
				return false
			case id == "editor:console-action" && !stopped:
				stopped = true
				w.clickAt(s.Targets[0].Bounds)
				return true
			case id == "deploy:package-app" && !packaging:
				packaging = true
				w.clickAt(s.Targets[0].Bounds)
				return true
			case id == "deploy:package-app", id == "editor:console-action":
				return false
			}
			return w.common(s)
		})
	default:
		t.Fatalf("the walk does not know the step %s", step)
	}
}

// TestLiveTour takes all six tutorials in the real app, from the Start screen's offer to
// the last finish, doing each step as the card asks: the drags, real Runs, the Go typed
// and saved, and a real Package.
func TestLiveTour(t *testing.T) {
	for look, label := range map[string]string{"light": "Press here", "dark": "Greet"} {
		t.Run(look, func(t *testing.T) { walkTour(t, look, label) })
	}
}
