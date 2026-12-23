package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNeedsModulesKnowsWhatGoSays(t *testing.T) {
	for _, said := range []string{
		"main.go:4:2: missing go.sum entry for module providing package golang.org/x/text (imported by example); to add:\n\tgo get example",
		"main.go:3:8: no required module provides package example.com/thing; to add it:\n\tgo get example.com/thing",
		"main.go:3:8: module example.com/thing provides package example.com/thing and is replaced but not required; to add it:\n\tgo get example.com/thing",
		"go: updates to go.mod needed; to update it:\n\tgo mod tidy",
	} {
		if !needsModules(said) {
			t.Errorf("%q", said)
		}
	}
	if needsModules("main.go:4:2: undefined: thing") {
		t.Fatal("a mistake in the code is not a module to fetch")
	}
}

// TestCheckGetsPastAnImportGoModDoesNotHaveYet is the tester's dead end: new code imports
// something the module files do not have. A replaced module keeps this off the network.
func TestCheckGetsPastAnImportGoModDoesNotHaveYet(t *testing.T) {
	standInWails3(t)
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip(err)
	}
	root := t.TempDir()
	write := func(name, text string) {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("thing/go.mod", "module example.com/thing\n\ngo 1.24\n")
	write("thing/thing.go", "package thing\n\nfunc Name() string { return \"thing\" }\n")
	write("app/go.mod", "module example.com/app\n\ngo 1.24\n\nreplace example.com/thing => ../thing\n")
	write("app/main.go", "package main\n\nimport \"example.com/thing\"\n\nfunc main() { println(thing.Name()) }\n")
	write("app/views/app.view.json", "{}")
	view := filepath.Join(root, "app", "views", "app.view.json")

	if err := (goCode{}).Check(view); err != nil {
		t.Fatalf("still stopped at: %v", err)
	}
	module, err := os.ReadFile(filepath.Join(root, "app", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(module), "example.com/thing") || !strings.Contains(string(module), "require") {
		t.Fatalf("go.mod was not brought up to date:\n%s", module)
	}
}

// A mistake in the code stays the person's to fix, and their go.mod is left alone.
func TestCheckLeavesModulesAloneForAMistake(t *testing.T) {
	standInWails3(t)
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "views"), 0o755); err != nil {
		t.Fatal(err)
	}
	module := "module example.com/app\n\ngo 1.24\n"
	for name, text := range map[string]string{"go.mod": module, "main.go": "package main\n\nfunc main() { missing() }\n", "views/app.view.json": "{}"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	err := (goCode{}).Check(filepath.Join(root, "views", "app.view.json"))
	if err == nil || !strings.Contains(err.Error(), "undefined: missing") {
		t.Fatalf("%v", err)
	}
	if got, _ := os.ReadFile(filepath.Join(root, "go.mod")); string(got) != module {
		t.Fatalf("go.mod changed:\n%s", got)
	}
}
