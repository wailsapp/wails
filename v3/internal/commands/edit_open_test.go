package commands

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestConstructorIsToldWhichWails3StartedIt(t *testing.T) {
	args := constructorArguments("/project/views/main.view.json", nil)
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	at := slices.Index(args, "-wails3")
	if at < 0 || args[at+1] != self {
		t.Fatalf("args %v", args)
	}
	if slices.Contains(args, "-problem") {
		t.Fatalf("a healthy project has no problem: %v", args)
	}
}

func TestConstructorIsToldAboutBrokenGo(t *testing.T) {
	problem := errors.New("views/notes.go:7:3: expected ')', found '{'")
	args := constructorArguments("/project/views/main.view.json", problem)
	at := slices.Index(args, "-problem")
	if at < 0 || args[at+1] != problem.Error() {
		t.Fatalf("args %v", args)
	}
}

// wails3 edit sync is what scripts rely on, so broken Go stays an error there.
func TestEditSyncStaysStrict(t *testing.T) {
	directory := t.TempDir()
	if err := os.Mkdir(filepath.Join(directory, viewsDirectory), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{"notes.view.json": "{}", "notes.go": "package views\nfunc broken( {\n"} {
		if err := os.WriteFile(filepath.Join(directory, viewsDirectory, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(directory)
	err := EditSync(&EditSyncOptions{})
	if err == nil || !strings.Contains(err.Error(), "notes.go") {
		t.Fatalf("err = %v", err)
	}
}
