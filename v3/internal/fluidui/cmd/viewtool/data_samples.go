package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/datasamples"
)

// dataSamplesResult is what -data-samples prints: the records it made for an
// object, to follow its samples, as its data file keeps them.
type dataSamplesResult struct {
	Object  string           `json:"object"`
	Samples []map[string]any `json:"samples"`
}

// runDataSamples makes count sample records for the data object name, knowing
// every data object in folder, through the logic the application runs: what
// a save would refuse is made again, and computed values are worked out.
// domain says what the application is about, such as its name.
func runDataSamples(folder, name string, count int, domain string, out io.Writer) error {
	if count < 1 || count > datasamples.Most {
		return fmt.Errorf("-count is how many records to make, from 1 to %d", datasamples.Most)
	}
	objects, err := readDataObjects(filepath.Join(folder, dataobject.Folder))
	if err != nil {
		return err
	}
	var object *dataobject.Object
	for _, have := range objects {
		if have.File == name {
			object = have
		}
	}
	if object == nil {
		return fmt.Errorf("there is no data object %s in %s", name, filepath.Join(folder, dataobject.Folder))
	}
	result := dataSamplesResult{Object: name, Samples: datasamples.Generate(objects, object, count, datalogic.SampleOptions(domain))}
	if result.Samples == nil {
		result.Samples = []map[string]any{}
	}
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(result); err != nil {
		return fmt.Errorf("write the result: %w", err)
	}
	return nil
}

// readDataObjects reads every data file in dir.
func readDataObjects(dir string) ([]*dataobject.Object, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var objects []*dataobject.Object
	for _, entry := range entries {
		file, ok := strings.CutSuffix(entry.Name(), dataobject.Extension)
		if !ok || entry.IsDir() {
			continue
		}
		content, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		object, err := dataobject.Parse(file, content)
		if err != nil {
			return nil, err
		}
		objects = append(objects, object)
	}
	return objects, nil
}
