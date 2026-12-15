package fluiduidemo

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

func TestApplicationNavigationAndProjectWorkflow(t *testing.T) {
	d, err := NewApplication(false)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for _, size := range []fluidui.Rect{{W: 1280, H: 820}, {W: 900, H: 680}, {W: 680, H: 520}, {W: 1280, H: 820}} {
		if err = d.UI.Layout(size); err != nil {
			t.Fatal(err)
		}
		for _, id := range []string{"studio-navigation::list", "projects-page", "studio-project-website", "studio-project-toolbar", "studio-project-inspector", "studio-footer"} {
			b, ok := d.UI.Bounds(id)
			if !ok || b.W <= 0 || b.H <= 0 || b.X < 0 || b.X+b.W > size.W+.1 {
				t.Fatalf("%s outside %v: %+v", id, size, b)
			}
		}
	}
	lookup := func(id string) *fluidui.Widget {
		t.Helper()
		w, ok := d.UI.Lookup(id)
		if !ok {
			t.Fatalf("missing %s", id)
		}
		return w
	}
	activate := func(id string) {
		t.Helper()
		if err = d.UI.Focus(id); err != nil {
			t.Fatal(err)
		}
		d.UI.KeyDown(fluidui.KeyEnter, false)
		d.UI.KeyUp(fluidui.KeyEnter, false)
	}
	if err = d.UI.Focus("studio-project-search"); err != nil {
		t.Fatal(err)
	}
	d.UI.TextInput("website")
	if lookup("studio-project-website").Hidden || !lookup("studio-project-desktop").Hidden {
		t.Fatal("search did not filter rows")
	}
	activate("studio-new-project")
	activate("studio-create-submit")
	if !lookup("studio-create").Open || !lookup("studio-create-name").Invalid {
		t.Fatal("empty name was accepted")
	}
	if err = d.UI.Focus("studio-create-name"); err != nil {
		t.Fatal(err)
	}
	d.UI.TextInput("Release planning")
	activate("studio-create-submit")
	if lookup("studio-create").Open || lookup("studio-project-new-6").Hidden {
		t.Fatal("created project is not visible")
	}
	if lookup("studio-project-search").Text != "" || lookup("studio-project-count").Text != "7 projects" {
		t.Fatal("creation did not reset filters")
	}
	activate("studio-project-new-6")
	activate("studio-project-details")
	activate("studio-detail-archive")
	if err = d.UI.SetTabsValue("studio-project-filter", "active"); err != nil {
		t.Fatal(err)
	}
	if !lookup("studio-project-new-6").Hidden {
		t.Fatal("archived project remained in active filter")
	}
	if err = d.UI.SetTabsValue("studio-project-filter", "archived"); err != nil {
		t.Fatal(err)
	}
	if lookup("studio-project-new-6").Hidden {
		t.Fatal("archived project missing")
	}
	activate("studio-project-new-6")
	activate("studio-project-details")
	activate("studio-detail-archive")
	if !lookup("studio-project-new-6").Hidden {
		t.Fatal("restored project remained in archived filter")
	}
	if err = d.UI.SetTabsValue("studio-navigation", "tasks"); err != nil {
		t.Fatal(err)
	}
	activate("all-tasks-check-0")
	if !lookup("up-next-check-0").Checked {
		t.Fatal("task state was not shared between pages")
	}
	if err = d.UI.SetTabsValue("studio-navigation", "settings"); err != nil {
		t.Fatal(err)
	}
	changed := false
	d.OnTheme = func(dark bool) { changed = dark }
	activate("studio-dark-mode")
	if !changed || !d.Dark {
		t.Fatal("theme switch did not reach host")
	}
	if err = d.UI.SetTabsValue("studio-navigation", "projects"); err != nil {
		t.Fatal(err)
	}
	if !lookup("up-next-check-0").Checked {
		t.Fatal("navigation lost task state")
	}
}

func TestApplicationInspectorAppliesEditsToSelectedProject(t *testing.T) {
	d, err := NewApplication(false)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := d.UI.Layout(fluidui.Rect{W: 1280, H: 820}); err != nil {
		t.Fatal(err)
	}
	s := d.application
	if s.selected.id != "desktop" || s.inspectorName.Text != "Desktop application" {
		t.Fatal("initial selection was not shown in inspector")
	}
	s.inspectorName.Text = " "
	s.applyProjectChanges()
	if !s.inspectorName.Invalid || s.selected.name != "Desktop application" {
		t.Fatal("empty inspector name was accepted")
	}
	s.inspectorName.Text = "Desktop workspace"
	s.inspectorDescription.Text = "Keyboard-first editing tools"
	s.inspectorCategory.Choice = "Product"
	s.inspectorProgress.Value = 64
	s.inspectorSummary.Checked = true
	if err := d.UI.Focus("studio-inspector-apply"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyEnter, false)
	d.UI.KeyUp(fluidui.KeyEnter, false)
	p := s.selected
	if p.name != "Desktop workspace" || p.description != "Keyboard-first editing tools" || p.category != "Product" || p.progress != .64 || !p.summary {
		t.Fatalf("inspector did not update project: %+v", p)
	}
	if s.tasks[0].project != p.name {
		t.Fatal("rename left related task pointing to the old name")
	}
	if p.card.Text != p.name || s.detail.Text != p.name || s.inspectorName.Invalid {
		t.Fatal("project presentations did not refresh")
	}
	if err := d.UI.Focus("studio-project-website"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyEnter, false)
	d.UI.KeyUp(fluidui.KeyEnter, false)
	if s.selected.id != "website" || s.inspectorName.Text != "Website refresh" || s.inspectorSummary.Checked {
		t.Fatal("row activation did not change inspector")
	}
	if s.detail.Open {
		t.Fatal("selecting a row should keep the workspace open")
	}
	s.selectProject(p)
	if s.inspectorName.Text != "Desktop workspace" || s.inspectorProgress.Value != 64 || !s.inspectorSummary.Checked {
		t.Fatal("selection lost saved properties")
	}
}

func TestApplicationInspectorPreservesDraftsAndRevealsOnNarrowWindow(t *testing.T) {
	d, err := NewApplication(false)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	s := d.application
	p := s.selected
	s.inspectorName.Text = "Unsaved desktop name"
	s.inspectorProgress.Value = 73
	s.selectProject(s.projects[0])
	s.selectProject(p)
	if s.inspectorName.Text != "Unsaved desktop name" || s.inspectorProgress.Value != 73 || p.name != "Desktop application" {
		t.Fatal("selection lost draft or applied it prematurely")
	}
	if err := d.UI.Layout(fluidui.Rect{W: 680, H: 520}); err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Focus("studio-project-desktop"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyEnter, false)
	d.UI.KeyUp(fluidui.KeyEnter, false)
	if s.inspectorName.Text != "Unsaved desktop name" || s.inspectorProgress.Value != 73 {
		t.Fatal("reselecting the same row discarded draft")
	}
	if err := d.UI.Focus("studio-show-properties"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyEnter, false)
	d.UI.KeyUp(fluidui.KeyEnter, false)
	bounds, _ := d.UI.Bounds("studio-inspector-name")
	viewport, _ := d.UI.Bounds("projects-scroll")
	if bounds.Y < viewport.Y || bounds.Y+bounds.H > viewport.Y+viewport.H {
		t.Fatalf("properties action did not reveal field: field=%+v viewport=%+v", bounds, viewport)
	}
	for _, id := range []string{"studio-project-details", "studio-detail-archive"} {
		if err := d.UI.Focus(id); err != nil {
			t.Fatal(err)
		}
		d.UI.KeyDown(fluidui.KeyEnter, false)
		d.UI.KeyUp(fluidui.KeyEnter, false)
	}
	if !p.archived || s.inspectorName.Text != "Unsaved desktop name" || s.inspectorProgress.Value != 73 {
		t.Fatal("archiving discarded pending inspector edits")
	}
	if err := d.UI.Focus("studio-inspector-reset"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyEnter, false)
	d.UI.KeyUp(fluidui.KeyEnter, false)
	if s.inspectorName.Text != p.name || s.inspectorProgress.Value != p.progress*100 {
		t.Fatal("reset did not restore saved values")
	}
}
