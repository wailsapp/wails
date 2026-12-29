package templates

import (
	"io/fs"
	"testing"
	"testing/fstest"
)

// TestAProjectDoesNotGetTheRepositorysTestsOfItsTemplate: a template's plain _test.go
// files test it in the repository and stay there, while a _test.go.tmpl is the
// project's own test and is copied with the rest.
func TestAProjectDoesNotGetTheRepositorysTestsOfItsTemplate(t *testing.T) {
	files := projectFiles{fstest.MapFS{
		"main.go.tmpl":                {Data: []byte("package main")},
		"gallery/demo.go":             {Data: []byte("package gallery")},
		"gallery/demo_test.go":        {Data: []byte("package gallery")},
		"views/board_test.go.tmpl":    {Data: []byte("package views")},
		"gallery/sample.pdf":          {Data: []byte("%PDF")},
		"gallery/helpers_test.go":     {Data: []byte("package gallery")},
		"gallery/testdata/expect.txt": {Data: []byte("kept")},
	}}
	var got []string
	if err := fs.WalkDir(files, ".", func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			got = append(got, path)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	want := []string{"gallery/demo.go", "gallery/sample.pdf", "gallery/testdata/expect.txt", "main.go.tmpl", "views/board_test.go.tmpl"}
	if len(got) != len(want) {
		t.Fatalf("walked %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("walked %v, want %v", got, want)
		}
	}
	if _, err := fs.ReadFile(files, "gallery/demo_test.go"); err == nil {
		t.Fatal("a repository test can still be read by name")
	}
}
