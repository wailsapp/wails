package constructor

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/datasamples"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// suggestedSampleCount is how many records the Data tab's Suggest samples adds.
const suggestedSampleCount = 5

func init() {
	registerDataObjectSection(dataObjectSection{
		Name:    "suggest",
		Offered: func(object *dataobject.Object) bool { return len(object.Fields) > 0 },
		Widgets: func(e *Editor, place dataSectionPlace, y *float64) []*fluidui.Widget {
			w := &fluidui.Widget{ID: place.Prefix, Parent: place.Parent, Kind: fluidui.ButtonKind, Text: "Suggest samples", Variant: fluidui.Outline,
				Tooltip: "Add five sample records that fit this object, as wails3 edit data samples --suggest does",
				Flex:    absolute(0, *y, place.Width, 28), OnEvent: func(ev fluidui.Event) {
					if ev.Type != fluidui.Click {
						return
					}
					others := e.sampleObjects()
					place.Update("Suggest samples", func(object *dataobject.Object) error {
						objects := []*dataobject.Object{object}
						for _, other := range others {
							if other.File != object.File {
								objects = append(objects, other)
							}
						}
						made := datasamples.Generate(objects, object, suggestedSampleCount, datalogic.SampleOptions(e.sampleDomain()))
						object.Samples = append(object.Samples, made...)
						return nil
					})
				}}
			*y += 36
			return []*fluidui.Widget{w}
		},
	})
}

// sampleObjects are the project's data objects as their files have them, so
// suggested samples refer to the records of the objects they reference.
func (e *Editor) sampleObjects() []*dataobject.Object {
	dir := e.dataFolder()
	if dir == "" {
		return nil
	}
	entries, err := os.ReadDir(filepath.Join(dir, dataobject.Folder))
	if err != nil {
		return nil
	}
	var objects []*dataobject.Object
	for _, entry := range entries {
		file, ok := strings.CutSuffix(entry.Name(), dataobject.Extension)
		if !ok || entry.IsDir() {
			continue
		}
		if object, err := viewgen.LoadObject(dir, file); err == nil {
			objects = append(objects, object)
		}
	}
	return objects
}

// sampleDomain is what the application is about for its samples: its
// project folder's name, as the CLI reads it.
func (e *Editor) sampleDomain() string {
	dir := e.dataFolder()
	if dir == "" {
		return ""
	}
	return filepath.Base(filepath.Dir(dir))
}
