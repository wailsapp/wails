package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/templates"
)

// The data-app examples are on the Start screen beside wails' own, under Examples,
// and the copy their picture is drawn from keeps their data files: the canvas shows
// the samples in those, and without them a table shows placeholders.
func TestTheStartScreenListsTheDataExamples(t *testing.T) {
	t.Setenv(features.FluidUIEnv, "1")
	var listed []listedTemplate
	for _, template := range templates.GetDefaultTemplates() {
		listed = append(listed, listedTemplate{Name: template.Name, Title: template.Title, Description: template.Description, Preview: template.Preview, Native: template.Native, Example: template.Example, Layout: template.Layout})
	}
	output, err := json.Marshal(listed)
	if err != nil {
		t.Fatal(err)
	}
	shown, err := parseTemplates(string(output))
	if err != nil {
		t.Fatal(err)
	}
	folder, err := filepath.Abs(filepath.Join("..", "..", "..", "templates"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"demo-contacts", "demo-expenses"} {
		at := slices.IndexFunc(shown, func(t listedTemplate) bool { return t.Name == name })
		if at < 0 {
			t.Fatalf("%s is not on the Start screen", name)
		}
		if !shown[at].Example || shown[at].group() != 2 {
			t.Errorf("%s is not under Examples: %+v", name, shown[at])
		}
		view, err := copyPreview(filepath.Join(folder, name), shown[at].Preview, filepath.Join(t.TempDir(), name))
		if err != nil {
			t.Fatal(err)
		}
		data, err := filepath.Glob(filepath.Join(filepath.Dir(view), "data", "*.data.json"))
		if err != nil || len(data) == 0 {
			t.Errorf("the preview of %s has no data files beside %s: %v", name, view, err)
		}
		if _, err := os.Stat(filepath.Join(filepath.Dir(view), "views_gen.go")); !os.IsNotExist(err) {
			t.Errorf("the preview of %s has Go in it", name)
		}
	}
}
