package importer_test

import (
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/importer"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// Every project in the corpus, converted with its data, is one wails3 edit sync
// writes Go for, and that Go compiles: a data object whose name Go keeps for itself,
// such as a table called table, fails only there.
func TestEveryProjectSyncsToGoThatCompiles(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles a package for each project")
	}
	totals := map[importer.Kind]int{}
	objects, dropped := 0, 0
	for _, name := range slices.Sorted(maps.Keys(corpus(t))) {
		data := corpus(t)[name]
		t.Run(name, func(t *testing.T) {
			result, err := importer.Convert(data, nil, importer.Options{Name: "Starter", Data: importer.NewObjects()})
			if err != nil {
				t.Fatal(err)
			}
			for _, note := range result.Notes {
				totals[note.Kind]++
				// A table that does not become a data object takes everything that
				// reads it with it.
				if strings.HasPrefix(note.Property, "table ") && !strings.Contains(note.Property, " column ") && !strings.Contains(note.Property, " computed ") &&
					strings.Count(note.Property, " ") == 1 {
					dropped++
					t.Errorf("a table was dropped: %s", note)
				}
			}
			dir := filepath.Join(t.TempDir(), "views")
			for file, content := range result.Files {
				path := filepath.Join(dir, filepath.FromSlash(file))
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, content, 0o644); err != nil {
					t.Fatal(err)
				}
				if strings.HasPrefix(file, "data/") {
					objects++
				}
			}
			if _, err := viewgen.Sync(dir); err != nil {
				t.Fatalf("wails3 edit sync: %v", err)
			}
			// The generated package needs only the standard library and this module.
			vet := exec.Command("go", "vet", "./views")
			vet.Dir = filepath.Dir(dir)
			module, err := filepath.Abs(filepath.Join("..", "..", "..", ".."))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(filepath.Dir(dir), "go.mod"), []byte("module imported\n\ngo 1.26.0\n\nrequire github.com/wailsapp/wails/v3 v3.0.0\n\nreplace github.com/wailsapp/wails/v3 => "+module+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			sum, err := os.ReadFile(filepath.Join(module, "go.sum"))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(filepath.Dir(dir), "go.sum"), sum, 0o644); err != nil {
				t.Fatal(err)
			}
			vet.Env = append(os.Environ(), "GOFLAGS=-mod=mod")
			if output, err := vet.CombinedOutput(); err != nil {
				t.Fatalf("the generated Go does not compile: %v\n%s", err, output)
			}
		})
	}
	var lines []string
	for _, kind := range slices.Sorted(maps.Keys(totals)) {
		lines = append(lines, fmt.Sprintf("%s %d", kind, totals[kind]))
	}
	t.Logf("%d data objects, %d tables dropped; notes over the corpus: %s", objects, dropped, strings.Join(lines, ", "))
}
