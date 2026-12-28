package constructor

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

func settingsProject(t *testing.T, raw string) (*Document, *viewdoc.Project) {
	t.Helper()
	var project viewdoc.Project
	if err := json.Unmarshal([]byte(raw), &project); err != nil {
		t.Fatal(err)
	}
	doc, err := NewDocument(&project)
	if err != nil {
		t.Fatal(err)
	}
	return doc, doc.Project
}

func TestProjectSettingsRoundTripPreservesUnknownFields(t *testing.T) {
	raw := `{
	  "version": 1,
	  "name": "Notes",
	  "config": {
	    "productName": "Old Notes",
	    "companyName": "Old Company",
	    "productIdentifier": "com.example.oldnotes",
	    "description": "Old description",
	    "version": "1.0.0",
	    "custom": {"nested": [1, false, "x"]},
	    "mac": {"category": "public.app-category.productivity"}
	  },
	  "theme": {
	    "accent": "#112233",
	    "radius": 4,
	    "mode": "auto",
	    "custom": {"keep": true}
	  },
	  "windows": [{"id": "main", "name": "Main", "title": "Main", "width": 640, "height": 480, "root": {"id": "page", "type": "page"}}]
	}`
	doc, project := settingsProject(t, raw)
	settings, err := project.Settings()
	if err != nil {
		t.Fatal(err)
	}
	if settings.Identity.ProductName != "Old Notes" || settings.Theme.Primary != "#112233" || settings.Theme.Radius == nil || *settings.Theme.Radius != 4 {
		t.Fatalf("unexpected settings: %+v", settings)
	}
	err = doc.UpdateSettings("Set identity and theme", func(s *viewdoc.ProjectSettings) {
		s.Identity.ProductName = "New Notes"
		s.Identity.CompanyName = "New Company"
		s.Identity.ProductIdentifier = "com.example.newnotes"
		s.Identity.Description = "New description"
		s.Identity.Version = "2.1.0"
		s.Theme.Primary = "#334455"
		s.Theme.Radius = pointer(12)
	})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "constructor.json")
	if err := doc.Save(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	var config, theme map[string]json.RawMessage
	if err := json.Unmarshal(fields["config"], &config); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(fields["theme"], &theme); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"custom": `{"nested":[1,false,"x"]}`,
		"mac":    `{"category":"public.app-category.productivity"}`,
	} {
		if !jsonEqual(t, config[key], want) {
			t.Fatalf("config unknown field %s changed: %s", key, config[key])
		}
	}
	if !jsonEqual(t, theme["custom"], `{"keep":true}`) || !jsonEqual(t, theme["mode"], `"auto"`) {
		t.Fatalf("theme unknown fields changed: %s %s", theme["mode"], theme["custom"])
	}
	for key, want := range map[string]string{
		"productName":       `"New Notes"`,
		"companyName":       `"New Company"`,
		"productIdentifier": `"com.example.newnotes"`,
		"description":       `"New description"`,
		"version":           `"2.1.0"`,
	} {
		if !jsonEqual(t, config[key], want) {
			t.Fatalf("config %s = %s, want %s", key, config[key], want)
		}
	}
	if !jsonEqual(t, theme["primary"], `"#334455"`) || !jsonEqual(t, theme["radius"], `12`) {
		t.Fatalf("theme values = %s %s", theme["primary"], theme["radius"])
	}
	if _, stale := theme["accent"]; stale {
		t.Fatal("the old name was written back")
	}
	reloaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if persisted, err := reloaded.Project.Settings(); err != nil || persisted.Identity.ProductName != "New Notes" || *persisted.Theme.Radius != 12 {
		t.Fatalf("reloaded settings: %+v, %v", persisted, err)
	}
}

func jsonEqual(t *testing.T, value json.RawMessage, want string) bool {
	t.Helper()
	var a, b any
	if err := json.Unmarshal(value, &a); err != nil {
		t.Fatalf("decode %s: %v", value, err)
	}
	if err := json.Unmarshal([]byte(want), &b); err != nil {
		t.Fatal(err)
	}
	return reflect.DeepEqual(a, b)
}

// The canvas shows the choice as it is made, before anything is saved.
func TestProjectTabRestylesTheCanvasStraightAway(t *testing.T) {
	e := editorFixture(t)
	e.inspectorTab = "Project"
	e.inspectorDirty = true
	e.Tick()
	family, ok := e.UI.Lookup("settings:family")
	if !ok {
		t.Fatalf("no family picker; status %q", e.Status)
	}
	if !strings.Contains(fmt.Sprint(family.Options), "australis") {
		t.Fatalf("options = %v", family.Options)
	}
	family.OnEvent(fluidui.Event{Type: fluidui.Change, ID: family.ID, Value: "australis"})
	e.Tick()
	if settings, _ := e.Document.Project.Settings(); settings.Theme.Family != "australis" {
		t.Fatalf("settings = %+v", settings.Theme)
	}
	want, _ := skins.Lookup(skins.Australis)
	if e.designTheme().Background != want.Light.Background {
		t.Fatalf("the canvas kept its old look")
	}
	radius, _ := e.UI.Lookup("settings:radius")
	radius.Text = "21"
	radius.OnEvent(fluidui.Event{Type: fluidui.Blur, ID: radius.ID})
	e.Tick()
	if e.designTheme().Radius != 21 {
		t.Fatalf("radius = %v", e.designTheme().Radius)
	}
}

func TestEditorProjectSettingsTabEditsIdentityAndTheme(t *testing.T) {
	e := editorFixture(t)
	project := e.Document.Project
	if err := project.SetSettings(viewdoc.ProjectSettings{Theme: viewdoc.ThemeSettings{Radius: pointer(8)}}); err != nil {
		t.Fatal(err)
	}
	e.inspectorTab = "Project"
	e.inspectorDirty = true
	e.Tick()
	for _, id := range []string{"settings:productName", "settings:companyName", "settings:productIdentifier", "settings:version", "settings:description", "settings:primary", "settings:radius"} {
		if _, ok := e.UI.Lookup(id); !ok {
			t.Fatalf("project settings field %s was not mounted; status=%s", id, e.Status)
		}
	}
	change := func(id, value string) {
		w, ok := e.UI.Lookup(id)
		if !ok {
			t.Fatalf("missing %s", id)
		}
		w.OnEvent(fluidui.Event{Type: fluidui.Change, ID: id, Value: value})
		e.Tick()
	}
	change("settings:productName", "Notes Desktop")
	change("settings:companyName", "Example Co")
	change("settings:productIdentifier", "com.example.notes")
	change("settings:version", "2.4.1")
	change("settings:description", "A native notes app")
	commit := func(id, value string) {
		w, ok := e.UI.Lookup(id)
		if !ok {
			t.Fatalf("missing %s", id)
		}
		w.Text = value
		w.OnEvent(fluidui.Event{Type: fluidui.Commit, ID: id, Value: value})
		e.Tick()
	}
	commit("settings:radius", "14")
	settings, err := e.Document.Project.Settings()
	if err != nil {
		t.Fatal(err)
	}
	if settings.Identity.ProductName != "Notes Desktop" || settings.Identity.CompanyName != "Example Co" || settings.Identity.ProductIdentifier != "com.example.notes" || settings.Identity.Version != "2.4.1" || settings.Identity.Description != "A native notes app" {
		t.Fatalf("identity edits were not stored: %+v", settings.Identity)
	}
	if settings.Theme.Radius == nil || *settings.Theme.Radius != 14 {
		t.Fatalf("radius edit was not stored: %+v", settings.Theme)
	}
	commit("settings:radius", "invalid")
	if !strings.Contains(e.Status, "Corner radius") {
		t.Fatalf("invalid radius was not reported: %s", e.Status)
	}
	if settings, _ := e.Document.Project.Settings(); settings.Theme.Radius == nil || *settings.Theme.Radius != 14 {
		t.Fatal("invalid radius replaced the stored value")
	}
}

func pointer(value float64) *float64 { return &value }

func TestAccentIsReadAsPrimaryAndNotWrittenBack(t *testing.T) {
	var theme viewdoc.ThemeSettings
	if err := json.Unmarshal([]byte(`{"family":"australis","mode":"dark","accent":"#112233","custom":1}`), &theme); err != nil {
		t.Fatal(err)
	}
	if theme.Primary != "#112233" || theme.Family != "australis" || theme.Mode != "dark" {
		t.Fatalf("theme = %+v", theme)
	}
	data, err := json.Marshal(theme)
	if err != nil {
		t.Fatal(err)
	}
	if !jsonEqual(t, data, `{"family":"australis","mode":"dark","primary":"#112233","custom":1}`) {
		t.Fatalf("saved as %s", data)
	}
}
