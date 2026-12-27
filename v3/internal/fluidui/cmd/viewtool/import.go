package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/importer"
)

// runImport converts the Constructor project in source into files of the views
// folder. It writes nothing if any of them is there already, so a person's own
// views are never replaced, and it reports what did not come across.
func runImport(source, folder string, asJSON bool, out io.Writer) error {
	result, err := importer.ConvertDir(source, importer.Options{Data: importer.NewObjects()})
	if err != nil {
		return err
	}
	names := slices.Sorted(maps.Keys(result.Files))
	var taken []string
	for _, name := range names {
		path := filepath.Join(folder, filepath.FromSlash(name))
		_, err := os.Lstat(path)
		switch {
		case err == nil:
			taken = append(taken, path)
		case !errors.Is(err, fs.ErrNotExist):
			return err
		}
	}
	if len(taken) > 0 {
		return fmt.Errorf("nothing was written, because these are there already: %s. Move them, or import into another project", strings.Join(taken, ", "))
	}
	if err := writeNew(folder, names, result.Files); err != nil {
		return err
	}
	if asJSON {
		encoded, err := json.MarshalIndent(importReport{Views: result.Views, Files: names, Notes: result.Notes}, "", "  ")
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(out, string(encoded))
		return err
	}
	return writeImportReport(out, folder, names, result)
}

// writeNew writes each file into folder, creating it, so that a file that appeared
// since the check is never replaced. If one cannot be written, the files written
// before it are removed again, so that the next attempt finds the folder as it was.
func writeNew(folder string, names []string, files map[string][]byte) (err error) {
	var written []string
	defer func() {
		if err != nil {
			for _, path := range written {
				_ = os.Remove(path)
			}
		}
	}()
	for _, name := range names {
		path := filepath.Join(folder, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			return err
		}
		written = append(written, path)
		_, err = file.Write(files[name])
		if closed := file.Close(); err == nil {
			err = closed
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// importReport is what -import-constructor -json prints.
type importReport struct {
	Views []string        `json:"views"`
	Files []string        `json:"files"`
	Notes []importer.Note `json:"notes"`
}

// importKinds are the kinds of note in the order a person reads them: what was left
// out first, then what to set elsewhere, then what came across in another form.
var importKinds = []struct {
	kind  importer.Kind
	title string
}{
	{importer.Invalid, "Still wrong, which wails3 edit check will report"},
	{importer.Refused, "Left out: components views cannot show"},
	{importer.NeedsData, "Left out until data files can hold them"},
	{importer.Ignored, "Left out: properties views ignore"},
	{importer.NoEquivalent, "Left out: nothing like it in views"},
	{importer.InGo, "Set in Go or build/config.yml instead"},
	{importer.Converted, "Came across in another form"},
}

func writeImportReport(out io.Writer, folder string, names []string, result *importer.Result) error {
	var b strings.Builder
	for _, name := range names {
		fmt.Fprintf(&b, "Created %s\n", filepath.Join(folder, filepath.FromSlash(name)))
	}
	for _, group := range importKinds {
		notes := slices.DeleteFunc(slices.Clone(result.Notes), func(note importer.Note) bool { return note.Kind != group.kind })
		if len(notes) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n%s (%d):\n", group.title, len(notes))
		for _, line := range groupedNotes(notes) {
			fmt.Fprintf(&b, "  %s\n", line)
		}
	}
	if main := result.Main(); main != "" {
		fmt.Fprintf(&b, "\nThe main window is %s. Show it from main.go with view.LoadView(views.Files, %q, bindings).\n", main, main)
	}
	_, err := io.WriteString(out, b.String())
	return err
}

// groupedNotes writes the notes about one node, with the same reason, as one line.
func groupedNotes(notes []importer.Note) []string {
	type key struct{ view, node, component, reason string }
	var order []key
	properties := map[key][]string{}
	for _, note := range notes {
		k := key{note.View, note.Node, note.Component, note.Reason}
		if _, seen := properties[k]; !seen {
			order = append(order, k)
		}
		properties[k] = append(properties[k], note.Property)
	}
	lines := make([]string, 0, len(order))
	for _, k := range order {
		props := slices.DeleteFunc(properties[k], func(p string) bool { return p == "" })
		where := importer.Note{View: k.view, Node: k.node, Component: k.component, Property: strings.Join(props, ", ")}.Where()
		if where == "" {
			lines = append(lines, k.reason)
			continue
		}
		lines = append(lines, where+": "+k.reason)
	}
	return lines
}
