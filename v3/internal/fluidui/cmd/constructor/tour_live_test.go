package main

import (
	"encoding/json"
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
			w.t.Fatalf("the tour ended in %s", step)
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
		// The Console has the app's address a moment after the build has ended.
		w.constructorLive.waitLonger(30*time.Second, func(s []fluidui.WidgetInfo) bool { return automationAddress.MatchString(w.console(s)) })
		w.running = w.automation()
	}
	w.running.click(w.t, id)
}

// walkTour takes the tour with a button that says label. A label that makes the name of
// a method the project came with, as Greet does, is wired to that method and nothing is
// written: the cards say so, and the line typed still has to be what the app shows.
func walkTour(t *testing.T, look, label string) {
	old := label == "Greet"
	wails3 := liveWails3(t)
	liveLimit = 8 * buildLimit
	t.Cleanup(func() { liveLimit = 45 * time.Second })
	// A walk that fails with the practice app up would leave it running.
	t.Cleanup(func() { stopProcess("my-first-app") })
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
	w := &tourWalk{liveStart: launchStart(t, wails3, "--appearance="+look), t: t, look: look}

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

	// Its practice project is made with wails3 init, where the Start screen makes projects.
	w.during("project", buildLimit, func(constructor.TourStatus) bool { return false })
	status := w.card()
	project := status.Project
	if want := filepath.Join(home, "Constructor tutorials"); filepath.Dir(project) != want {
		t.Fatalf("the practice project is %s, outside %s", project, want)
	}
	view := filepath.Join(project, "views", "home.view.json")
	if _, err := os.Stat(view); err != nil {
		t.Fatal(err)
	}
	shot := func(name string) { w.settled(); w.screenshot(look + "-tour-" + name + ".png") }
	shot("01-button")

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
	shot("02-label")

	// Say what it does: typed in Label.
	w.during("label", 20*time.Second, func(s constructor.TourStatus) bool {
		if id := first(s); strings.HasPrefix(id, "design:") {
			w.node = id
		}
		if field, ok := target(s, "property:label"); ok {
			w.typeInto(fluidui.WidgetInfo{Bounds: field}, label)
			return true
		}
		return w.common(s)
	})
	if w.node == "" {
		// The drop left it selected, so the card never had to point at it.
		for _, widget := range w.inspect() {
			if widget.Text == label && strings.HasPrefix(widget.ID, "design:") {
				w.node = widget.ID
			}
		}
	}
	if w.node == "" {
		t.Fatal("the canvas has no button with the label typed")
	}
	shot("03-size")

	// Make it wider: a number typed in Width.
	w.during("size", 20*time.Second, func(s constructor.TourStatus) bool {
		if field, ok := target(s, "style:width"); ok {
			w.typeInto(fluidui.WidgetInfo{Bounds: field}, "240")
			w.key("enter")
			return true
		}
		return w.common(s)
	})
	shot("04-run")

	// Run it, and press Say hello in the app.
	pressed := false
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
		case strings.Contains(s.Text, "Your app is open"):
			w.screenshot(look + "-tour-04-run-open.png")
			w.pressInApp("greet")
			return true
		}
		return false
	})
	w.running.waitForText(t, label)
	shot("05-wire")

	// Connect it to Go: the pin's list, and OnClick dragged onto the empty canvas.
	w.during("wire", 40*time.Second, func(s constructor.TourStatus) bool {
		switch {
		case first(s) == "editor:quick":
			if said := strings.Contains(s.Text, "already has a method called Greet"); said != old {
				t.Errorf("for a button that says %s the card says %q", label, s.Text)
			}
			w.key("enter")
			return true
		case first(s) == w.node && len(s.Targets) > 1:
			pins := s.Targets[1].Bounds
			if pins.W <= 24 { // the mark: rest on it
				w.input(automation.InputEvent{Type: "move", X: pins.X + pins.W/2, Y: pins.Y + pins.H/2})
				time.Sleep(700 * time.Millisecond)
				return true
			}
			w.screenshot(look + "-tour-05-wire-pins.png")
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
	shot("06-code")

	// See the Go it wrote: the line typed where the caret is put, and saved.
	typed, saved := false, false
	w.during("code", 2*buildLimit, func(s constructor.TourStatus) bool {
		switch {
		case s.Waiting:
			return false
		case s.Problem:
			w.screenshot(look + "-tour-06-code-problem.png")
			t.Fatalf("the line did not compile: %s\n%s", s.Note, panelText(w.inspect()))
		case first(s) == "code:source" && !typed:
			typed = true
			if said := strings.Contains(s.Text, "the project came with"); said != old {
				t.Errorf("for a button that says %s the Code card says %q", label, s.Text)
			}
			w.input(automation.InputEvent{Type: "text", Text: `h.Message.Set("It works")`}, automation.InputEvent{Type: "key", Key: "enter"})
			return true
		case first(s) == "editor:save" && !saved:
			saved = true
			w.screenshot(look + "-tour-06-code-typed.png")
			w.clickAt(s.Targets[0].Bounds)
			return true
		case strings.Contains(s.Text, "Your app has rebuilt"):
			w.screenshot(look + "-tour-06-code-rebuilt.png")
			w.running = nil // the rebuilt app is another process
			w.pressInApp(strings.TrimPrefix(w.node, "design:"))
			return true
		}
		return w.common(s)
	})
	w.running.waitForText(t, "It works")
	shot("07-enter")

	// Bring it in with motion.
	w.during("enter", 20*time.Second, func(s constructor.TourStatus) bool {
		if field, ok := target(s, "inspector:motion:enter"); ok {
			w.clickAt(field)
			w.input(automation.InputEvent{Type: "key", Key: "end"}, automation.InputEvent{Type: "key", Key: "enter"})
			return true
		}
		return w.common(s)
	})
	shot("08-play")

	// Play it.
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
	shot("09-component")

	// Make a component: the wizard's two steps, and Save.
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
	shot("10-timeline")

	// See what happened: the button pressed in the app, its mark picked, and only it shown.
	pressedAt := time.Time{}
	w.during("timeline", buildLimit, func(s constructor.TourStatus) bool {
		id := first(s)
		switch {
		case id == "editor:timeline-only-control":
			w.screenshot(look + "-tour-10-timeline-picked.png")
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
	shot("11-name")

	// Name your app.
	w.during("name", 20*time.Second, func(s constructor.TourStatus) bool {
		if field, ok := target(s, "settings:productName"); ok {
			w.typeInto(fluidui.WidgetInfo{Bounds: field}, "First App")
			w.key("enter")
			return true
		}
		return w.common(s)
	})
	shot("12-package")

	// Package it: the app is still running, so the Console offers to stop it first.
	packaging, stopped := false, false
	w.during("package", 3*buildLimit, func(s constructor.TourStatus) bool {
		switch id := first(s); {
		case s.Problem:
			w.screenshot(look + "-tour-12-package-failed.png")
			t.Fatalf("packaging failed: %s\n%s", s.Note, w.console(w.inspect()))
		case s.Waiting:
			return false
		case id == "editor:console-action" && !stopped:
			stopped = true
			w.clickAt(s.Targets[0].Bounds)
			return true
		case id == "editor:package-app" && !packaging:
			packaging = true
			w.clickAt(s.Targets[0].Bounds)
			return true
		case id == "editor:package-app", id == "editor:console-action":
			return false
		}
		return w.common(s)
	})

	// The finish says what was done, and claims nothing that was skipped.
	status = w.card()
	if status.Step != "finish" || len(status.Skipped) != 0 || !strings.Contains(status.Text, "it is packaged") {
		t.Fatalf("the finish is %+v", status)
	}
	shot("13-finish")
	if want := []string{"project", "button", "label", "size", "run", "wire", "code", "enter", "play", "component", "timeline", "name", "package"}; strings.Join(w.did, " ") != strings.Join(want, " ") {
		t.Fatalf("walked %v, and the tour is %v", w.did, want)
	}

	// What it made is on disk: the design, the Go, the component and the package.
	design := waitForText(t, view, `"label": "`+label+`"`, `"width": "240px"`)
	if !strings.Contains(design, `"click": "home.`) || !strings.Contains(design, `"enter"`) {
		t.Errorf("the design has no wire or no entrance:\n%s", design)
	}
	source, err := os.ReadFile(filepath.Join(project, "views", "home.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), `h.Message.Set("It works")`) {
		t.Errorf("home.go has no line from the tour:\n%s", source)
	}
	if _, err := os.Stat(filepath.Join(project, "views", "components", "info-card.component.json")); err != nil {
		t.Errorf("the project has no component: %v", err)
	}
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

	// Done ends it, and it is remembered as finished.
	w.press("tour:primary", "Done")
	w.waitFor(func([]fluidui.WidgetInfo) bool { return !w.card().Active })
	remembered := waitForText(t, filepath.Join(w.state, "tour.json"), `"finished": true`)
	if strings.Contains(remembered, `"skipped"`) {
		t.Errorf("the tour remembers a skipped step: %s", remembered)
	}
	w.call("close_window", nil)
}

// TestLiveTour takes the whole tour in the real app, from the first run's offer to the
// finish, doing each step as the card asks: the drags, a real Run, the Go typed, saved and
// rebuilt, and a real Package.
func TestLiveTour(t *testing.T) {
	for look, label := range map[string]string{"light": "Press here", "dark": "Greet"} {
		t.Run(look, func(t *testing.T) { walkTour(t, look, label) })
	}
}
