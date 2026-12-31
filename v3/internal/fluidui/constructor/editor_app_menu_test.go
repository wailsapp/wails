package constructor

import (
	"errors"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"runtime"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func menuEditor(t *testing.T) *Editor {
	t.Helper()
	e := chromeEditor(t)
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 800})
	return e
}

func TestMenusHaveWhatAMacUserLooksFor(t *testing.T) {
	want := map[string][]string{
		"File": {"Project…", "Start Screen…", "Save All", "Settings…"},
		"Edit": {"Undo", "Redo", "Cut", "Copy", "Paste", "Select All", "Find…"},
		"View": {"Command Palette…", "Design", "Code", "Test", "Deploy", "Zoom to Fit", "Actual Size", "Zoom In", "Zoom Out", "Show Problems", "Next Problem", "Previous Problem", "Preview", "Use System Appearance", "Use Light Appearance", "Use Dark Appearance", "Reset Layout", "Enter Full Screen"},
		"Help": {"Tutorials…", "Tutorial: Your first screen", "Tutorial: Connect to Go", "Tutorial: See what your app did", "Tutorial: Bring it to life", "Tutorial: Make a component", "Tutorial: Ship it", "What's New in FluidUI"},
	}
	if runtime.GOOS != "darwin" {
		// Elsewhere Quit is in File: macOS has it in the application's own menu.
		want["File"] = append(want["File"], "Quit")
	}
	menus := AppMenus()
	if len(menus) != len(want) {
		t.Fatalf("%d menus", len(menus))
	}
	e := menuEditor(t)
	states := e.MenuStates()
	for _, menu := range menus {
		var labels []string
		for _, command := range menu.Commands {
			labels = append(labels, command.Label)
			if _, known := states[command.ID]; !known {
				t.Errorf("%s has no state", command.ID)
			}
		}
		if strings.Join(labels, "|") != strings.Join(want[menu.Label], "|") {
			t.Errorf("%s: %v", menu.Label, labels)
		}
	}
}

func TestSaveShowsItsShortcut(t *testing.T) {
	for _, menu := range AppMenus() {
		for _, command := range menu.Commands {
			if command.ID == "save" && !strings.HasSuffix(command.shortcutText(), "+S") {
				t.Fatalf("Save shows %q", command.shortcutText())
			}
		}
	}
}

// One choice is one step, whichever way it came: a menu runs the shortcut, it does not
// add to it.
func TestMenuCommandRunsOnce(t *testing.T) {
	e := menuEditor(t)
	root := e.Document.Selected
	if e.Document.Node(root) == nil {
		t.Fatal("nothing selected")
	}
	for i := range 3 {
		if err := e.Document.Update(root, "name", func(n *viewdoc.Node) { n.Name = "Step" + strings.Repeat("!", i) }); err != nil {
			t.Fatal(err)
		}
	}
	e.Tick()
	e.UI.Blur()
	e.RunMenuCommand("undo")
	if got := e.Document.Node(root).Name; got != "Step!" {
		t.Fatalf("undo went to %q", got)
	}
	e.RunMenuCommand("redo")
	if got := e.Document.Node(root).Name; got != "Step!!" {
		t.Fatalf("redo went to %q", got)
	}
}

func TestMenuFollowsWhatHasFocus(t *testing.T) {
	e := menuEditor(t)
	e.UI.Blur()
	states := e.MenuStates()
	if !states["cut"].Disabled || !states["paste"].Disabled || !states["select-all"].Disabled {
		t.Fatalf("editing commands on with nothing to edit: %+v", states)
	}
	e.UI.Clipboard = &recordingClipboard{}
	if err := e.UI.Focus("editor:search"); err != nil {
		t.Fatal(err)
	}
	states = e.MenuStates()
	if states["paste"].Disabled {
		t.Fatalf("a focused field cannot be edited: %+v", states)
	}
}

func TestMenuChoosesTheAppearanceAndNamesPreview(t *testing.T) {
	e := menuEditor(t)
	if !e.MenuStates()["theme-system"].Disabled {
		t.Fatal("System is offered while it is already the choice")
	}
	e.RunMenuCommand("theme-dark")
	e.Tick()
	if e.ChosenAppearance() != "dark" || !e.MenuStates()["theme-dark"].Disabled || e.MenuStates()["theme-system"].Disabled {
		t.Fatalf("after Dark: chosen %q, states %+v", e.ChosenAppearance(), e.MenuStates())
	}
	e.RunMenuCommand("theme-system")
	if e.ChosenAppearance() != "" {
		t.Fatal("the menu did not go back to the system")
	}
	e.RunMenuCommand("preview")
	if got := e.MenuStates()["preview"].Label; got != "Edit Design" {
		t.Fatalf("preview reads %q", got)
	}
}

func TestDisabledCommandDoesNothing(t *testing.T) {
	e := menuEditor(t)
	e.RunMenuCommand(menuFullScreen) // no host has offered it
	if !e.MenuStates()[menuFullScreen].Disabled {
		t.Fatal("full screen on with no host")
	}
	ran := 0
	e.OnFullScreen = func() { ran++ }
	e.RunMenuCommand(menuFullScreen)
	if ran != 1 {
		t.Fatalf("ran %d times", ran)
	}
}

// A native menu's accelerator comes back to the window as a key nothing took, so a
// command run from the menu must not send its key round again.
func TestAMenuCommandDoesNotGoBackThroughTheKeys(t *testing.T) {
	e := menuEditor(t)
	heard := 0
	e.UI.SetHostKeys(uihost.Key{}, func(fluidui.Key, fluidui.Modifiers) bool { heard++; return false })
	for _, id := range []string{"save", "zoom-fit", "undo", "copy"} {
		e.RunMenuCommand(id)
	}
	if heard != 0 {
		t.Fatalf("%d commands went round through the keys", heard)
	}
}

func TestEveryAcceleratorIsSpelled(t *testing.T) {
	seen := map[string]string{}
	for _, menu := range AppMenus() {
		for _, command := range menu.Commands {
			keys := command.Accelerator()
			if command.Key != "" && keys == "" {
				t.Fatalf("%s has keys and no accelerator", command.ID)
			}
			if keys != "" && seen[keys] != "" {
				t.Fatalf("%s and %s share %s", seen[keys], command.ID, keys)
			}
			seen[keys] = command.ID
		}
	}
	if seen["CmdOrCtrl+Shift+z"] != "redo" || seen["CmdOrCtrl+="] != "zoom-in" || seen["CmdOrCtrl+-"] != "zoom-out" {
		t.Fatalf("%v", seen)
	}
}

func TestAPanelThatWouldNotMoveSaysSoInTheStatusBar(t *testing.T) {
	e := menuEditor(t)
	e.event(fluidui.Event{Type: fluidui.DockError, Value: errors.New("no room there")})
	if !strings.Contains(e.Status, "no room there") {
		t.Fatalf("status %q", e.Status)
	}
}

// It fills the window, so anything added before it would be painted over.
func TestTheChromeSurfaceIsBehindEverything(t *testing.T) {
	e := menuEditor(t)
	if got := e.UI.Inspect()[0].ID; got != chromeSurface {
		t.Fatalf("%s is first", got)
	}
}

func TestAClipboardThatFailedSaysSoInTheStatusBar(t *testing.T) {
	e := menuEditor(t)
	e.event(fluidui.Event{Type: fluidui.ClipboardError, Value: errors.New("the clipboard changed")})
	if !strings.Contains(e.Status, "the clipboard changed") {
		t.Fatalf("status %q", e.Status)
	}
}
