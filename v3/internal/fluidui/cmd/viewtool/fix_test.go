package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// stdout runs f and returns what it printed.
func stdout(t *testing.T, f func() error) (string, error) {
	t.Helper()
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	saved := os.Stdout
	os.Stdout = write
	done := make(chan string)
	go func() {
		data, _ := io.ReadAll(read)
		done <- string(data)
	}()
	ran := f()
	os.Stdout = saved
	write.Close()
	return <-done, ran
}

const photoView = `{"id": "title", "type": "heading", "props": {"text": "Pets", "level": 1}},
	{"id": "photo", "type": "image", "props": {"src": "dog.png"}}`

func TestCheckListsDesignProblemsWithTheirFixes(t *testing.T) {
	var picture bytes.Buffer
	if err := png.Encode(&picture, image.NewNRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	files := fstest.MapFS{"a.view.json": viewFile(photoView), "dog.png": {Data: picture.Bytes()}}
	printed, err := stdout(t, func() error { return runCheck(files, true) })
	if err != nil {
		t.Fatalf("a design problem failed the check: %v", err)
	}
	var problems []problem
	if err := json.Unmarshal([]byte(printed), &problems); err != nil {
		t.Fatalf("%v in %s", err, printed)
	}
	var found *problem
	for i := range problems {
		if problems[i].Node == "photo" && problems[i].Code == viewdoc.CodeAccessibleName {
			found = &problems[i]
		}
	}
	if found == nil || found.ID == "" || found.Severity != severityWarning || found.Window != "main" || found.File != "a.view.json" ||
		len(found.Fixes) != 1 || found.Fixes[0].ID != viewdoc.FixSetAlt || found.Fixes[0].Value == nil {
		t.Fatalf("problems %s", printed)
	}
	text, err := stdout(t, func() error { return runCheck(files, false) })
	if err != nil || !strings.Contains(text, "warning: a.view.json node photo property alt: Image has no alternative text") {
		t.Fatalf("text %q, %v", text, err)
	}
}

func TestFixWritesTheViewAndSaysWhatIsLeft(t *testing.T) {
	folder := t.TempDir()
	file := filepath.Join(folder, "a.view.json")
	if err := os.WriteFile(file, viewFile(photoView).Data, 0o640); err != nil {
		t.Fatal(err)
	}
	// 0640, which the fix's temporary file is not given until it takes the view's
	// mode; or on Windows, which keeps only a read-only bit, 0666.
	before, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	printed, err := stdout(t, func() error {
		return runFix(folder, "a.view.json", viewdoc.FixRequest{Node: "photo", Fix: viewdoc.FixSetAlt, Value: "A dog asleep"})
	})
	if err != nil {
		t.Fatal(err)
	}
	var result fixResult
	if err := json.Unmarshal([]byte(printed), &result); err != nil {
		t.Fatalf("%v in %s", err, printed)
	}
	if result.Applied != 1 || result.Fix != viewdoc.FixSetAlt || result.File != "a.view.json" || len(result.Problems) != 0 {
		t.Fatalf("result %s", printed)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"alt": "A dog asleep"`) || !strings.HasSuffix(string(data), "}\n") {
		t.Fatalf("view %s", data)
	}
	if info, _ := os.Stat(file); info.Mode().Perm() != before.Mode().Perm() {
		t.Fatalf("mode %v, not %v", info.Mode().Perm(), before.Mode().Perm())
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(file), ".fix-*")); len(left) != 0 {
		t.Fatalf("the fix left %v behind", left)
	}
}

func TestFixRefusesWhatItCannotDo(t *testing.T) {
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "a.view.json"), viewFile(photoView).Data, 0o644); err != nil {
		t.Fatal(err)
	}
	for name, run := range map[string]func() error{
		"no view": func() error {
			return runFix(folder, "", viewdoc.FixRequest{Node: "photo", Fix: viewdoc.FixSetAlt, Value: "x"})
		},
		"no value": func() error {
			return runFix(folder, "a.view.json", viewdoc.FixRequest{Node: "photo", Fix: viewdoc.FixSetAlt})
		},
		"no file": func() error {
			return runFix(folder, "b.view.json", viewdoc.FixRequest{Node: "photo", Fix: viewdoc.FixSetAlt, Value: "x"})
		},
	} {
		if _, err := stdout(t, run); err == nil {
			t.Fatalf("%s: applied", name)
		}
	}
	data, _ := os.ReadFile(filepath.Join(folder, "a.view.json"))
	if strings.Contains(string(data), `"alt"`) {
		t.Fatalf("a refused fix changed the view: %s", data)
	}
}
