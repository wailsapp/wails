package main

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestEveryDemoHasParsableSourceAndAPage(t *testing.T) {
	a, err := newApp()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, s := range catalog {
		if len(s.Demos) == 0 {
			t.Fatalf("section %q is empty", s.Title)
		}
		for _, d := range s.Demos {
			if seen[d.ID] {
				t.Fatalf("duplicate demo ID %q", d.ID)
			}
			seen[d.ID] = true
			src, err := sourceOf(d.Build)
			if err != nil || !strings.HasPrefix(src, "func demo") {
				t.Fatalf("%s: source %q, err %v", d.ID, src, err)
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "", "package p\n"+src, 0); err != nil {
				t.Fatalf("%s: source does not parse: %v", d.ID, err)
			}
			if a.pages[d.ID] == nil {
				t.Fatalf("%s has no page", d.ID)
			}
		}
	}
	if a.current != "button" || a.pages["button"].Hidden {
		t.Fatalf("the first demo should be open: %q", a.current)
	}
}

func TestShowOpensExactlyOneDemo(t *testing.T) {
	a, err := newApp()
	if err != nil {
		t.Fatal(err)
	}
	for id := range a.demos {
		a.show(id)
		visible := 0
		for pid, page := range a.pages {
			if !page.Hidden {
				visible++
				if pid != id {
					t.Fatalf("opened %s but %s is visible", id, pid)
				}
			}
		}
		if visible != 1 || a.title.Text != a.demos[id].Title {
			t.Fatalf("%s: visible=%d title=%q", id, visible, a.title.Text)
		}
	}
}

func TestImportsAreBaseAustralis(t *testing.T) {
	files, err := demoFiles.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range files {
		name := entry.Name()
		src, err := demoFiles.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, src, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range f.Imports {
			if p := strings.Trim(imp.Path.Value, `"`); strings.Contains(p, ".") && p != "github.com/wailsapp/wails/v3/pkg/fluidui" && p != "github.com/wailsapp/wails/v3/pkg/fluidui/lucide" && p != "github.com/wailsapp/wails/v3/internal/fluidui/australis" && p != "github.com/wailsapp/wails/v3/pkg/fluidui/maps" {
				t.Errorf("%s imports %s: demos use only the base Australis components (and their icons)", name, p)
			}
		}
	}
}
