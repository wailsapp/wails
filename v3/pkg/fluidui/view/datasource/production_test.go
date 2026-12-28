//go:build production

package datasource_test

import (
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

// These run with the production tag, which TestTheProductionTagRefusesAStaleStruct
// asks for: what is true of an argument in the other tests is true of the build here.

func TestProductionTagRefusesAStaleStruct(t *testing.T) {
	b, _, _ := generatedProject(t)
	_, err := view.LoadView(filesWith(parityView, afterObject(t)), "notes.view.json", b)
	if err == nil || !strings.Contains(err.Error(), "note_gen.go is stale") || !strings.Contains(err.Error(), "wails3 edit sync") {
		t.Fatal(err)
	}
}

func TestProductionTagRefusesAFileWithNoStruct(t *testing.T) {
	b, _, _ := generatedProject(t)
	_, err := view.LoadView(filesWith(parityView, beforeObject(t), namedObject("memo")), "notes.view.json", b)
	if err == nil || !strings.Contains(err.Error(), "no struct for memo.data.json") {
		t.Fatal(err)
	}
}

func TestProductionTagRefusesDataWithNoGeneratedCode(t *testing.T) {
	_, err := view.LoadView(filesWith(parityView, beforeObject(t)), "notes.view.json", view.NewBindings())
	if err == nil || !strings.Contains(err.Error(), "wails3 edit sync") {
		t.Fatal(err)
	}
}

func TestProductionTagStartsOnTheRightFiles(t *testing.T) {
	b, _, _ := generatedProject(t)
	if _, err := view.LoadView(filesWith(parityView, beforeObject(t)), "notes.view.json", b); err != nil {
		t.Fatal(err)
	}
}
