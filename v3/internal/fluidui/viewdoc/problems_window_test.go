package viewdoc

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A check of one window reports that window's problems alone, and compiles no other.
func TestCheckDesignCanCheckOneWindow(t *testing.T) {
	project := accessProject(heading(), node("photo", "image", map[string]any{"src": "", "alt": ""}))
	project.Windows = append(project.Windows, &Window{ID: "other", Name: "Other", Title: "Other", Width: 480, Height: 360,
		Root: &Node{ID: "page2", Type: "page", Children: []*Node{node("title2", "heading", map[string]any{"text": "Other", "level": 1.}), node("save", "button", map[string]any{"label": ""})}}})
	if all := CheckDesign(project, DesignOptions{Views: true}); len(problemsAbout(all, "photo")) == 0 || len(problemsAbout(all, "save")) == 0 {
		t.Fatalf("the whole project's problems: %+v", all)
	}
	compiled := map[string]int{}
	options := DesignOptions{Views: true, Window: "other", Compile: func(w *Window) ([]*fluidui.Widget, []Issue, error) {
		compiled[w.ID]++
		return BuildWidgetsWithOptions(w, "", RenderOptions{})
	}}
	one := CheckDesign(project, options)
	if len(problemsAbout(one, "photo")) != 0 || len(problemsAbout(one, "save")) == 0 {
		t.Fatalf("window other's problems: %+v", one)
	}
	for _, p := range one {
		if p.Window != "other" {
			t.Fatalf("a problem from window %q: %+v", p.Window, p)
		}
	}
	if compiled["main"] != 0 || compiled["other"] != 1 {
		t.Fatalf("compiled %v", compiled)
	}
	if missing := CheckDesign(project, DesignOptions{Views: true, Window: "gone"}); len(missing) != 0 {
		t.Fatalf("a window that is not there: %+v", missing)
	}
}
