package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// runSimulate runs one write of an object's records on the project's samples, held in
// memory as Constructor's Preview holds them, through the checks and rules an
// application runs, and prints what it did as JSON: datalogic.Simulation. Nothing is
// written. values is a JSON object of fields, by name, ID or view name; an update
// names the record's key and only what changes, and a delete only the key. now is the
// time the write runs at, as a record's text gives a time, or empty for the time of
// day.
func runSimulate(folder, object, write, values, now string, out io.Writer) error {
	var at time.Time
	if strings.TrimSpace(now) != "" {
		var ok bool
		if at, ok = dataobject.ParseTime(now); !ok {
			return fmt.Errorf("%q is not a time: give a day, 2027-01-15, or a day and a minute, 2027-01-15 09:30", now)
		}
	}
	given := map[string]any{}
	if strings.TrimSpace(values) != "" {
		if err := json.Unmarshal([]byte(values), &given); err != nil {
			return fmt.Errorf("the values are not a JSON object of fields: %w", err)
		}
	}
	files, err := filepath.Glob(filepath.Join(folder, dataobject.Folder, "*"+dataobject.Extension))
	if err != nil {
		return err
	}
	var objects []*dataobject.Object
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		parsed, err := dataobject.Parse(strings.TrimSuffix(filepath.Base(file), dataobject.Extension), content)
		if err == nil {
			err = parsed.Validate()
		}
		if err != nil {
			return err
		}
		objects = append(objects, parsed)
	}
	simulation, err := datalogic.SimulateAt(at, objects, object, write, given)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(simulation); err != nil {
		return fmt.Errorf("write the result: %w", err)
	}
	return nil
}
