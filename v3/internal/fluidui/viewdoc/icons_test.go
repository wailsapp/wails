package viewdoc

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// Every retired name draws as the icon it became, and none hides a current one.
func TestRetiredLucideNamesStillDraw(t *testing.T) {
	if len(lucideRenamed) < 200 {
		t.Fatalf("%d renames; want Lucide's list", len(lucideRenamed))
	}
	for old, current := range lucideRenamed {
		if _, ok := lucide.Lookup(old); ok {
			t.Errorf("%s is still an icon; it must not be renamed", old)
		}
		want, ok := lucide.Lookup(current)
		if !ok {
			t.Errorf("%s becomes %s, which is not an icon", old, current)
		}
		if got := renderIcon(old); got != want {
			t.Errorf("%s draws %v; want %s", old, got.Name(), current)
		}
		if message := iconProblem(old); message != "" {
			t.Errorf("%s: %s", old, message)
		}
	}
	// The catalogue's own short names win.
	if renderIcon("home").Name() != "house" || renderIcon("edit").Name() != "pencil" {
		t.Error("a short name lost to a rename")
	}
}

// A retired name is noted, and the fix writes the new one for every use at once.
func TestARetiredIconGetsAUseIconFix(t *testing.T) {
	project := accessProject(
		node("warn", "icon", map[string]any{"name": "alert-triangle"}),
		node("ok", "icon", map[string]any{"name": "house"}),
		node("save", "button", map[string]any{"label": "Save", "icon": "check-circle"}),
	)
	var found []Problem
	for _, p := range CheckDesign(project, DesignOptions{Views: true}) {
		if p.Code == CodeRenamedIcon {
			found = append(found, p)
		}
	}
	if len(found) != 2 || found[0].Node != "warn" || found[0].Severity != SeverityInfo || len(found[0].Fixes) != 1 || found[0].Fixes[0].ID != FixUseIcon || !found[0].Fixes[0].All {
		t.Fatalf("problems %+v; want a note with a use-icon fix on warn and save", found)
	}
	fixed, _, err := ApplyFix(project, DesignOptions{Views: true}, FixRequest{Problem: found[0].ID, Fix: FixUseIcon})
	if err != nil {
		t.Fatal(err)
	}
	warn, _ := findProjectNode(fixed, "warn")
	if got := warn.Props["name"]; got != "triangle-alert" {
		t.Fatalf("fixed name = %v; want triangle-alert", got)
	}
	if before, _ := findProjectNode(project, "warn"); before.Props["name"] != "alert-triangle" {
		t.Fatal("the fix changed the project it was given")
	}
}
