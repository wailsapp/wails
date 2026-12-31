package importer_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/importer"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

// Every project in the corpus converts with its tables as data objects and its
// Database forms as forms on them, and what it converts to passes the check wails3
// edit check makes: the data files read, and the views load.
func TestEveryProjectConvertsWithItsDataToViewsThatLoad(t *testing.T) {
	forms, objects := 0, 0
	for _, name := range slices.Sorted(maps.Keys(corpus(t))) {
		data := corpus(t)[name]
		t.Run(name, func(t *testing.T) {
			result, err := importer.Convert(data, nil, importer.Options{Name: "Starter", Data: importer.NewObjects()})
			if err != nil {
				t.Fatal(err)
			}
			for _, note := range result.Notes {
				if note.Kind == importer.Invalid {
					t.Errorf("left invalid: %s", note)
				}
			}
			files := viewFiles(result)
			for _, problem := range checkData(files) {
				t.Errorf("data: %s", problem)
			}
			for file := range result.Files {
				if strings.HasPrefix(file, "data/") {
					objects++
				}
			}
			for _, file := range result.Views {
				forms += strings.Count(string(result.Files[file]), `"type": "form"`)
				b := view.NewBindings()
				openData(t, b)
				page, err := view.LoadView(files, file, b)
				if err != nil {
					t.Errorf("%s does not load: %v", file, err)
					continue
				}
				for _, warning := range page.Warnings() {
					t.Errorf("%s warns: %s", file, warning)
				}
			}
		})
	}
	t.Logf("%d data objects, %d forms", objects, forms)
}
