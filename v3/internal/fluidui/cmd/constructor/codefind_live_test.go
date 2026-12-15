package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func findCount(s []fluidui.WidgetInfo) string {
	return findConstructorWidget(s, "code:find-count").Text
}

func (a *constructorLive) waitCount(want string) []fluidui.WidgetInfo {
	a.t.Helper()
	return a.waitFor(func(s []fluidui.WidgetInfo) bool { return strings.HasSuffix(findCount(s), want) })
}

// TestLiveCodeFind finds and replaces in the code editor of the real application, in
// a light skin and a dark one, with the keys someone would press. Set
// FLUIDUI_CONSTRUCTOR_LIVE and FLUIDUI_CONSTRUCTOR_WAILS3 to built binaries.
func TestLiveCodeFind(t *testing.T) {
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 binary path")
	}
	t.Setenv("PATH", filepath.Dir(wails3)+string(os.PathListSeparator)+os.Getenv("PATH"))
	failingEditors(t)
	for _, tc := range []struct {
		family, mode  string
		width, height int
	}{
		{"borealis", "light", 1440, 900},
		{"australis", "dark", 1100, 700},
	} {
		name := fmt.Sprintf("find-%s-%s", tc.family, tc.mode)
		t.Run(name, func(t *testing.T) {
			view, source := liveCodeProject(t, tc.family, tc.mode)
			app := launchProject(t, view, "--width="+strconv.Itoa(tc.width), "--height="+strconv.Itoa(tc.height))
			app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design-hit:save").ID != "" })
			app.settled()
			state := app.openMethod()
			if !findConstructorWidget(state, "code:find").Hidden {
				t.Fatal("the bar shows before it is asked for")
			}
			original := panelText(state)
			if tc.mode == "dark" {
				// The project's theme is the design's; Constructor's own is this button. Find
				// then opens from there, with the focus outside the editor.
				app.click(app.widget(app.inspect(), "editor:theme"))
				app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:theme").Text == "Light" })
				app.settled()
			}

			// Cmd+F opens the bar with the caret in Find, and counts as letters arrive.
			app.input(automation.InputEvent{Type: "key", Key: "f", Meta: true})
			app.waitFor(func(s []fluidui.WidgetInfo) bool {
				find := findConstructorWidget(s, "code:find")
				return !find.Hidden && find.Focused
			})
			app.typeText("note")
			state = app.waitCount(" of 2")
			first := findCount(state)
			state = app.settled()
			app.screenshot(name + "-bar.png")
			text, bar, closeButton := app.widget(state, "code:source"), app.widget(state, "code:find"), app.widget(state, "code:find-close")
			if bar.Bounds.Y+bar.Bounds.H > text.Bounds.Y || closeButton.Bounds.X+closeButton.Bounds.W > text.Bounds.X+text.Bounds.W+1 {
				t.Fatalf("the bar at %v and its Close at %v do not fit above the text at %v", bar.Bounds, closeButton.Bounds, text.Bounds)
			}
			app.input(automation.InputEvent{Type: "key", Key: "enter"})
			app.waitFor(func(s []fluidui.WidgetInfo) bool {
				return findCount(s) != first && strings.HasSuffix(findCount(s), " of 2")
			})
			app.input(automation.InputEvent{Type: "key", Key: "g", Meta: true})
			app.waitFor(func(s []fluidui.WidgetInfo) bool { return findCount(s) == first })

			// Replace All changes both, and one Cmd+Z in the editor brings both back.
			app.click(app.widget(state, "code:replace"))
			app.typeText("memo")
			app.click(app.widget(state, "code:replace-all"))
			state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findCount(s) == "No results" })
			if got := panelText(state); strings.Count(got, "memo") != 2 || strings.Contains(strings.ToLower(got), "note") {
				t.Fatalf("after Replace All:\n%s", got)
			}
			app.settled()
			app.screenshot(name + "-replaced.png")
			app.click(app.widget(state, "code:source"))
			app.input(automation.InputEvent{Type: "key", Key: "z", Meta: true})
			state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return panelText(s) == original })
			app.waitCount(" of 2") // undo gives back the selection too, which was a match
			if _, err := os.Stat(source); err != nil {
				t.Fatal(err)
			}
			if data, _ := os.ReadFile(source); string(data) != liveCodeModel {
				t.Fatalf("nothing was saved, and the file is\n%s", data)
			}

			// Replace changes the one match, and Save writes it like anything typed.
			app.typeInto(app.widget(state, "code:find"), "writes")
			state = app.waitCount("1 of 1")
			app.typeInto(app.widget(state, "code:replace"), "stores")
			app.input(automation.InputEvent{Type: "key", Key: "enter"})
			app.waitFor(func(s []fluidui.WidgetInfo) bool {
				return strings.Contains(panelText(s), "// Save stores the note.") && findCount(s) == "No results"
			})
			app.save()
			waitForText(t, source, "// Save stores the note.\n")

			// Escape gives the editor back its room and the focus.
			app.input(automation.InputEvent{Type: "key", Key: "escape"})
			app.waitFor(func(s []fluidui.WidgetInfo) bool {
				return findConstructorWidget(s, "code:find").Hidden && findConstructorWidget(s, "code:source").Focused
			})

			// The whole file is searched the same way, and Control opens the bar too.
			app.click(app.widget(app.inspect(), "code:file"))
			app.waitFor(func(s []fluidui.WidgetInfo) bool { return strings.HasPrefix(panelText(s), "package views") })
			app.input(automation.InputEvent{Type: "key", Key: "f", Control: true})
			app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "code:find").Focused })
			app.typeText("notes")
			state = app.waitCount(" of 3")
			app.settled()
			app.screenshot(name + "-file.png")
			app.click(app.widget(state, "code:find-case"))
			app.waitFor(func(s []fluidui.WidgetInfo) bool { return findCount(s) == "No results" })
			app.settled()
			app.screenshot(name + "-no-results.png")
		})
	}
}
