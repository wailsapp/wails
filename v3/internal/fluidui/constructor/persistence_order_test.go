package constructor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSavedFileKeepsReadableOrderAndUnknownKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), "main.view.json")
	source := `{"windows":[{"root":{"children":[{"bindings":{"text":{"mode":"oneWay","source":"a.b"}},"type":"text","id":"t"}],"type":"page","id":"p"},"height":100,"width":100,"title":"T","name":"N","id":"main"}],"theme":{"family":"borealis"},"requires":["x"],"name":"V","version":1}`
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	document, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := document.Save(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	saved := string(data)
	order := []string{`"version"`, `"name"`, `"requires"`, `"theme"`, `"windows"`, `"id": "main"`, `"root"`, `"id": "p"`, `"type": "page"`, `"children"`, `"id": "t"`, `"type": "text"`, `"bindings"`}
	last := -1
	for _, key := range order {
		at := strings.Index(saved, key)
		if at <= last {
			t.Fatalf("%s is out of order in:\n%s", key, saved)
		}
		last = at
	}
}
