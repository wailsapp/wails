package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// standInWails3 puts a wails3 first on PATH that does nothing, so that what a test
// compiles is what it wrote, whichever wails3 this machine has or lacks.
func standInWails3(t *testing.T) {
	t.Helper()
	directory := t.TempDir()
	for name, script := range map[string]string{"wails3": "#!/bin/sh\nexit 0\n", "wails3.bat": "@exit /b 0\r\n"} {
		if err := os.WriteFile(filepath.Join(directory, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", directory+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func projectWriter(t *testing.T, root string) func(name, text string) {
	return func(name, text string) {
		t.Helper()
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// TestCheckCompilesTheWholeProject runs the real compiler on a project whose main
// package uses its views. Sync is stood in for: TestLiveCheckAProjectWithItsViews runs
// the real one on a project that can resolve what it generates.
func TestCheckCompilesTheWholeProject(t *testing.T) {
	standInWails3(t)
	root := t.TempDir()
	put := projectWriter(t, root)
	put("go.mod", "module example.com/notes\n\ngo 1.24\n")
	put("views/home.view.json", "{}\n")
	put("views/home.go", "package views\n\ntype Home struct{ Count int }\n")
	put("main.go", "package main\n\nimport \"example.com/notes/views\"\n\nfunc main() { println((&views.Home{}).Count) }\n")
	put("build/ios/main.go", "package main\n\nthis is not for this platform\n")
	view := filepath.Join(root, "views", "home.view.json")

	if err := (goCode{}).Check(view); err != nil {
		t.Fatalf("a project that compiles: %v", err)
	}
	put("main.go", "package main\n\nfunc main() { var count int = \"x\"; println(count) }\n")
	err := (goCode{}).Check(view)
	if err == nil || !strings.Contains(err.Error(), "main.go:3") {
		t.Fatalf("an error in main.go gave %v", err)
	}
	// Saving a model can break main.go without main.go changing.
	put("main.go", "package main\n\nimport \"example.com/notes/views\"\n\nfunc main() { println((&views.Home{}).Count) }\n")
	put("views/home.go", "package views\n\ntype Home struct{ Total int }\n")
	err = (goCode{}).Check(view)
	if err == nil || !strings.Contains(err.Error(), "main.go:5") {
		t.Fatalf("a model that broke main.go gave %v", err)
	}
	if entries, _ := os.ReadDir(root); len(entries) != 4 {
		t.Fatalf("the check left something behind: %v", entries)
	}
}

// TestCheckSaysWhenAProjectCannotReachTheToolkit is a project sync has written
// views_gen.go for, with a go.mod that never heard of Wails. Go's own advice is to go
// get a module that is not published.
func TestCheckSaysWhenAProjectCannotReachTheToolkit(t *testing.T) {
	standInWails3(t)
	root := t.TempDir()
	put := projectWriter(t, root)
	put("go.mod", "module example.com/notes\n\ngo 1.24\n")
	put("views/home.view.json", "{}\n")
	put("views/views_gen.go", "package views\n\nimport \"github.com/wailsapp/wails/v3/pkg/fluidui/view\"\n\nvar _ = view.NewBindings\n")
	put("main.go", "package main\n\nimport _ \"example.com/notes/views\"\n\nfunc main() {}\n")
	err := (goCode{}).Check(filepath.Join(root, "views", "home.view.json"))
	if err == nil || !strings.Contains(err.Error(), "wails3 edit toolkit") {
		t.Fatalf("got %v", err)
	}
}

// TestLiveCheckAProjectWithItsViews runs the check with the real wails3, whose sync
// generates what the project imports, on a project made to resolve it.
func TestLiveCheckAProjectWithItsViews(t *testing.T) {
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 path")
	}
	t.Setenv("PATH", filepath.Dir(wails3)+string(os.PathListSeparator)+os.Getenv("PATH"))
	root := newLiveProject(t, wails3)
	put := projectWriter(t, root)
	view := filepath.Join(root, "views", "preferences.view.json")
	if err := (goCode{}).Check(view); err != nil {
		t.Fatalf("a new project: %v", err)
	}
	main, err := os.ReadFile(filepath.Join(root, "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	put("main.go", string(main)+"\nvar broken int = \"x\"\n")
	if err := (goCode{}).Check(view); err == nil || !strings.Contains(err.Error(), "main.go") {
		t.Fatalf("an error in main.go gave %v", err)
	}
}
