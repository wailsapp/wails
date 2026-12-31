package viewdoc

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func appMenuWidget(t *testing.T, platform string, props map[string]any) *fluidui.Widget {
	t.Helper()
	bar := &Node{ID: "bar", Type: "titlebar", Children: []*Node{{ID: "menu", Type: "app-menu", Props: props}}}
	window := &Window{Width: 480, Height: 300, Root: &Node{ID: "page", Type: "page", Children: []*Node{bar}}}
	widgets, issues, err := BuildWidgetsWithOptions(window, "", RenderOptions{TargetPlatform: platform})
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 0 {
		t.Fatalf("issues: %+v", issues)
	}
	for _, w := range widgets {
		if w.ID == WidgetID("menu") {
			return w
		}
	}
	t.Fatal("no app menu was built")
	return nil
}

// An app menu is a button with a submenu for each menu, whose items say which menu
// they are in. A title bar can hold one.
func TestAnAppMenuIsAButtonOfMenus(t *testing.T) {
	if !CanContain("titlebar", "app-menu") {
		t.Fatal("a title bar cannot hold an app menu")
	}
	w := appMenuWidget(t, "linux", map[string]any{"items": []any{"File: New, -, Quit", "Help: About"}})
	if w.Kind != fluidui.DropdownKind || w.Hidden || !w.Icons.Leading.Valid() {
		t.Fatalf("the app menu is %v, hidden %v", w.Kind, w.Hidden)
	}
	if len(w.Options) != 2 || w.Options[0].Label != "File" || len(w.Options[0].Children) != 3 {
		t.Fatalf("menus %+v", w.Options)
	}
	if got := w.Options[0].Children[2].Value; got != "File/Quit" {
		t.Fatalf("an item's value is %q, want File/Quit", got)
	}
	if w.Options[0].Children[1].Kind != fluidui.MenuSeparator {
		t.Fatal("a - is not a separator")
	}
}

// macOS keeps an application's menu in its menu bar, so the button is hidden there,
// unless it is asked for.
func TestAnAppMenuIsHiddenOnMacOS(t *testing.T) {
	if w := appMenuWidget(t, "macos", nil); !w.Hidden {
		t.Fatal("the app menu shows on macOS")
	}
	if w := appMenuWidget(t, "macos", map[string]any{"showOnMac": true}); w.Hidden {
		t.Fatal("Show on macOS did not show it")
	}
}
